package server

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

const (
	logoCacheMaxAge    = 30 * 24 * time.Hour
	logoCacheMaxBytes  = 5 * 1024 * 1024 // 5 MB max per logo image
	logoNegativeTTL    = 10 * time.Minute
	logoBrowserUA      = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36"
)

var logoKeyRegex = regexp.MustCompile(`^[0-9a-f]{32}$`)

type logoMeta struct {
	URL         string `json:"url"`
	ContentType string `json:"content_type"`
	FetchedAt   int64  `json:"fetched_at"`
}

// LogoCache downloads, caches on disk, and serves channel logos through the proxy
// so players like TiviMate are not blocked by Imgur (429/403) or Wikimedia (403).
type LogoCache struct {
	dir        string
	mu         sync.RWMutex
	urls       map[string]string
	failUntil  map[string]time.Time
	indexDirty bool
	inFlight   *inFlightGroup
	client     *http.Client
	rateMu     sync.Mutex
	lastFetch  map[string]time.Time
}

// NewLogoCache creates a disk-backed LogoCache under dir.
func NewLogoCache(dir string) *LogoCache {
	lc := &LogoCache{
		dir:       dir,
		urls:      make(map[string]string),
		failUntil: make(map[string]time.Time),
		inFlight:  newInFlightGroup(),
		lastFetch: make(map[string]time.Time),
		client: &http.Client{
			Timeout: 15 * time.Second,
		},
	}
	if dir != "" {
		if err := os.MkdirAll(dir, 0755); err != nil {
			log.Printf("[iptv-proxy] Warning: failed to create logo cache dir %s: %v", dir, err)
		} else {
			lc.loadIndex()
		}
	}
	return lc
}

func logoURLKey(rawURL string) string {
	sum := sha256.Sum256([]byte(rawURL))
	return hex.EncodeToString(sum[:])[:32]
}

func isValidLogoHTTPURL(rawURL string) bool {
	u, err := url.Parse(rawURL)
	if err != nil {
		return false
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return false
	}
	return u.Host != ""
}

// shouldProxyLogoURL returns true for Music Internet channels and for hosts known to block
// IPTV players directly (Imgur 429/403, Wikimedia 403).
func shouldProxyLogoURL(rawURL string, alwaysProxy bool) bool {
	if !isValidLogoHTTPURL(rawURL) {
		return false
	}
	if alwaysProxy {
		return true
	}
	u, err := url.Parse(rawURL)
	if err != nil {
		return false
	}
	host := strings.ToLower(u.Hostname())
	return host == "i.imgur.com" ||
		host == "imgur.com" ||
		strings.HasSuffix(host, ".imgur.com") ||
		host == "upload.wikimedia.org"
}

func (lc *LogoCache) indexPath() string {
	return filepath.Join(lc.dir, "index.json")
}

func (lc *LogoCache) dataPath(key string) string {
	return filepath.Join(lc.dir, key+".img")
}

func (lc *LogoCache) metaPath(key string) string {
	return filepath.Join(lc.dir, key+".json")
}

func (lc *LogoCache) loadIndex() {
	raw, err := os.ReadFile(lc.indexPath())
	if err != nil {
		return
	}
	var loaded map[string]string
	if err := json.Unmarshal(raw, &loaded); err != nil {
		return
	}
	lc.mu.Lock()
	for k, v := range loaded {
		if logoKeyRegex.MatchString(k) && isValidLogoHTTPURL(v) {
			lc.urls[k] = v
		}
	}
	lc.mu.Unlock()
}

func (lc *LogoCache) saveIndexAsync() {
	if lc.dir == "" {
		return
	}
	lc.mu.Lock()
	if !lc.indexDirty {
		lc.mu.Unlock()
		return
	}
	snapshot := make(map[string]string, len(lc.urls))
	for k, v := range lc.urls {
		snapshot[k] = v
	}
	lc.indexDirty = false
	lc.mu.Unlock()

	raw, err := json.Marshal(snapshot)
	if err != nil {
		return
	}
	tmp := lc.indexPath() + ".tmp"
	if err := os.WriteFile(tmp, raw, 0644); err == nil {
		_ = os.Rename(tmp, lc.indexPath())
	}
}

// RegisterURL records rawURL in the cache index and returns its 32-char hex key.
func (lc *LogoCache) RegisterURL(rawURL string) string {
	if lc == nil {
		return ""
	}
	trimmed := strings.TrimSpace(rawURL)
	if !isValidLogoHTTPURL(trimmed) {
		return ""
	}
	key := logoURLKey(trimmed)
	lc.mu.Lock()
	if _, exists := lc.urls[key]; !exists {
		lc.urls[key] = trimmed
		lc.indexDirty = true
	}
	dirty := lc.indexDirty
	lc.mu.Unlock()

	if dirty {
		go lc.saveIndexAsync()
	}
	return key
}

// ResolveURL looks up the original remote URL for a registered cache key.
func (lc *LogoCache) ResolveURL(key string) (string, bool) {
	if lc == nil || !logoKeyRegex.MatchString(key) {
		return "", false
	}
	lc.mu.RLock()
	u, ok := lc.urls[key]
	lc.mu.RUnlock()
	if ok && u != "" {
		return u, true
	}
	if lc.dir != "" {
		if raw, err := os.ReadFile(lc.metaPath(key)); err == nil {
			var meta logoMeta
			if json.Unmarshal(raw, &meta) == nil && isValidLogoHTTPURL(meta.URL) {
				lc.mu.Lock()
				lc.urls[key] = meta.URL
				lc.mu.Unlock()
				return meta.URL, true
			}
		}
	}
	return "", false
}

func (lc *LogoCache) readCachedFile(key string) ([]byte, logoMeta, bool, bool) {
	if lc == nil || lc.dir == "" {
		return nil, logoMeta{}, false, false
	}
	data, err := os.ReadFile(lc.dataPath(key))
	if err != nil || len(data) == 0 {
		return nil, logoMeta{}, false, false
	}
	var meta logoMeta
	if rawMeta, errM := os.ReadFile(lc.metaPath(key)); errM == nil {
		_ = json.Unmarshal(rawMeta, &meta)
	}
	if meta.ContentType == "" {
		meta.ContentType = http.DetectContentType(data)
	}
	isStale := meta.FetchedAt == 0 || time.Since(time.Unix(meta.FetchedAt, 0)) > logoCacheMaxAge
	return data, meta, true, isStale
}

func (lc *LogoCache) writeCachedFile(key, rawURL, contentType string, data []byte) {
	if lc == nil || lc.dir == "" || len(data) == 0 {
		return
	}
	tmpImg := lc.dataPath(key) + ".tmp"
	if err := os.WriteFile(tmpImg, data, 0644); err != nil {
		return
	}
	if err := os.Rename(tmpImg, lc.dataPath(key)); err != nil {
		_ = os.Remove(tmpImg)
		return
	}

	meta := logoMeta{
		URL:         rawURL,
		ContentType: contentType,
		FetchedAt:   time.Now().Unix(),
	}
	if rawMeta, err := json.Marshal(meta); err == nil {
		tmpMeta := lc.metaPath(key) + ".tmp"
		if err := os.WriteFile(tmpMeta, rawMeta, 0644); err == nil {
			_ = os.Rename(tmpMeta, lc.metaPath(key))
		}
	}
}

func (lc *LogoCache) waitHostPace(host string) {
	// Gentle pacing for Imgur/Wikimedia to avoid HTTP 429 burst bans when TiviMate syncs all logos at once.
	var minGap time.Duration
	lower := strings.ToLower(host)
	if lower == "i.imgur.com" || lower == "imgur.com" || strings.HasSuffix(lower, ".imgur.com") {
		minGap = 150 * time.Millisecond
	} else if lower == "upload.wikimedia.org" {
		minGap = 250 * time.Millisecond
	}
	if minGap <= 0 {
		return
	}

	lc.rateMu.Lock()
	prev := lc.lastFetch[lower]
	now := time.Now()
	wait := minGap - now.Sub(prev)
	if wait > 0 {
		lc.lastFetch[lower] = now.Add(wait)
	} else {
		lc.lastFetch[lower] = now
	}
	lc.rateMu.Unlock()

	if wait > 0 {
		time.Sleep(wait)
	}
}

func (lc *LogoCache) fetchAndCache(key, rawURL string) ([]byte, string, bool) {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return nil, "", false
	}

	for attempt := 0; attempt < 2; attempt++ {
		lc.waitHostPace(parsed.Hostname())

		req, errReq := http.NewRequest(http.MethodGet, rawURL, nil)
		if errReq != nil {
			return nil, "", false
		}
		req.Header.Set("User-Agent", logoBrowserUA)
		req.Header.Set("Accept", "image/avif,image/webp,image/apng,image/svg+xml,image/*,*/*;q=0.8")
		req.Header.Set("Accept-Language", "en-US,en;q=0.9,fr;q=0.8")

		resp, errDo := lc.client.Do(req)
		if errDo != nil {
			log.Printf("[iptv-proxy] Logo fetch failed for %s: %v", parsed.Host, errDo)
			if attempt == 0 {
				time.Sleep(400 * time.Millisecond)
				continue
			}
			return nil, "", false
		}

		if resp.StatusCode == http.StatusTooManyRequests && attempt == 0 {
			wait := 1500 * time.Millisecond
			if ra := strings.TrimSpace(resp.Header.Get("Retry-After")); ra != "" {
				if secs, errS := strconv.Atoi(ra); errS == nil && secs > 0 {
					if secs > 3 {
						secs = 3
					}
					wait = time.Duration(secs) * time.Second
				}
			}
			resp.Body.Close()
			time.Sleep(wait)
			continue
		}

		if resp.StatusCode != http.StatusOK {
			resp.Body.Close()
			log.Printf("[iptv-proxy] Logo upstream %s returned status %d", rawURL, resp.StatusCode)
			return nil, "", false
		}

		data, errRead := io.ReadAll(io.LimitReader(resp.Body, logoCacheMaxBytes+1))
		resp.Body.Close()
		if errRead != nil || len(data) == 0 || len(data) > logoCacheMaxBytes {
			return nil, "", false
		}

		contentType := strings.TrimSpace(strings.Split(resp.Header.Get("Content-Type"), ";")[0])
		if !strings.HasPrefix(strings.ToLower(contentType), "image/") {
			detected := http.DetectContentType(data)
			if !strings.HasPrefix(strings.ToLower(detected), "image/") {
				return nil, "", false
			}
			contentType = detected
		}

		lc.writeCachedFile(key, rawURL, contentType, data)
		return data, contentType, true
	}
	return nil, "", false
}

// GetOrFetch returns cached logo bytes, downloading from upstream on cache miss.
func (lc *LogoCache) GetOrFetch(key string) ([]byte, string, bool) {
	if lc == nil || !logoKeyRegex.MatchString(key) {
		return nil, "", false
	}

	if data, meta, found, isStale := lc.readCachedFile(key); found && !isStale {
		return data, meta.ContentType, true
	}

	rawURL, ok := lc.ResolveURL(key)
	if !ok {
		return nil, "", false
	}

	lc.mu.RLock()
	failUntil := lc.failUntil[key]
	lc.mu.RUnlock()
	if !failUntil.IsZero() && time.Now().Before(failUntil) {
		if data, meta, found, _ := lc.readCachedFile(key); found {
			return data, meta.ContentType, true
		}
		return nil, "", false
	}

	var resultData []byte
	var resultCT string
	var resultOK bool

	lc.inFlight.Do(key, func() {
		if data, meta, found, isStale := lc.readCachedFile(key); found && !isStale {
			resultData, resultCT, resultOK = data, meta.ContentType, true
			return
		}
		data, ct, okFetch := lc.fetchAndCache(key, rawURL)
		if okFetch {
			lc.mu.Lock()
			delete(lc.failUntil, key)
			lc.mu.Unlock()
			resultData, resultCT, resultOK = data, ct, true
			return
		}
		// Serve stale cached copy if upstream temporarily failed
		if staleData, staleMeta, found, _ := lc.readCachedFile(key); found {
			resultData, resultCT, resultOK = staleData, staleMeta.ContentType, true
			return
		}
		lc.mu.Lock()
		lc.failUntil[key] = time.Now().Add(logoNegativeTTL)
		lc.mu.Unlock()
	})

	if !resultOK {
		if data, meta, found, _ := lc.readCachedFile(key); found {
			return data, meta.ContentType, true
		}
	}
	return resultData, resultCT, resultOK
}

// buildProxyLogoURL returns a proxy URL for rawURL when proxying is enabled for that URL.
func (c *Config) buildProxyLogoURL(ctx *gin.Context, rawURL string, alwaysProxy bool) string {
	norm := normalizeMediaIconURL(rawURL)
	if norm == "" || c == nil || c.logoCache == nil {
		return norm
	}
	if !shouldProxyLogoURL(norm, alwaysProxy) {
		return norm
	}
	key := c.logoCache.RegisterURL(norm)
	if key == "" {
		return norm
	}

	scheme := "http"
	host := ""
	if ctx != nil && ctx.Request != nil {
		host = strings.TrimSpace(ctx.Request.Host)
		if ctx.Request.TLS != nil || strings.EqualFold(strings.TrimSpace(ctx.GetHeader("X-Forwarded-Proto")), "https") || c.HTTPS {
			scheme = "https"
		}
	}
	if host == "" {
		return norm
	}
	prefix := strings.TrimRight(c.CustomEndpoint, "/")
	return scheme + "://" + host + prefix + "/logo/" + key
}

func (c *Config) handleLogoProxy(ctx *gin.Context) {
	if c == nil || c.logoCache == nil {
		ctx.Status(http.StatusNotFound)
		return
	}
	key := strings.TrimSpace(ctx.Param("key"))
	if !logoKeyRegex.MatchString(key) {
		ctx.Status(http.StatusBadRequest)
		return
	}
	data, contentType, ok := c.logoCache.GetOrFetch(key)
	if !ok || len(data) == 0 {
		ctx.Status(http.StatusNotFound)
		return
	}
	ctx.Header("Cache-Control", "public, max-age=604800")
	ctx.Header("Access-Control-Allow-Origin", "*")
	ctx.Data(http.StatusOK, contentType, data)
}
