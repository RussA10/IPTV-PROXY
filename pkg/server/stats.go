package server

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/pierre-emmanuelJ/iptv-proxy/pkg/config"
)

const (
	maxConnectionSamples = 8640 // 30 days at 5-minute intervals
	maxHealthLogs        = 500
	maxSystemLogs        = 1000
	maxLatencyHistory    = 24
)

// ConnectionSample represents a point-in-time snapshot of active streams.
type ConnectionSample struct {
	Timestamp int64 `json:"ts"`
	Live      int   `json:"live"`
	Movie     int   `json:"movie"`
	Series    int   `json:"series"`
	Total     int   `json:"total"`
}

// ProviderLatencyPoint stores a timestamped latency probe.
type ProviderLatencyPoint struct {
	Timestamp int64 `json:"ts"`
	LatencyMs int64 `json:"latency_ms"`
	Online    bool  `json:"online"`
}

// ProviderHealthStat tracks uptime and latency for a provider URL.
type ProviderHealthStat struct {
	ID          string                 `json:"id"`
	Name        string                 `json:"name"`
	URL         string                 `json:"url"`
	IsPrimary   bool                   `json:"is_primary"`
	Online      bool                   `json:"online"`
	LatencyMs   int64                  `json:"latency_ms"`
	UptimePct   float64                `json:"uptime_pct"`
	TotalChecks int64                  `json:"total_checks"`
	UpChecks    int64                  `json:"up_checks"`
	LastChecked string                 `json:"last_checked"`
	LastError   string                 `json:"last_error,omitempty"`
	History     []ProviderLatencyPoint `json:"history"`
}

// ContentWatchStat tracks sessions and total watch duration per stream.
type ContentWatchStat struct {
	Key          string `json:"key"`
	StreamID     string `json:"stream_id"`
	Name         string `json:"name"`
	Type         string `json:"type"` // "live" | "movie" | "series"
	Sessions     int64  `json:"sessions"`
	TotalSeconds int64  `json:"total_seconds"`
	LastWatched  string `json:"last_watched"`
}

// UserActivityStat tracks recent connections, duration, device, and limit hits.
type UserActivityStat struct {
	Username          string `json:"username"`
	RecentConnections int64  `json:"recent_connections"`
	TotalDurationSec  int64  `json:"total_duration_sec"`
	AvgDurationSec    int64  `json:"avg_duration_sec"`
	LastIP            string `json:"last_ip"`
	LastDevice        string `json:"last_device"`
	LastSeen          string `json:"last_seen"`
	ActiveConnections int    `json:"active_connections"`
	MaxConnections    int    `json:"max_connections"`
	LimitReached      bool   `json:"limit_reached"`
}

// HealthLogEntry represents an automated health/outage event.
type HealthLogEntry struct {
	ID        string `json:"id"`
	Timestamp string `json:"timestamp"`
	Level     string `json:"level"`    // "info" | "warn" | "error"
	Category  string `json:"category"` // "provider" | "epg" | "stream" | "system"
	Source    string `json:"source"`
	Message   string `json:"message"`
}

// SystemLogEntry represents a captured application log line.
type SystemLogEntry struct {
	Timestamp string `json:"timestamp"`
	Level     string `json:"level"` // "INFO" | "WARN" | "ERROR"
	Message   string `json:"message"`
}

// SystemLogBuffer captures Go standard logger output into an in-memory ring buffer.
type SystemLogBuffer struct {
	mu      sync.RWMutex
	entries []SystemLogEntry
	partial string
}

// NewSystemLogBuffer creates a ring buffer and tees standard log output into it.
func NewSystemLogBuffer() *SystemLogBuffer {
	lb := &SystemLogBuffer{
		entries: make([]SystemLogEntry, 0, maxSystemLogs),
	}
	log.SetOutput(io.MultiWriter(os.Stderr, lb))
	return lb
}

// Write implements io.Writer for log output capture.
func (lb *SystemLogBuffer) Write(p []byte) (int, error) {
	lb.mu.Lock()
	defer lb.mu.Unlock()

	lb.partial += string(p)
	for {
		idx := strings.IndexByte(lb.partial, '\n')
		if idx < 0 {
			break
		}
		line := strings.TrimSpace(lb.partial[:idx])
		lb.partial = lb.partial[idx+1:]
		if line == "" {
			continue
		}
		level := "INFO"
		upper := strings.ToUpper(line)
		if strings.Contains(upper, "ERROR") || strings.Contains(upper, "FATAL") || strings.Contains(upper, "FAILED") {
			level = "ERROR"
		} else if strings.Contains(upper, "WARN") || strings.Contains(upper, "TIMEOUT") || strings.Contains(upper, "SLOW") {
			level = "WARN"
		}
		entry := SystemLogEntry{
			Timestamp: time.Now().UTC().Format(time.RFC3339),
			Level:     level,
			Message:   line,
		}
		if len(lb.entries) >= maxSystemLogs {
			lb.entries = append(lb.entries[1:], entry)
		} else {
			lb.entries = append(lb.entries, entry)
		}
	}
	return len(p), nil
}

// Tail returns the last N entries optionally filtered by level.
func (lb *SystemLogBuffer) Tail(n int, levelFilter string) []SystemLogEntry {
	lb.mu.RLock()
	defer lb.mu.RUnlock()

	if n <= 0 {
		n = 200
	}
	levelFilter = strings.ToUpper(strings.TrimSpace(levelFilter))

	out := make([]SystemLogEntry, 0, n)
	for i := len(lb.entries) - 1; i >= 0 && len(out) < n; i-- {
		e := lb.entries[i]
		if levelFilter != "" && levelFilter != "ALL" && e.Level != levelFilter {
			continue
		}
		out = append(out, e)
	}
	// Reverse to chronological order
	for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
		out[i], out[j] = out[j], out[i]
	}
	return out
}

type persistedStats struct {
	Samples        []ConnectionSample            `json:"samples"`
	ProviderHealth map[string]*ProviderHealthStat `json:"provider_health"`
	ContentStats   map[string]*ContentWatchStat   `json:"content_stats"`
	UserActivity   map[string]*UserActivityStat   `json:"user_activity"`
	HealthLogs     []HealthLogEntry              `json:"health_logs"`
	TrafficTotals  map[string]int64              `json:"traffic_totals"`
}

// StatsCollector aggregates real-time & historical telemetry for v2.0 Statistics.
type StatsCollector struct {
	mu             sync.RWMutex
	cfg            *Config
	path           string
	startedAt      time.Time
	samples        []ConnectionSample
	providerHealth map[string]*ProviderHealthStat
	contentStats   map[string]*ContentWatchStat
	userActivity   map[string]*UserActivityStat
	healthLogs     []HealthLogEntry
	trafficTotals  map[string]int64
	seenSlots      map[string]int64 // slotKey -> last sampled unix ts
	lastSampleTs   int64
	lastProbeTs    int64
	stopCh         chan struct{}
}

// NewStatsCollector initializes and loads persisted stats.
func NewStatsCollector(cfg *Config, path string) *StatsCollector {
	sc := &StatsCollector{
		cfg:            cfg,
		path:           path,
		startedAt:      time.Now(),
		samples:        make([]ConnectionSample, 0, 288),
		providerHealth: make(map[string]*ProviderHealthStat),
		contentStats:   make(map[string]*ContentWatchStat),
		userActivity:   make(map[string]*UserActivityStat),
		healthLogs:     make([]HealthLogEntry, 0, 100),
		trafficTotals:  map[string]int64{"live": 0, "movie": 0, "series": 0},
		seenSlots:      make(map[string]int64),
		stopCh:         make(chan struct{}),
	}
	sc.load()
	return sc
}

func (sc *StatsCollector) load() {
	if sc.path == "" {
		return
	}
	raw, err := os.ReadFile(sc.path)
	if err != nil {
		return
	}
	var p persistedStats
	if err := json.Unmarshal(raw, &p); err != nil {
		return
	}
	if p.Samples != nil {
		sc.samples = p.Samples
	}
	if p.ProviderHealth != nil {
		sc.providerHealth = p.ProviderHealth
	}
	if p.ContentStats != nil {
		sc.contentStats = p.ContentStats
	}
	if p.UserActivity != nil {
		sc.userActivity = p.UserActivity
	}
	if p.HealthLogs != nil {
		sc.healthLogs = p.HealthLogs
	}
	if p.TrafficTotals != nil {
		for k, v := range p.TrafficTotals {
			sc.trafficTotals[k] = v
		}
	}
}

func (sc *StatsCollector) save() {
	if sc.path == "" {
		return
	}
	sc.mu.RLock()
	p := persistedStats{
		Samples:        sc.samples,
		ProviderHealth: sc.providerHealth,
		ContentStats:   sc.contentStats,
		UserActivity:   sc.userActivity,
		HealthLogs:     sc.healthLogs,
		TrafficTotals:  sc.trafficTotals,
	}
	data, err := json.Marshal(p)
	sc.mu.RUnlock()
	if err != nil {
		return
	}
	_ = os.WriteFile(sc.path, data, 0600)
}

// Start launches background polling for active sessions and provider latency.
func (sc *StatsCollector) Start() {
	go func() {
		// Initial provider probe shortly after startup
		time.Sleep(3 * time.Second)
		sc.ProbeProviders()

		sessionTicker := time.NewTicker(15 * time.Second)
		saveTicker := time.NewTicker(2 * time.Minute)
		defer sessionTicker.Stop()
		defer saveTicker.Stop()

		for {
			select {
			case <-sc.stopCh:
				sc.save()
				return
			case <-sessionTicker.C:
				sc.sampleActiveSessions()
				intervalMin := 5
				if sc.cfg != nil && sc.cfg.ProxyConfig != nil && sc.cfg.ProxyConfig.Settings != nil {
					if m := sc.cfg.ProxyConfig.Settings.Get().ProxyNetwork.MonitorIntervalMin; m > 0 {
						intervalMin = m
					}
				}
				if time.Now().Unix()-sc.lastProbeTs >= int64(intervalMin*60) {
					go sc.ProbeProviders()
				}
			case <-saveTicker.C:
				sc.save()
			}
		}
	}()
}

// AddHealthLog records a health/alert event and dispatches webhooks if enabled.
func (sc *StatsCollector) AddHealthLog(level, category, source, message string) {
	buf := make([]byte, 6)
	_, _ = rand.Read(buf)
	entry := HealthLogEntry{
		ID:        hex.EncodeToString(buf),
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Level:     strings.ToLower(level),
		Category:  strings.ToLower(category),
		Source:    source,
		Message:   message,
	}

	sc.mu.Lock()
	sc.healthLogs = append([]HealthLogEntry{entry}, sc.healthLogs...)
	if len(sc.healthLogs) > maxHealthLogs {
		sc.healthLogs = sc.healthLogs[:maxHealthLogs]
	}
	sc.mu.Unlock()

	if level == "error" || level == "warn" {
		go sc.dispatchWebhook(entry)
	}
}

func (sc *StatsCollector) dispatchWebhook(entry HealthLogEntry) {
	if sc.cfg == nil || sc.cfg.ProxyConfig == nil || sc.cfg.ProxyConfig.Settings == nil {
		return
	}
	notif := sc.cfg.ProxyConfig.Settings.Get().Notifications
	if !notif.Enabled {
		return
	}
	if entry.Category == "provider" && entry.Level == "error" && !notif.AlertOnProviderDown {
		return
	}
	if entry.Category == "epg" && !notif.AlertOnEPGFail {
		return
	}

	text := fmt.Sprintf("[IPTV Proxy %s] (%s/%s) %s", strings.ToUpper(entry.Level), entry.Category, entry.Source, entry.Message)
	client := &http.Client{Timeout: 6 * time.Second}

	if notif.DiscordWebhook != "" {
		payload, _ := json.Marshal(map[string]string{"content": text})
		_, _ = client.Post(notif.DiscordWebhook, "application/json", bytes.NewReader(payload))
	}
	if notif.TelegramBotToken != "" && notif.TelegramChatID != "" {
		tgURL := fmt.Sprintf("https://api.telegram.org/bot%s/sendMessage", notif.TelegramBotToken)
		payload, _ := json.Marshal(map[string]string{
			"chat_id": notif.TelegramChatID,
			"text":    text,
		})
		_, _ = client.Post(tgURL, "application/json", bytes.NewReader(payload))
	}
	if notif.CustomWebhookURL != "" {
		payload, _ := json.Marshal(entry)
		_, _ = client.Post(notif.CustomWebhookURL, "application/json", bytes.NewReader(payload))
	}
}

func (sc *StatsCollector) sampleActiveSessions() {
	if sc.cfg == nil || sc.cfg.userManager == nil {
		return
	}
	now := time.Now()
	nowUnix := now.Unix()
	allSlots := sc.cfg.userManager.GetAllActiveSlots()

	var liveCnt, movieCnt, seriesCnt int
	currentSlotKeys := make(map[string]bool)

	sc.mu.Lock()
	for username, slots := range allSlots {
		ua, ok := sc.userActivity[username]
		if !ok {
			ua = &UserActivityStat{Username: username}
			sc.userActivity[username] = ua
		}
		ua.ActiveConnections = len(slots)

		for _, sl := range slots {
			slotKey := fmt.Sprintf("%s|%s|%d", username, sl.StreamID, sl.StartedAt.Unix())
			currentSlotKeys[slotKey] = true

			var meta StreamRoutingTarget
			urlType := inferActiveStreamType(sl.StreamURL, "")
			if urlType == "series" {
				var found bool
				meta, found = sc.cfg.LookupStreamMetadataByType("series_episode", sl.StreamID)
				if !found {
					meta, _ = sc.cfg.LookupStreamMetadataByType("series", sl.StreamID)
				}
			} else {
				var found bool
				meta, found = sc.cfg.LookupStreamMetadataByType(urlType, sl.StreamID)
				if !found {
					meta, _ = sc.cfg.LookupStreamMetadata(sl.StreamID)
				}
			}
			sType := inferActiveStreamType(sl.StreamURL, meta.StreamType)
			if sType != "movie" && sType != "series" {
				sType = "live"
			}
			switch sType {
			case "live":
				liveCnt++
			case "movie":
				movieCnt++
			case "series":
				seriesCnt++
			}

			name := meta.Name
			if name == "" {
				name = fmt.Sprintf("%s #%s", strings.Title(sType), sl.StreamID)
			}
			contentKey := sType + ":" + sl.StreamID
			cs, cok := sc.contentStats[contentKey]
			if !cok {
				cs = &ContentWatchStat{
					Key:      contentKey,
					StreamID: sl.StreamID,
					Name:     name,
					Type:     sType,
				}
				sc.contentStats[contentKey] = cs
			} else if meta.Name != "" {
				cs.Name = meta.Name
			}

			prevTs, seen := sc.seenSlots[slotKey]
			if !seen {
				cs.Sessions++
				ua.RecentConnections++
				sc.seenSlots[slotKey] = nowUnix
			} else {
				delta := nowUnix - prevTs
				if delta > 0 && delta < 120 {
					cs.TotalSeconds += delta
					ua.TotalDurationSec += delta
					sc.trafficTotals[sType] += delta
				}
				sc.seenSlots[slotKey] = nowUnix
			}
			cs.LastWatched = now.UTC().Format(time.RFC3339)

			if sl.IP != "" {
				ua.LastIP = sl.IP
			}
			if ua.LastDevice == "" {
				ua.LastDevice = "IPTV Player"
			}
			ua.LastSeen = now.UTC().Format(time.RFC3339)
			if ua.RecentConnections > 0 {
				ua.AvgDurationSec = ua.TotalDurationSec / ua.RecentConnections
			}
		}
	}

	// Clean up ended slots
	for k := range sc.seenSlots {
		if !currentSlotKeys[k] {
			delete(sc.seenSlots, k)
		}
	}

	// Record 5-minute connection sample (or immediately if samples is empty)
	if len(sc.samples) == 0 || nowUnix-sc.lastSampleTs >= 300 {
		sc.lastSampleTs = nowUnix
		sc.samples = append(sc.samples, ConnectionSample{
			Timestamp: nowUnix,
			Live:      liveCnt,
			Movie:     movieCnt,
			Series:    seriesCnt,
			Total:     liveCnt + movieCnt + seriesCnt,
		})
		if len(sc.samples) > maxConnectionSamples {
			sc.samples = sc.samples[len(sc.samples)-maxConnectionSamples:]
		}
	}
	sc.mu.Unlock()
}

func parseDeviceLabel(ua string) string {
	low := strings.ToLower(ua)
	switch {
	case strings.Contains(low, "tivimate"):
		return "TiviMate"
	case strings.Contains(low, "mytvonline"):
		return "MYTVOnline"
	case strings.Contains(low, "smarters"):
		return "IPTV Smarters"
	case strings.Contains(low, "vlc"):
		return "VLC"
	case strings.Contains(low, "kodi"):
		return "Kodi"
	case strings.Contains(low, "ott navigator"):
		return "OTT Navigator"
	case strings.Contains(low, "sparkle"):
		return "Sparkle TV"
	case strings.Contains(low, "mozilla") || strings.Contains(low, "chrome") || strings.Contains(low, "safari"):
		return "Web Browser"
	default:
		if len(ua) > 24 {
			return ua[:24] + "..."
		}
		return ua
	}
}

// ProbeProviders measures latency and uptime for all enabled providers.
func (sc *StatsCollector) ProbeProviders() {
	if sc.cfg == nil || sc.cfg.ProxyConfig == nil || sc.cfg.ProxyConfig.Provider == nil {
		return
	}
	sc.lastProbeTs = time.Now().Unix()

	providers := sc.cfg.GetEnabledProvidersOrFallback()
	latencyThreshold := int64(800)
	if sc.cfg.ProxyConfig.Settings != nil {
		if ms := sc.cfg.ProxyConfig.Settings.Get().ProxyNetwork.LatencyAlertMs; ms > 0 {
			latencyThreshold = int64(ms)
		}
	}

	client := &http.Client{Timeout: 8 * time.Second}
	if sc.cfg.httpClient != nil && sc.cfg.httpClient.Transport != nil {
		client = &http.Client{Transport: sc.cfg.httpClient.Transport, Timeout: 8 * time.Second}
	}

	for idx, p := range providers {
		base := config.CleanURL(p.XtreamBaseURL)
		if base == "" {
			continue
		}
		probeURL := fmt.Sprintf("%s/player_api.php?username=%s&password=%s",
			strings.TrimRight(base, "/"),
			url.QueryEscape(p.XtreamUser),
			url.QueryEscape(p.XtreamPassword),
		)

		start := time.Now()
		req, err := http.NewRequest(http.MethodGet, probeURL, nil)
		var resp *http.Response
		if err == nil {
			if p.UserAgent != "" {
				req.Header.Set("User-Agent", p.UserAgent)
			}
			resp, err = client.Do(req)
		}
		latency := time.Since(start).Milliseconds()

		online := false
		lastErr := ""
		if err != nil {
			lastErr = err.Error()
		} else {
			resp.Body.Close()
			if resp.StatusCode >= 200 && resp.StatusCode < 400 {
				online = true
			} else {
				lastErr = fmt.Sprintf("HTTP %d", resp.StatusCode)
			}
		}

		statID := p.ID
		if statID == "" {
			statID = fmt.Sprintf("provider-%d", idx)
		}
		name := p.Name
		if name == "" {
			name = fmt.Sprintf("Provider %d", idx+1)
		}

		sc.mu.Lock()
		ph, ok := sc.providerHealth[statID]
		if !ok {
			ph = &ProviderHealthStat{
				ID:        statID,
				Name:      name,
				URL:       base,
				IsPrimary: idx == 0,
			}
			sc.providerHealth[statID] = ph
		}
		wasOnline := ph.Online
		hadChecks := ph.TotalChecks > 0

		ph.Name = name
		ph.URL = base
		ph.IsPrimary = idx == 0
		ph.Online = online
		ph.LatencyMs = latency
		ph.TotalChecks++
		if online {
			ph.UpChecks++
		}
		if ph.TotalChecks > 0 {
			ph.UptimePct = float64(ph.UpChecks) / float64(ph.TotalChecks) * 100.0
		}
		ph.LastChecked = time.Now().UTC().Format(time.RFC3339)
		ph.LastError = lastErr
		ph.History = append(ph.History, ProviderLatencyPoint{
			Timestamp: time.Now().Unix(),
			LatencyMs: latency,
			Online:    online,
		})
		if len(ph.History) > maxLatencyHistory {
			ph.History = ph.History[len(ph.History)-maxLatencyHistory:]
		}
		sc.mu.Unlock()

		if !online && (!hadChecks || wasOnline) {
			sc.AddHealthLog("error", "provider", name, fmt.Sprintf("Provider unreachable (%s)", lastErr))
		} else if online && latency > latencyThreshold {
			sc.AddHealthLog("warn", "provider", name, fmt.Sprintf("High latency detected: %dms (threshold %dms)", latency, latencyThreshold))
		} else if online && hadChecks && !wasOnline {
			sc.AddHealthLog("info", "provider", name, fmt.Sprintf("Provider recovered (%dms)", latency))
		}
	}
}

// GetOverview returns the complete Statistics payload for the given range ("24h", "7d", "30d").
func (sc *StatsCollector) GetOverview(rangeKey string) map[string]interface{} {
	now := time.Now()
	var cutoff int64
	switch rangeKey {
	case "7d":
		cutoff = now.Add(-7 * 24 * time.Hour).Unix()
	case "30d":
		cutoff = now.Add(-30 * 24 * time.Hour).Unix()
	default:
		rangeKey = "24h"
		cutoff = now.Add(-24 * time.Hour).Unix()
	}

	// Live counts from userManager
	var activeUsers, activeLive, activeMovie, activeSeries, totalCapacity int
	userActiveMap := make(map[string]int)
	if sc.cfg != nil && sc.cfg.userManager != nil {
		allSlots := sc.cfg.userManager.GetAllActiveSlots()
		for u, slots := range allSlots {
			if len(slots) > 0 {
				activeUsers++
			}
			userActiveMap[u] = len(slots)
			for _, sl := range slots {
				urlType := inferActiveStreamType(sl.StreamURL, "")
				switch urlType {
				case "movie":
					activeMovie++
				case "series":
					activeSeries++
				default:
					activeLive++
				}
			}
		}
		for _, u := range sc.cfg.userManager.GetUsers() {
			if u.Enabled {
				if u.MaxConnections > 0 {
					totalCapacity += u.MaxConnections
				} else {
					totalCapacity += 2
				}
			}
		}
	}
	if totalCapacity == 0 {
		totalCapacity = 10
	}
	activeTotal := activeLive + activeMovie + activeSeries
	loadPct := float64(activeTotal) / float64(totalCapacity) * 100.0
	if loadPct > 100 {
		loadPct = 100
	}

	// Catalog health
	var totalCatalog, liveCatalog, movieCatalog, seriesCatalog int
	if sc.cfg != nil {
		sc.cfg.streamRoutingLock.RLock()
		for _, target := range sc.cfg.streamRoutingMap {
			totalCatalog++
			switch target.StreamType {
			case "movie":
				movieCatalog++
			case "series", "series_episode":
				seriesCatalog++
			default:
				liveCatalog++
			}
		}
		sc.cfg.streamRoutingLock.RUnlock()
	}

	sc.mu.RLock()
	// Filtered time-series
	seriesPoints := make([]ConnectionSample, 0)
	for _, s := range sc.samples {
		if s.Timestamp >= cutoff {
			seriesPoints = append(seriesPoints, s)
		}
	}
	if len(seriesPoints) == 0 {
		seriesPoints = append(seriesPoints, ConnectionSample{
			Timestamp: now.Unix(),
			Live:      activeLive,
			Movie:     activeMovie,
			Series:    activeSeries,
			Total:     activeTotal,
		})
	}

	// Provider health list + averages
	providers := make([]ProviderHealthStat, 0, len(sc.providerHealth))
	var sumLatency int64
	var sumUptime float64
	var onlineProviders int
	for _, ph := range sc.providerHealth {
		providers = append(providers, *ph)
		sumLatency += ph.LatencyMs
		sumUptime += ph.UptimePct
		if ph.Online {
			onlineProviders++
		}
	}
	sort.Slice(providers, func(i, j int) bool {
		if providers[i].IsPrimary != providers[j].IsPrimary {
			return providers[i].IsPrimary
		}
		return providers[i].Name < providers[j].Name
	})

	avgLatency := int64(0)
	avgUptime := 100.0
	if len(providers) > 0 {
		avgLatency = sumLatency / int64(len(providers))
		avgUptime = sumUptime / float64(len(providers))
	}

	// Top content
	topContent := make([]ContentWatchStat, 0, len(sc.contentStats))
	for _, cs := range sc.contentStats {
		topContent = append(topContent, *cs)
	}
	sort.Slice(topContent, func(i, j int) bool {
		if topContent[i].Sessions != topContent[j].Sessions {
			return topContent[i].Sessions > topContent[j].Sessions
		}
		return topContent[i].TotalSeconds > topContent[j].TotalSeconds
	})
	if len(topContent) > 15 {
		topContent = topContent[:15]
	}

	// User activity
	usersOut := make([]UserActivityStat, 0)
	if sc.cfg != nil && sc.cfg.userManager != nil {
		for _, u := range sc.cfg.userManager.GetUsers() {
			ua := UserActivityStat{
				Username:          u.Username,
				ActiveConnections: userActiveMap[u.Username],
				MaxConnections:    u.MaxConnections,
			}
			if existing, ok := sc.userActivity[u.Username]; ok {
				ua.RecentConnections = existing.RecentConnections
				ua.TotalDurationSec = existing.TotalDurationSec
				ua.AvgDurationSec = existing.AvgDurationSec
				ua.LastIP = existing.LastIP
				ua.LastDevice = existing.LastDevice
				ua.LastSeen = existing.LastSeen
			}
			if ua.MaxConnections > 0 && ua.ActiveConnections >= ua.MaxConnections {
				ua.LimitReached = true
			}
			usersOut = append(usersOut, ua)
		}
	}

	// Health logs
	logsOut := make([]HealthLogEntry, len(sc.healthLogs))
	copy(logsOut, sc.healthLogs)

	// Traffic breakdown
	traffic := map[string]int64{
		"live":   sc.trafficTotals["live"] + int64(activeLive*60),
		"movie":  sc.trafficTotals["movie"] + int64(activeMovie*60),
		"series": sc.trafficTotals["series"] + int64(activeSeries*60),
	}
	sc.mu.RUnlock()

	return map[string]interface{}{
		"range": rangeKey,
		"kpi": map[string]interface{}{
			"active_connections": activeTotal,
			"active_users":       activeUsers,
			"active_live":        activeLive,
			"active_movie":       activeMovie,
			"active_series":      activeSeries,
			"max_capacity":       totalCapacity,
			"load_pct":           loadPct,
			"uptime_pct":         avgUptime,
			"avg_latency_ms":     avgLatency,
			"online_providers":   onlineProviders,
			"total_providers":    len(providers),
			"catalog_total":      totalCatalog,
			"catalog_live":       liveCatalog,
			"catalog_movie":      movieCatalog,
			"catalog_series":     seriesCatalog,
			"proxy_uptime_sec":   int64(time.Since(sc.startedAt).Seconds()),
		},
		"activity_series": seriesPoints,
		"traffic":         traffic,
		"providers":       providers,
		"top_content":     topContent,
		"user_activity":   usersOut,
		"health_logs":     logsOut,
	}
}

// GetSystemHealth returns real-time server CPU/RAM/disk metrics.
func (sc *StatsCollector) GetSystemHealth() map[string]interface{} {
	var mem runtime.MemStats
	runtime.ReadMemStats(&mem)

	dataPath := "."
	if sc.cfg != nil && sc.cfg.dataDir != "" {
		dataPath = sc.cfg.dataDir
	}
	absPath, err := filepath.Abs(dataPath)
	if err != nil {
		absPath = dataPath
	}
	diskTotal, diskUsed, diskPct := getDiskUsage(absPath)

	return map[string]interface{}{
		"uptime_sec":       int64(time.Since(sc.startedAt).Seconds()),
		"go_version":       runtime.Version(),
		"os":               runtime.GOOS,
		"arch":             runtime.GOARCH,
		"num_cpu":          runtime.NumCPU(),
		"goroutines":       runtime.NumGoroutine(),
		"heap_alloc_mb":    float64(mem.Alloc) / (1024 * 1024),
		"heap_sys_mb":      float64(mem.Sys) / (1024 * 1024),
		"disk_total_gb":    float64(diskTotal) / (1024 * 1024 * 1024),
		"disk_used_gb":     float64(diskUsed) / (1024 * 1024 * 1024),
		"disk_used_pct":    diskPct,
		"data_dir":         absPath,
	}
}
