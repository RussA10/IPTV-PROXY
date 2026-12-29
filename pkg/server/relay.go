package server

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"path"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gin-gonic/gin"
)

const (
	tsPacket        = 188
	tsSyncByte      = 0x47
	packetsPerChunk = 70
	chunkSize       = tsPacket * packetsPerChunk // 13,160 bytes (exact 188-byte TS multiple)
	subscriberBuf   = 256                        // ~3.37 MB buffer per client

	stallTimeout = 12 * time.Second
	healthyAfter = 10 * time.Second
)

// RefChunk wraps an aligned byte slice from sync.Pool with atomic reference counting.
type RefChunk struct {
	data []byte
	n    int
	refs int32
}

var chunkPool = sync.Pool{
	New: func() interface{} {
		return &RefChunk{
			data: make([]byte, chunkSize),
		}
	},
}

func acquireChunk() *RefChunk {
	c := chunkPool.Get().(*RefChunk)
	atomic.StoreInt32(&c.refs, 1)
	c.n = 0
	return c
}

func (c *RefChunk) Retain() {
	atomic.AddInt32(&c.refs, 1)
}

func (c *RefChunk) Release() {
	if atomic.AddInt32(&c.refs, -1) == 0 {
		chunkPool.Put(c)
	}
}

type relaySubscriber struct {
	ip          string
	ch          chan *RefChunk
	done        chan struct{}
	closeOnce   sync.Once
	dropped     int64
	lastDropLog atomic.Int64
}

func (s *relaySubscriber) close() {
	s.closeOnce.Do(func() {
		close(s.done)
	})
}

// ActiveStreamInfo contains metrics about currently multiplexed live channels.
type ActiveStreamInfo struct {
	Key           string    `json:"key"`
	URL           string    `json:"url"`
	Viewers       int       `json:"viewers"`
	StartedAt     time.Time `json:"started_at"`
	Duration      string    `json:"duration"`
	Reconnections int       `json:"reconnections"`
	DroppedChunks int64     `json:"dropped_chunks"`
	ClientIPs     []string  `json:"client_ips"`
}

type streamRelay struct {
	hub           *StreamHub
	streamKey     string
	oriURL        *url.URL
	contentType   string
	header        http.Header
	ready         chan struct{}
	upstreamErr   error
	ts            bool
	startedAt     time.Time
	reconnections int

	mu          sync.Mutex
	subscribers map[*relaySubscriber]bool
	cancel      context.CancelFunc
	connCancel  context.CancelFunc
	active      bool
}

// directStreamTap allows the Admin Stream Inspector to tap into an active Direct 1:1 stream
// in memory with zero additional upstream provider connections and zero user slot consumption.
type directStreamTap struct {
	clientID     string
	upstreamPath string
	contentType  string
	subCount     int32
	mu           sync.Mutex
	subscribers  map[chan []byte]struct{}
	closed       bool
}

func (t *directStreamTap) HasSubscribers() bool {
	return t != nil && atomic.LoadInt32(&t.subCount) > 0
}

func (t *directStreamTap) Broadcast(data []byte) {
	if t == nil || len(data) == 0 || atomic.LoadInt32(&t.subCount) <= 0 {
		return
	}
	cp := make([]byte, len(data))
	copy(cp, data)

	t.mu.Lock()
	defer t.mu.Unlock()
	if t.closed {
		return
	}
	for ch := range t.subscribers {
		select {
		case ch <- cp:
		default:
			// Drop if inspector buffer is temporarily full so primary stream never stalls
		}
	}
}

// StreamHub manages multiplexed live stream relays so multiple devices watching
// the same channel share a single upstream connection to the IPTV provider,
// with automatic packet alignment, memory-pooled buffers, and drop/stall reconnection.
type StreamHub struct {
	mu         sync.Mutex
	relays     map[string]*streamRelay
	directTaps []*directStreamTap
}

func newStreamHub() *StreamHub {
	return &StreamHub{
		relays:     make(map[string]*streamRelay),
		directTaps: make([]*directStreamTap, 0),
	}
}

func normalizeStreamMatchKey(k string) string {
	k = strings.TrimSpace(k)
	if k == "" {
		return ""
	}
	base := path.Base(k)
	ext := path.Ext(base)
	return strings.ToLower(strings.TrimSuffix(base, ext))
}

func (h *StreamHub) RegisterDirectTap(clientID, upstreamPath, contentType string) *directStreamTap {
	if h == nil {
		return nil
	}
	tap := &directStreamTap{
		clientID:     clientID,
		upstreamPath: upstreamPath,
		contentType:  contentType,
		subscribers:  make(map[chan []byte]struct{}),
	}
	h.mu.Lock()
	h.directTaps = append(h.directTaps, tap)
	h.mu.Unlock()
	return tap
}

func (h *StreamHub) UnregisterDirectTap(tap *directStreamTap) {
	if h == nil || tap == nil {
		return
	}
	h.mu.Lock()
	for i, t := range h.directTaps {
		if t == tap {
			h.directTaps = append(h.directTaps[:i], h.directTaps[i+1:]...)
			break
		}
	}
	h.mu.Unlock()

	tap.mu.Lock()
	tap.closed = true
	for ch := range tap.subscribers {
		close(ch)
		delete(tap.subscribers, ch)
	}
	atomic.StoreInt32(&tap.subCount, 0)
	tap.mu.Unlock()
}

// TryAttachExistingRelay attaches an Admin Inspector request to an already-running multiplexed relay if one matches.
func (h *StreamHub) TryAttachExistingRelay(ctx *gin.Context, candidateKeys ...string) bool {
	if h == nil {
		return false
	}
	var matched *streamRelay
	h.mu.Lock()
	for _, cand := range candidateKeys {
		cand = strings.TrimSpace(cand)
		if cand == "" {
			continue
		}
		if r, ok := h.relays[cand]; ok && r.active {
			matched = r
			break
		}
		normCand := normalizeStreamMatchKey(cand)
		if normCand == "" {
			continue
		}
		for k, r := range h.relays {
			if r.active && normalizeStreamMatchKey(k) == normCand {
				matched = r
				break
			}
		}
		if matched != nil {
			break
		}
	}
	h.mu.Unlock()

	if matched == nil {
		return false
	}

	select {
	case <-matched.ready:
	case <-ctx.Request.Context().Done():
		return true
	case <-time.After(5 * time.Second):
		return false
	}
	if matched.upstreamErr != nil {
		return false
	}

	sub := &relaySubscriber{
		ip:   "admin-inspector(" + ctx.ClientIP() + ")",
		ch:   make(chan *RefChunk, subscriberBuf),
		done: make(chan struct{}),
	}

	matched.mu.Lock()
	if !matched.active {
		matched.mu.Unlock()
		return false
	}
	matched.subscribers[sub] = true
	contentType := matched.contentType
	header := matched.header.Clone()
	matched.mu.Unlock()

	defer func() {
		matched.mu.Lock()
		delete(matched.subscribers, sub)
		matched.mu.Unlock()
		sub.close()
		for {
			select {
			case chunk := <-sub.ch:
				if chunk != nil {
					chunk.Release()
				}
			default:
				return
			}
		}
	}()

	if contentType != "" {
		ctx.Header("Content-Type", contentType)
	} else {
		ctx.Header("Content-Type", "video/mp2t")
	}
	if header != nil {
		mergeHttpHeader(ctx.Writer.Header(), header)
	}
	ctx.Header("Access-Control-Allow-Origin", "*")
	ctx.Header("Cache-Control", "no-cache, no-store, must-revalidate")
	ctx.Status(http.StatusOK)

	ctx.Stream(func(w io.Writer) bool {
		select {
		case chunk, ok := <-sub.ch:
			if !ok || chunk == nil {
				return false
			}
			_, err := w.Write(chunk.data[:chunk.n])
			chunk.Release()
			if flusher, okF := w.(http.Flusher); okF {
				flusher.Flush()
			}
			return err == nil
		case <-ctx.Request.Context().Done():
			return false
		case <-sub.done:
			return false
		}
	})
	return true
}

// TryAttachDirectTap attaches an Admin Inspector request to an active Direct 1:1 stream in memory
// so inspecting a user's stream uses 0 additional upstream connections and never triggers provider MaxConn bans.
func (h *StreamHub) TryAttachDirectTap(ctx *gin.Context, candidateKeys ...string) bool {
	if h == nil {
		return false
	}
	var matched *directStreamTap
	h.mu.Lock()
	for _, cand := range candidateKeys {
		normCand := normalizeStreamMatchKey(cand)
		if normCand == "" {
			continue
		}
		for _, t := range h.directTaps {
			if normalizeStreamMatchKey(t.clientID) == normCand || normalizeStreamMatchKey(t.upstreamPath) == normCand {
				matched = t
				break
			}
		}
		if matched != nil {
			break
		}
	}
	h.mu.Unlock()

	if matched == nil {
		return false
	}

	ch := make(chan []byte, 96)
	matched.mu.Lock()
	if matched.closed {
		matched.mu.Unlock()
		return false
	}
	matched.subscribers[ch] = struct{}{}
	atomic.AddInt32(&matched.subCount, 1)
	cType := matched.contentType
	matched.mu.Unlock()

	defer func() {
		matched.mu.Lock()
		if _, exists := matched.subscribers[ch]; exists {
			delete(matched.subscribers, ch)
			atomic.AddInt32(&matched.subCount, -1)
		}
		matched.mu.Unlock()
	}()

	if cType != "" {
		ctx.Header("Content-Type", cType)
	} else {
		ctx.Header("Content-Type", "video/mp2t")
	}
	ctx.Header("Access-Control-Allow-Origin", "*")
	ctx.Header("Cache-Control", "no-cache, no-store, must-revalidate")
	ctx.Status(http.StatusOK)

	log.Printf("[iptv-proxy] Admin Inspector tapped into active Direct 1:1 stream %s (0 extra upstream connections used)", matched.clientID)

	synced := false
	ctx.Stream(func(w io.Writer) bool {
		select {
		case data, ok := <-ch:
			if !ok || len(data) == 0 {
				return false
			}
			if !synced {
				syncIdx := -1
				for i := 0; i+tsPacket < len(data); i++ {
					if data[i] == tsSyncByte && data[i+tsPacket] == tsSyncByte {
						syncIdx = i
						break
					}
				}
				if syncIdx >= 0 {
					data = data[syncIdx:]
					synced = true
				} else if len(data) > tsPacket*2 {
					// Not a raw TS stream (e.g. MP4)
					synced = true
				} else {
					return true
				}
			}
			_, err := w.Write(data)
			if flusher, okF := w.(http.Flusher); okF {
				flusher.Flush()
			}
			return err == nil
		case <-ctx.Request.Context().Done():
			return false
		}
	})
	return true
}

// HasActiveViewers returns true if there is at least one active multiplexed relay or direct stream tap.
func (h *StreamHub) HasActiveViewers() bool {
	if h == nil {
		return false
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if len(h.directTaps) > 0 {
		return true
	}
	for _, r := range h.relays {
		r.mu.Lock()
		has := r.active && len(r.subscribers) > 0
		r.mu.Unlock()
		if has {
			return true
		}
	}
	return false
}

// GetActiveStreamsInfo returns a summary of all channels currently being watched.
func (h *StreamHub) GetActiveStreamsInfo() []ActiveStreamInfo {
	h.mu.Lock()
	snapshot := make(map[string]*streamRelay, len(h.relays))
	for k, r := range h.relays {
		snapshot[k] = r
	}
	h.mu.Unlock()

	var list []ActiveStreamInfo
	for key, r := range snapshot {
		r.mu.Lock()
		ips := make([]string, 0, len(r.subscribers))
		var totalDropped int64
		for sub := range r.subscribers {
			ips = append(ips, sub.ip)
			totalDropped += atomic.LoadInt64(&sub.dropped)
		}
		durationStr := time.Since(r.startedAt).Truncate(time.Second).String()
		info := ActiveStreamInfo{
			Key:           key,
			URL:           r.oriURL.String(),
			Viewers:       len(r.subscribers),
			StartedAt:     r.startedAt,
			Duration:      durationStr,
			Reconnections: r.reconnections,
			DroppedChunks: totalDropped,
			ClientIPs:     ips,
		}
		r.mu.Unlock()
		list = append(list, info)
	}
	return list
}

func isTS(begin []byte) bool {
	return len(begin) > tsPacket && begin[0] == tsSyncByte && begin[tsPacket] == tsSyncByte
}

// TryPlaySharedStream checks if the stream can be relayed or attached to an existing relay.
func (h *StreamHub) TryPlaySharedStream(ctx *gin.Context, cfg *Config, client *http.Client, oriURL *url.URL) bool {
	// Only apply shared relay to live streams without Range requests (linear live broadcasts)
	if ctx.Request.Header.Get("Range") != "" {
		return false
	}

	streamKey := oriURL.Path
	if streamKey == "" {
		return false
	}

	h.mu.Lock()
	relay, exists := h.relays[streamKey]
	if !exists {
		reqCtx, cancel := context.WithCancel(context.Background())
		relay = &streamRelay{
			hub:         h,
			streamKey:   streamKey,
			oriURL:      oriURL,
			subscribers: make(map[*relaySubscriber]bool),
			cancel:      cancel,
			active:      true,
			startedAt:   time.Now(),
			ready:       make(chan struct{}),
		}
		h.relays[streamKey] = relay
		h.mu.Unlock()

		// Start upstream reader for this relay
		go relay.startUpstream(reqCtx, cfg, client)
	} else {
		h.mu.Unlock()
	}

	// Wait for upstream connection to be established (up to 8 seconds)
	select {
	case <-relay.ready:
	case <-ctx.Request.Context().Done():
		return true
	case <-time.After(8 * time.Second):
		return false
	}

	if relay.upstreamErr != nil {
		return false
	}

	// Register this client as a subscriber
	sub := &relaySubscriber{
		ip:   ctx.ClientIP(),
		ch:   make(chan *RefChunk, subscriberBuf),
		done: make(chan struct{}),
	}

	relay.mu.Lock()
	if !relay.active {
		relay.mu.Unlock()
		return false
	}
	relay.subscribers[sub] = true
	viewersCount := len(relay.subscribers)
	contentType := relay.contentType
	header := relay.header.Clone()
	relay.mu.Unlock()

	log.Printf("[iptv-proxy] Shared stream hub: Client %s tuned into %s (Active viewers sharing this 1 upstream connection: %d)", ctx.ClientIP(), streamKey, viewersCount)

	defer func() {
		relay.mu.Lock()
		delete(relay.subscribers, sub)
		remaining := len(relay.subscribers)
		relay.mu.Unlock()

		sub.close()
		// Drain unconsumed chunks in channel so they are returned to pool
		for {
			select {
			case chunk := <-sub.ch:
				if chunk != nil {
					chunk.Release()
				}
			default:
				goto drained
			}
		}
	drained:
		log.Printf("[iptv-proxy] Client %s disconnected from %s (Remaining viewers: %d)", ctx.ClientIP(), streamKey, remaining)

		if remaining == 0 {
			// Grace period before tearing down upstream in case viewer is just reconnecting/switching
			time.AfterFunc(3*time.Second, func() {
				relay.mu.Lock()
				if len(relay.subscribers) == 0 && relay.active {
					relay.active = false
					relay.cancel()
					h.mu.Lock()
					delete(h.relays, streamKey)
					h.mu.Unlock()
					log.Printf("[iptv-proxy] Shared stream hub: Closed upstream for %s (no remaining viewers)", streamKey)
				}
				relay.mu.Unlock()
			})
		}
	}()

	// Send headers
	if contentType != "" {
		ctx.Header("Content-Type", contentType)
	}
	if header != nil {
		mergeHttpHeader(ctx.Writer.Header(), header)
	}
	ctx.Status(http.StatusOK)

	// Stream chunks to viewer
	ctx.Stream(func(w io.Writer) bool {
		select {
		case chunk, ok := <-sub.ch:
			if !ok || chunk == nil {
				return false
			}
			_, err := w.Write(chunk.data[:chunk.n])
			chunk.Release()
			return err == nil
		case <-ctx.Request.Context().Done():
			return false
		case <-sub.done:
			return false
		}
	})

	return true
}

func (r *streamRelay) setConnCancel(cancel context.CancelFunc) {
	r.mu.Lock()
	old := r.connCancel
	r.connCancel = cancel
	r.mu.Unlock()
	if old != nil {
		old()
	}
}

func (r *streamRelay) cancelConn() {
	r.mu.Lock()
	cancel := r.connCancel
	r.mu.Unlock()
	if cancel != nil {
		cancel()
	}
}

func (r *streamRelay) startUpstream(ctx context.Context, cfg *Config, client *http.Client) {
	connCtx, connCancel := context.WithCancel(ctx)
	r.setConnCancel(connCancel)

	resp, err := r.openConn(connCtx, cfg, client, r.oriURL)
	if err != nil || (resp != nil && resp.StatusCode >= 400) {
		if resp != nil && resp.Body != nil {
			_ = resp.Body.Close()
		}
		if err == nil {
			err = fmt.Errorf("upstream returned status %d", resp.StatusCode)
		}
		log.Printf("[iptv-proxy] Error opening shared stream for %s: %v", r.streamKey, err)
		r.upstreamErr = err
		close(r.ready)
		r.hub.mu.Lock()
		delete(r.hub.relays, r.streamKey)
		r.hub.mu.Unlock()
		r.cancel()
		return
	}

	reader := bufio.NewReaderSize(resp.Body, chunkSize*2)
	begin, _ := reader.Peek(tsPacket + 1)

	r.mu.Lock()
	r.contentType = resp.Header.Get("Content-Type")
	r.header = resp.Header.Clone()
	r.ts = isTS(begin)
	r.mu.Unlock()
	close(r.ready)

	r.runStreamLoop(ctx, cfg, client, resp, reader)
}

func (r *streamRelay) openConn(ctx context.Context, cfg *Config, client *http.Client, targetURL *url.URL) (*http.Response, error) {
	ginCtx := &gin.Context{
		Request: (&http.Request{
			Method: "GET",
			URL:    targetURL,
			Header: make(http.Header),
		}).WithContext(ctx),
	}
	return cfg.forwardStreamRequest(ginCtx, client, targetURL, false)
}

// broadcast fans out a reference-counted chunk to all active subscribers.
func (r *streamRelay) broadcast(chunk *RefChunk) bool {
	r.mu.Lock()
	defer r.mu.Unlock()

	for sub := range r.subscribers {
		chunk.Retain()
		select {
		case sub.ch <- chunk:
		default:
			// Client buffer backed up (slow client network) -> drop chunk for this client only to avoid stalling hub
			chunk.Release()
			totalDropped := atomic.AddInt64(&sub.dropped, 1)
			nowUnix := time.Now().Unix()
			prevLog := sub.lastDropLog.Load()
			if nowUnix-prevLog >= 30 && sub.lastDropLog.CompareAndSwap(prevLog, nowUnix) {
				log.Printf("[iptv-proxy] Slow client %s on %s: dropped chunk(s) due to full buffer (total dropped=%d)", sub.ip, r.streamKey, totalDropped)
			}
		}
	}
	return len(r.subscribers) > 0
}

// broadcastDiscontinuity injects a 188-byte MPEG-TS Adaptation packet with Discontinuity Indicator bit (0x80)
// so hardware decoders smoothly reset PCR/PTS clocks during mid-stream failover.
func (r *streamRelay) broadcastDiscontinuity() {
	chunk := acquireChunk()
	pkt := chunk.data[:tsPacket]
	pkt[0] = tsSyncByte // 0x47
	pkt[1] = 0x1F       // Null/Adaptation PID 0x1FFF
	pkt[2] = 0xFF
	pkt[3] = 0x20       // Adaptation field only, no payload
	pkt[4] = 183        // Adaptation field length
	pkt[5] = 0x80       // Discontinuity indicator = 1 (bit 7)
	for i := 6; i < tsPacket; i++ {
		pkt[i] = 0xFF   // Stuffing bytes
	}
	chunk.n = tsPacket
	r.broadcast(chunk)
	chunk.Release()
}

func (r *streamRelay) runStreamLoop(ctx context.Context, cfg *Config, client *http.Client, initialResp *http.Response, initialReader *bufio.Reader) {
	currentResp := initialResp
	currentReader := initialReader

	defer func() {
		if currentResp != nil && currentResp.Body != nil {
			_ = currentResp.Body.Close()
		}
		r.hub.mu.Lock()
		delete(r.hub.relays, r.streamKey)
		r.hub.mu.Unlock()

		r.mu.Lock()
		r.active = false
		for sub := range r.subscribers {
			sub.close()
		}
		r.mu.Unlock()
	}()

	var partialBuf [tsPacket]byte
	partialLen := 0
	openedAt := time.Now()

	// Watchdog timer: drops connection if upstream is silent for stallTimeout
	watchdog := time.AfterFunc(stallTimeout, func() {
		log.Printf("[iptv-proxy] Upstream for %s stalled (>%v silent), dropping for reconnect", r.streamKey, stallTimeout)
		r.cancelConn()
	})
	defer watchdog.Stop()

	retries := []time.Duration{0, 300 * time.Millisecond, 800 * time.Millisecond, 1500 * time.Millisecond, 3000 * time.Millisecond}
	attempt := 0

	for {
		select {
		case <-ctx.Done():
			return
		default:
		}

		chunk := acquireChunk()
		n, readErr := currentReader.Read(chunk.data)
		if n > 0 {
			watchdog.Reset(stallTimeout)
			if partialLen > 0 {
				// Reassemble partial packet from previous read without heap slice growth
				pChunk := acquireChunk()
				prevLen := partialLen
				copy(pChunk.data, partialBuf[:prevLen])
				total := prevLen + n
				partialLen = 0
				if total <= len(pChunk.data) {
					copy(pChunk.data[prevLen:], chunk.data[:n])
				} else {
					// Fallback if chunk is at max capacity
					combined := make([]byte, total)
					copy(combined, pChunk.data[:total-n])
					copy(combined[total-n:], chunk.data[:n])
					if r.ts {
						whole := total - (total % tsPacket)
						partialLen = copy(partialBuf[:], combined[whole:])
						total = whole
					}
					if total > 0 {
						// Split into chunk-sized broadcasts
						for off := 0; off < total; {
							take := total - off
							if take > len(pChunk.data) {
								take = len(pChunk.data)
							}
							subChunk := acquireChunk()
							copy(subChunk.data, combined[off:off+take])
							subChunk.n = take
							if !r.broadcast(subChunk) {
								subChunk.Release()
								pChunk.Release()
								chunk.Release()
								return
							}
							subChunk.Release()
							off += take
						}
					}
					pChunk.Release()
					goto afterBroadcast
				}
				if r.ts {
					whole := total - (total % tsPacket)
					if whole < total {
						partialLen = copy(partialBuf[:], pChunk.data[whole:total])
					}
					total = whole
				}
				pChunk.n = total
				if pChunk.n > 0 {
					if !r.broadcast(pChunk) {
						pChunk.Release()
						chunk.Release()
						return
					}
				}
				pChunk.Release()
			} else {
				if r.ts {
					whole := n - (n % tsPacket)
					if whole < n {
						partialLen = copy(partialBuf[:], chunk.data[whole:n])
					}
					chunk.n = whole
				} else {
					chunk.n = n
				}

				if chunk.n > 0 {
					if !r.broadcast(chunk) {
						chunk.Release()
						return
					}
				}
			}
		}
	afterBroadcast:
		chunk.Release()

		if readErr == nil {
			continue
		}

		// Read error / EOF / Drop -> Reconnect or failover across backup URLs while viewers are still waiting
		_ = currentResp.Body.Close()
		partialLen = 0
		watchdog.Stop()

		if time.Since(openedAt) >= healthyAfter {
			attempt = 0
		}

		// Inject MPEG-TS Discontinuity Marker before reconnecting to reset decoders smoothly
		if r.ts {
			r.broadcastDiscontinuity()
		}

		// Collect backup URLs for hot-swap failover
		candidateURLs := []*url.URL{r.oriURL}
		if cfg != nil {
			for _, bURLStr := range cfg.GetAllProviderURLs() {
				if bParsed, errP := url.Parse(bURLStr); errP == nil && bParsed.Host != r.oriURL.Host {
					newURL := *r.oriURL
					newURL.Scheme = bParsed.Scheme
					newURL.Host = bParsed.Host
					candidateURLs = append(candidateURLs, &newURL)
				}
			}
		}

		reconnected := false
		for attempt < len(retries) {
			waitDur := retries[attempt]
			attempt++

			select {
			case <-ctx.Done():
				return
			case <-time.After(waitDur):
			}

			// Check if any viewers are still waiting
			r.mu.Lock()
			hasViewers := len(r.subscribers) > 0
			r.mu.Unlock()
			if !hasViewers {
				return
			}

			newConnCtx, newConnCancel := context.WithCancel(ctx)
			r.setConnCancel(newConnCancel)

			// Try candidate URLs in rotation
			targetDialURL := candidateURLs[(attempt-1)%len(candidateURLs)]
			log.Printf("[iptv-proxy] Upstream dropped for %s, attempt %d/%d reconnecting to %s...", r.streamKey, attempt, len(retries), targetDialURL.Host)
			newResp, newErr := r.openConn(newConnCtx, cfg, client, targetDialURL)
			if newErr == nil && newResp != nil && newResp.StatusCode == http.StatusOK {
				currentResp = newResp
				currentReader = bufio.NewReaderSize(newResp.Body, chunkSize*2)
				openedAt = time.Now()
				watchdog.Reset(stallTimeout)
				r.mu.Lock()
				r.reconnections++
				r.mu.Unlock()
				log.Printf("[iptv-proxy] Shared stream for %s reconnected successfully via %s! Viewers unaffected.", r.streamKey, targetDialURL.Host)
				reconnected = true
				break
			}
			if newResp != nil && newResp.Body != nil {
				_ = newResp.Body.Close()
			}
		}

		if !reconnected {
			log.Printf("[iptv-proxy] Upstream reconnect failed for %s after %d attempts", r.streamKey, attempt)
			return
		}
	}
}
