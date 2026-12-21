package server

import (
	"bytes"
	"compress/gzip"
	"container/list"
	"context"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gin-gonic/gin"
)

type cachedResponse struct {
	key          string
	payload      []byte
	gzipPayload  []byte
	contentType  string
	storedAt     time.Time
	sizeBytes    int64
	lastAccessed atomic.Int64
}

func compressCachePayload(payload []byte) []byte {
	if len(payload) < 512 {
		return nil
	}
	var buf bytes.Buffer
	buf.Grow(len(payload) / 4)
	gz := gzipWriterPool.Get().(*gzip.Writer)
	gz.Reset(&buf)
	_, errW := gz.Write(payload)
	errC := gz.Close()
	gz.Reset(io.Discard)
	gzipWriterPool.Put(gz)
	if errW != nil || errC != nil || buf.Len() == 0 || buf.Len() >= len(payload) {
		return nil
	}
	out := make([]byte, buf.Len())
	copy(out, buf.Bytes())
	return out
}

// writeCachedHTTPResponse serves a cachedResponse using pre-compressed gzip bytes when supported by the client,
// bypassing on-the-fly gzip re-compression completely (zero CPU, zero heap allocation).
func writeCachedHTTPResponse(ctx *gin.Context, status int, entry cachedResponse) {
	if len(entry.gzipPayload) > 0 &&
		ctx.Request.Method != http.MethodHead &&
		strings.Contains(ctx.GetHeader("Accept-Encoding"), "gzip") {
		rawWriter := ctx.Writer
		if gw, ok := rawWriter.(*ginGzipWriter); ok {
			rawWriter = gw.ResponseWriter
			gw.wroteHeader = true
		}
		h := rawWriter.Header()
		if entry.contentType != "" {
			h.Set("Content-Type", entry.contentType)
		}
		h.Set("Content-Encoding", "gzip")
		h.Add("Vary", "Accept-Encoding")
		h.Set("Content-Length", strconv.Itoa(len(entry.gzipPayload)))
		rawWriter.WriteHeader(status)
		_, _ = rawWriter.Write(entry.gzipPayload)
		return
	}
	ctx.Data(status, entry.contentType, entry.payload)
}

// responseCache provides a thread-safe, byte-bounded cache with concurrent RLock reads and TTL expiration.
type responseCache struct {
	ttl          time.Duration
	maxBytes     int64
	currentBytes int64
	mu           sync.RWMutex
	entries      map[string]*list.Element
	evictList    *list.List
}

func newResponseCache(ttl time.Duration) *responseCache {
	return newResponseCacheWithLimit(ttl, 128*1024*1024) // 128 MB default limit
}

func newResponseCacheWithLimit(ttl time.Duration, maxBytes int64) *responseCache {
	if maxBytes <= 0 {
		maxBytes = 128 * 1024 * 1024
	}
	return &responseCache{
		ttl:       ttl,
		maxBytes:  maxBytes,
		entries:   make(map[string]*list.Element),
		evictList: list.New(),
	}
}

func (c *responseCache) Get(key string) (cachedResponse, bool, bool) {
	if c == nil || c.ttl <= 0 {
		return cachedResponse{}, false, false
	}

	c.mu.RLock()
	elem, ok := c.entries[key]
	if !ok {
		c.mu.RUnlock()
		return cachedResponse{}, false, false
	}
	entry := elem.Value.(*cachedResponse)
	entry.lastAccessed.Store(time.Now().UnixNano())
	out := cachedResponse{
		key:         entry.key,
		payload:     entry.payload,
		gzipPayload: entry.gzipPayload,
		contentType: entry.contentType,
		storedAt:    entry.storedAt,
		sizeBytes:   entry.sizeBytes,
	}
	c.mu.RUnlock()

	isExpired := time.Since(out.storedAt) > c.ttl
	return out, true, isExpired
}

func (c *responseCache) Set(key string, payload []byte, contentType string) {
	if c == nil || c.ttl <= 0 || len(payload) == 0 {
		return
	}

	buf := make([]byte, len(payload))
	copy(buf, payload)
	gzBuf := compressCachePayload(buf)

	entrySize := int64(len(buf) + len(gzBuf) + len(key) + len(contentType) + 64)
	if entrySize > c.maxBytes {
		return // Entry larger than whole cache budget
	}

	now := time.Now()
	nowNano := now.UnixNano()

	c.mu.Lock()
	defer c.mu.Unlock()

	if elem, exists := c.entries[key]; exists {
		c.evictList.MoveToFront(elem)
		oldEntry := elem.Value.(*cachedResponse)
		c.currentBytes += entrySize - oldEntry.sizeBytes
		oldEntry.payload = buf
		oldEntry.gzipPayload = gzBuf
		oldEntry.contentType = contentType
		oldEntry.storedAt = now
		oldEntry.sizeBytes = entrySize
		oldEntry.lastAccessed.Store(nowNano)
	} else {
		entry := &cachedResponse{
			key:         key,
			payload:     buf,
			gzipPayload: gzBuf,
			contentType: contentType,
			storedAt:    now,
			sizeBytes:   entrySize,
		}
		entry.lastAccessed.Store(nowNano)
		elem := c.evictList.PushFront(entry)
		c.entries[key] = elem
		c.currentBytes += entrySize
	}

	// Evict least-recently accessed entries if exceeding budget
	for c.currentBytes > c.maxBytes && c.evictList.Len() > 0 {
		victim := selectLRUVictim(c.evictList)
		if victim == nil {
			break
		}
		c.evictList.Remove(victim)
		e := victim.Value.(*cachedResponse)
		delete(c.entries, e.key)
		c.currentBytes -= e.sizeBytes
	}
}

func selectLRUVictim(l *list.List) *list.Element {
	back := l.Back()
	if back == nil {
		return nil
	}
	victim := back
	oldestAccess := back.Value.(*cachedResponse).lastAccessed.Load()
	// Sample up to 8 tail entries to account for lock-free RLock access updates
	cur := back.Prev()
	for i := 0; i < 7 && cur != nil; i++ {
		ts := cur.Value.(*cachedResponse).lastAccessed.Load()
		if ts < oldestAccess {
			oldestAccess = ts
			victim = cur
		}
		cur = cur.Prev()
	}
	return victim
}

func (c *responseCache) Clear() {
	if c == nil {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.entries = make(map[string]*list.Element)
	c.evictList.Init()
	c.currentBytes = 0
}

// DeletePrefixes removes only cache entries whose keys start with any of the given prefixes.
func (c *responseCache) DeletePrefixes(prefixes ...string) {
	if c == nil || len(prefixes) == 0 {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	for key, elem := range c.entries {
		matched := false
		for _, prefix := range prefixes {
			if strings.HasPrefix(key, prefix) {
				matched = true
				break
			}
		}
		if !matched {
			continue
		}
		c.evictList.Remove(elem)
		entry := elem.Value.(*cachedResponse)
		c.currentBytes -= entry.sizeBytes
		delete(c.entries, key)
	}
	if c.currentBytes < 0 {
		c.currentBytes = 0
	}
}

type inFlightGroup struct {
	mu    sync.Mutex
	calls map[string]*inFlightCall
}

type inFlightCall struct {
	done chan struct{}
}

func newInFlightGroup() *inFlightGroup {
	return &inFlightGroup{
		calls: make(map[string]*inFlightCall),
	}
}

// Start checks if a request for key is already in flight.
func (g *inFlightGroup) Start(key string) (waited bool, doneFunc func()) {
	if g == nil {
		return false, func() {}
	}
	g.mu.Lock()
	if call, ok := g.calls[key]; ok {
		g.mu.Unlock()
		<-call.done
		return true, func() {}
	}

	call := &inFlightCall{
		done: make(chan struct{}),
	}
	g.calls[key] = call
	g.mu.Unlock()

	return false, func() {
		g.mu.Lock()
		delete(g.calls, key)
		close(call.done)
		g.mu.Unlock()
	}
}

// Do executes fn with singleflight coalescing and panic safety.
func (g *inFlightGroup) Do(key string, fn func()) {
	if g == nil {
		fn()
		return
	}
	waited, done := g.Start(key)
	if waited {
		return
	}
	defer done()
	fn()
}

// chunkCache caches short-lived immutable HLS video segments (.ts chunks) in memory with a strict byte limit.
type chunkCache struct {
	ttl          time.Duration
	maxBytes     int64
	currentBytes int64
	mu           sync.RWMutex
	entries      map[string]*list.Element
	evictList    *list.List
	stopCh       chan struct{}
	stopOnce     sync.Once
}

func newChunkCache(ttl time.Duration) *chunkCache {
	if ttl <= 0 {
		ttl = 15 * time.Second
	}
	cc := &chunkCache{
		ttl:       ttl,
		maxBytes:  64 * 1024 * 1024, // 64 MB RAM limit for chunks
		entries:   make(map[string]*list.Element),
		evictList: list.New(),
		stopCh:    make(chan struct{}),
	}
	go cc.cleanupLoop()
	return cc
}

func (c *chunkCache) Stop() {
	if c == nil {
		return
	}
	c.stopOnce.Do(func() {
		close(c.stopCh)
	})
}

func (c *chunkCache) cleanupLoop() {
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-c.stopCh:
			return
		case <-ticker.C:
			c.mu.Lock()
			now := time.Now()
			// Evict expired entries from back to front
			for elem := c.evictList.Back(); elem != nil; {
				prev := elem.Prev()
				entry := elem.Value.(*cachedResponse)
				if now.Sub(entry.storedAt) > c.ttl {
					c.evictList.Remove(elem)
					delete(c.entries, entry.key)
					c.currentBytes -= entry.sizeBytes
				}
				elem = prev
			}
			c.mu.Unlock()
		}
	}
}

func (c *chunkCache) Get(key string) ([]byte, string, bool) {
	if c == nil {
		return nil, "", false
	}
	c.mu.RLock()
	elem, ok := c.entries[key]
	if !ok {
		c.mu.RUnlock()
		return nil, "", false
	}
	entry := elem.Value.(*cachedResponse)
	if time.Since(entry.storedAt) > c.ttl {
		c.mu.RUnlock()
		return nil, "", false
	}
	entry.lastAccessed.Store(time.Now().UnixNano())
	payload := entry.payload
	cType := entry.contentType
	c.mu.RUnlock()

	return payload, cType, true
}

func (c *chunkCache) Set(key string, payload []byte, contentType string) {
	if c == nil || len(payload) == 0 {
		return
	}

	entrySize := int64(len(payload) + len(key) + len(contentType) + 64)
	if entrySize > c.maxBytes {
		return
	}

	buf := make([]byte, len(payload))
	copy(buf, payload)
	now := time.Now()
	nowNano := now.UnixNano()

	c.mu.Lock()
	defer c.mu.Unlock()

	if elem, exists := c.entries[key]; exists {
		c.evictList.MoveToFront(elem)
		entry := elem.Value.(*cachedResponse)
		c.currentBytes += entrySize - entry.sizeBytes
		entry.payload = buf
		entry.contentType = contentType
		entry.storedAt = now
		entry.sizeBytes = entrySize
		entry.lastAccessed.Store(nowNano)
	} else {
		entry := &cachedResponse{
			key:         key,
			payload:     buf,
			contentType: contentType,
			storedAt:    now,
			sizeBytes:   entrySize,
		}
		entry.lastAccessed.Store(nowNano)
		elem := c.evictList.PushFront(entry)
		c.entries[key] = elem
		c.currentBytes += entrySize
	}

	// Evict LRU entries if exceeding budget
	for c.currentBytes > c.maxBytes && c.evictList.Len() > 0 {
		oldest := selectLRUVictim(c.evictList)
		if oldest == nil {
			break
		}
		c.evictList.Remove(oldest)
		e := oldest.Value.(*cachedResponse)
		delete(c.entries, e.key)
		c.currentBytes -= e.sizeBytes
	}
}

func (c *chunkCache) Clear() {
	if c == nil {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.entries = make(map[string]*list.Element)
	c.evictList.Init()
	c.currentBytes = 0
}

// StartTempFileJanitor sweeps temporary M3U playlist scratch files older than maxAge.
func StartTempFileJanitor(ctx context.Context, maxAge time.Duration) {
	dirs := []string{os.TempDir(), "/tmp"}
	sweep := func() {
		cutoff := time.Now().Add(-maxAge)
		seen := make(map[string]bool)
		for _, dir := range dirs {
			if dir == "" || seen[dir] {
				continue
			}
			seen[dir] = true
			entries, err := os.ReadDir(dir)
			if err != nil {
				continue
			}
			for _, entry := range entries {
				name := entry.Name()
				if entry.IsDir() || (!strings.Contains(name, "iptv-proxy") && !strings.HasSuffix(name, ".iptv-proxy.m3u")) {
					continue
				}
				info, err := entry.Info()
				if err == nil && info.ModTime().Before(cutoff) {
					path := filepath.Join(dir, name)
					if errRem := os.Remove(path); errRem == nil {
						log.Printf("[iptv-proxy] Janitor purged stale temp file: %s", path)
					}
				}
			}
		}
	}

	// Run once immediately on startup
	sweep()

	go func() {
		ticker := time.NewTicker(15 * time.Minute)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				sweep()
			}
		}
	}()
}
