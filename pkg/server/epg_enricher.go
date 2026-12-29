package server

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"encoding/base64"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"io/ioutil"
	"log"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode"
)

var (
	epgDirectHeadClient = &http.Client{
		Timeout:   8 * time.Second,
		Transport: &http.Transport{Proxy: nil, TLSHandshakeTimeout: 5 * time.Second, MaxIdleConnsPerHost: 16},
	}
	epgProxyHeadClient = &http.Client{
		Timeout:   8 * time.Second,
		Transport: &http.Transport{Proxy: http.ProxyFromEnvironment, TLSHandshakeTimeout: 5 * time.Second, MaxIdleConnsPerHost: 16},
	}
	epgDirectFetchClient = &http.Client{
		Timeout: 5 * time.Minute,
		Transport: &http.Transport{
			Proxy:               nil,
			TLSHandshakeTimeout: 15 * time.Second,
			MaxIdleConnsPerHost: 16,
		},
	}
	epgProxyFetchClient = &http.Client{
		Timeout: 5 * time.Minute,
		Transport: &http.Transport{
			Proxy:               http.ProxyFromEnvironment,
			TLSHandshakeTimeout: 15 * time.Second,
			MaxIdleConnsPerHost: 16,
		},
	}
	epgNoiseTokens = map[string]bool{
		"FHD": true, "UHD": true, "4K": true, "8K": true, "2K": true, "HEVC": true, "H265": true, "H264": true,
		"X264": true, "X265": true, "AVC": true, "HDR": true, "HDR10": true, "HLG": true,
		"1080P": true, "720P": true, "60FPS": true, "50FPS": true, "30FPS": true, "25FPS": true,
		"RAW": true, "HD": true, "SD": true, "HQ": true, "LQ": true, "LOW": true,
		"BACKUP": true, "VIP": true, "MULTI": true, "SUB": true, "DUB": true, "FEED": true,
		"LOCAL": true, "EAST": true, "WEST": true, "EST": true, "OUEST": true, "PLUS": false,
		"CA": true, "QC": true, "FR": true, "US": true, "UK": true, "GB": true,
		"CAN": true, "USA": true, "QUE": true, "EN": true, "ENG": true, "FRE": true, "SPA": true, "ESP": true, "LAT": true,
		"CANAL": false,
	}
)

// EPGProgram represents a single scheduled TV show/movie.
type EPGProgram struct {
	Title       string    `json:"title"`
	Description string    `json:"description,omitempty"`
	Start       time.Time `json:"start"`
	End         time.Time `json:"end"`
	SourceName  string    `json:"source_name,omitempty"`
	SourceURL   string    `json:"source_url,omitempty"`
}

// EPGChannel holds channel details parsed from XMLTV.
type EPGChannel struct {
	ID           string   `json:"id"`
	DisplayNames []string `json:"display_names"`
	Icon         string   `json:"icon,omitempty"`
}

type EPGProgramBrief struct {
	Title string    `json:"title"`
	Start time.Time `json:"start"`
	End   time.Time `json:"end"`
}

type EPGChannelOption struct {
	EPGChannel
	SourceID   string            `json:"source_id"`
	SourceName string            `json:"source_name"`
	SourceURL  string            `json:"source_url"`
	Region     string            `json:"region"`
	Current    *EPGProgramBrief  `json:"current,omitempty"`
	Upcoming   []EPGProgramBrief `json:"upcoming,omitempty"`
}

// EPGSourceItem represents a configured external XMLTV EPG source.
type EPGSourceItem struct {
	ID              string    `json:"id"`
	Name            string    `json:"name"`
	URL             string    `json:"url"`
	Enabled         bool      `json:"enabled"`
	LastUpdated     time.Time `json:"last_updated,omitempty"`
	ChannelCount    int       `json:"channel_count"`
	ProgramCount    int       `json:"program_count"`
	LastError       string    `json:"last_error,omitempty"`
	WebLastModified string    `json:"web_last_modified,omitempty"`
	UsedChannels    int       `json:"used_channels"`
	RedundantWith   string    `json:"redundant_with,omitempty"`
	OverlapPct      int       `json:"overlap_pct,omitempty"`
}

// EPGSourceProgress tracks real-time download/parsing progress for an XMLTV source.
type EPGSourceProgress struct {
	Stage      string `json:"stage"` // "queued", "downloading", "parsing", "done", "skipped", "error"
	Skipped    bool   `json:"skipped,omitempty"`
	Channels   int    `json:"channels"`
	Programs   int    `json:"programs"`
	BytesRead  int64  `json:"bytes_read,omitempty"`
	TotalBytes int64  `json:"total_bytes,omitempty"`
}

type epgCacheMeta struct {
	ETag          string    `json:"etag,omitempty"`
	LastModified  string    `json:"last_modified,omitempty"`
	ContentLength int64     `json:"content_length,omitempty"`
	CheckedAt     time.Time `json:"checked_at,omitempty"`
}

// BuiltInEPGPresets provides 1-click popular community XMLTV sources.
var BuiltInEPGPresets = []EPGSourceItem{
	{
		ID:      "preset_ca_quebec",
		Name:    "🇨🇦 Canada & Québec (epgshare01)",
		URL:     "https://epgshare01.online/epgshare01/epg_ripper_CA2.xml.gz",
		Enabled: true,
	},
	{
		ID:      "preset_ca_backup",
		Name:    "🇨🇦 Canada Alternate (epg.lat)",
		URL:     "https://epg.lat/files/ca.xml.gz",
		Enabled: false,
	},
	{
		ID:      "preset_us",
		Name:    "🇺🇸 United States (epgshare01)",
		URL:     "https://epgshare01.online/epgshare01/epg_ripper_US2.xml.gz",
		Enabled: false,
	},
	{
		ID:      "preset_fr",
		Name:    "🇫🇷 France (epgshare01)",
		URL:     "https://epgshare01.online/epgshare01/epg_ripper_FR1.xml.gz",
		Enabled: false,
	},
	{
		ID:      "preset_uk",
		Name:    "🇬🇧 United Kingdom (epgshare01)",
		URL:     "https://epgshare01.online/epgshare01/epg_ripper_UK1.xml.gz",
		Enabled: false,
	},
	{
		ID:      "preset_de",
		Name:    "🇩🇪 Germany (epgshare01)",
		URL:     "https://epgshare01.online/epgshare01/epg_ripper_DE1.xml.gz",
		Enabled: false,
	},
	{
		ID:      "preset_es",
		Name:    "🇪🇸 Spain (epgshare01)",
		URL:     "https://epgshare01.online/epgshare01/epg_ripper_ES1.xml.gz",
		Enabled: false,
	},
	{
		ID:      "preset_nl",
		Name:    "🇳🇱 Netherlands (epgshare01)",
		URL:     "https://epgshare01.online/epgshare01/epg_ripper_NL1.xml.gz",
		Enabled: false,
	},
	{
		ID:      "preset_ch",
		Name:    "🇨🇭 Switzerland (epgshare01)",
		URL:     "https://epgshare01.online/epgshare01/epg_ripper_CH1.xml.gz",
		Enabled: false,
	},
	{
		ID:      "preset_pt",
		Name:    "🇵🇹 Portugal (epgshare01)",
		URL:     "https://epgshare01.online/epgshare01/epg_ripper_PT1.xml.gz",
		Enabled: false,
	},
	{
		ID:      "preset_ro",
		Name:    "🇷🇴 Romania (epgshare01)",
		URL:     "https://epgshare01.online/epgshare01/epg_ripper_RO1.xml.gz",
		Enabled: false,
	},
	{
		ID:      "preset_pl",
		Name:    "🇵🇱 Poland (epgshare01)",
		URL:     "https://epgshare01.online/epgshare01/epg_ripper_PL1.xml.gz",
		Enabled: false,
	},
	{
		ID:      "preset_be",
		Name:    "🇧🇪 Belgium (epgshare01)",
		URL:     "https://epgshare01.online/epgshare01/epg_ripper_BE1.xml.gz",
		Enabled: false,
	},
	{
		ID:      "preset_fi",
		Name:    "🇫🇮 Finland (epgshare01)",
		URL:     "https://epgshare01.online/epgshare01/epg_ripper_FI1.xml.gz",
		Enabled: false,
	},
	{
		ID:      "preset_no",
		Name:    "🇳🇴 Norway (epgshare01)",
		URL:     "https://epgshare01.online/epgshare01/epg_ripper_NO1.xml.gz",
		Enabled: false,
	},
	{
		ID:      "preset_tr",
		Name:    "🇹🇷 Turkey (epgshare01)",
		URL:     "https://epgshare01.online/epgshare01/epg_ripper_TR1.xml.gz",
		Enabled: false,
	},
}

// EPGEnricher downloads, parses, indexes, and merges external XMLTV EPG sources.
// It auto-matches provider channels to EPG IDs and injects complete schedule data into xmltv.php.
type EPGEnricher struct {
	mu                   sync.RWMutex
	filePath             string
	cacheDir             string
	mappingsPath         string
	mappingSourcesPath   string
	mappingUpdatedPath   string
	mappingOffsetsPath   string
	sources              []EPGSourceItem
	customMappings       map[string]string // streamID / channelName -> target epgChannelID
	customMappingSources map[string]string // streamID / channelName -> selected XMLTV source ID
	customMappingUpdated map[string]time.Time
	customOffsets        map[string]int // streamID / channelName -> time offset in minutes

	// Indexed EPG data
	channels         map[string]EPGChannel   // raw xmltv channelID -> EPGChannel
	channelIndex     map[string]string       // normalizedKey -> canonical channelID
	programsMap      map[string][]EPGProgram // canonical channelID -> sorted slice of EPGProgram
	categoryIndexes  map[string]map[string]string
	categoryPrograms map[string]map[string][]EPGProgram
	sourceChannels   map[string][]EPGChannel
	sourceIndexes    map[string]map[string]string
	sourcePrograms   map[string]map[string][]EPGProgram
	sourceProgress   map[string]EPGSourceProgress
	webLastModified  map[string]string
	webCheckAt       time.Time
	webCheckRunning  bool

	isRefreshing          bool
	programsPruned        bool
	searchWindowStart     time.Time
	searchWindowEnd       time.Time
	searchWindowBuiltAt   time.Time
	searchWindowPrograms  map[string]map[string][]EPGProgram
	previewWindowStart    time.Time
	previewWindowEnd      time.Time
	previewBuiltAt        time.Time
	previewPrograms       map[string]map[string][]EPGProgram
	previewWindowMu       sync.Mutex
	emptyMappedChecked    map[string]bool
	mappedLoadMu          sync.Mutex
	optionsCache          []EPGChannelOption
	optionsCacheAt        time.Time
	optionsCacheRefTime   time.Time
	activeTargetsProvider func() []StreamRoutingTarget
	isMusicInternetFn     func(channelName, epgID string) bool
	onUpdate              func()
}

func NewEPGEnricher(configPath, mappingsPath string) *EPGEnricher {
	e := &EPGEnricher{
		filePath:             configPath,
		cacheDir:             filepath.Join(filepath.Dir(configPath), "epg_cache"),
		mappingsPath:         mappingsPath,
		mappingSourcesPath:   filepath.Join(filepath.Dir(mappingsPath), "epg_mapping_sources.json"),
		mappingUpdatedPath:   filepath.Join(filepath.Dir(mappingsPath), "epg_mapping_updated.json"),
		mappingOffsetsPath:   filepath.Join(filepath.Dir(mappingsPath), "epg_offsets.json"),
		sources:              make([]EPGSourceItem, 0),
		customMappings:       make(map[string]string),
		customMappingSources: make(map[string]string),
		customMappingUpdated: make(map[string]time.Time),
		customOffsets:        make(map[string]int),
		channels:             make(map[string]EPGChannel),
		channelIndex:         make(map[string]string),
		programsMap:          make(map[string][]EPGProgram),
		categoryIndexes:      make(map[string]map[string]string),
		categoryPrograms:     make(map[string]map[string][]EPGProgram),
		sourceChannels:       make(map[string][]EPGChannel),
		sourceIndexes:        make(map[string]map[string]string),
		sourcePrograms:       make(map[string]map[string][]EPGProgram),
		sourceProgress:       make(map[string]EPGSourceProgress),
	}
	e.loadConfig()
	e.loadCustomMappings()
	e.loadCustomMappingSources()
	e.loadCustomMappingUpdated()
	e.loadCustomOffsets()

	// Initial background refresh on startup
	go func() {
		time.Sleep(3 * time.Second)
		e.RefreshAll(false)
	}()

	// Scheduled EPG refreshes are driven by the daily 03:00 maintenance window in server.go
	// so large XMLTV parses never cause CPU/GC spikes during prime-time viewing.
	return e
}

func (e *EPGEnricher) SetOnUpdate(fn func()) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.onUpdate = fn
}

func (e *EPGEnricher) SetActiveTargetsProvider(fn func() []StreamRoutingTarget) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.activeTargetsProvider = fn
}

const epgCacheTTL = 24 * time.Hour

func (e *EPGEnricher) runPeriodicRefresher() {
	ticker := time.NewTicker(epgCacheTTL)
	defer ticker.Stop()
	for range ticker.C {
		e.RefreshAll(false)
	}
}

func (e *EPGEnricher) loadConfig() {
	e.mu.Lock()
	defer e.mu.Unlock()

	data, err := ioutil.ReadFile(e.filePath)
	if err != nil {
		if os.IsNotExist(err) {
			e.sources = []EPGSourceItem{BuiltInEPGPresets[0]}
			e.saveConfigUnlocked()
		}
		return
	}

	var items []EPGSourceItem
	if err := json.Unmarshal(data, &items); err == nil && len(items) > 0 {
		e.sources = items
	} else {
		e.sources = []EPGSourceItem{BuiltInEPGPresets[0]}
		e.saveConfigUnlocked()
	}

	// Auto-migrate legacy/broken URLs from previous versions
	migrated := false
	for i := range e.sources {
		if strings.Contains(e.sources[i].URL, "epg_ripper_CA1.xml.gz") {
			e.sources[i].URL = "https://epgshare01.online/epgshare01/epg_ripper_CA2.xml.gz"
			e.sources[i].LastError = ""
			migrated = true
		}
		if strings.Contains(e.sources[i].URL, "epg_ripper_US1.xml.gz") {
			e.sources[i].URL = "https://epgshare01.online/epgshare01/epg_ripper_US2.xml.gz"
			e.sources[i].LastError = ""
			migrated = true
		}
	}
	if migrated {
		e.saveConfigUnlocked()
	}
}

func (e *EPGEnricher) saveConfigUnlocked() {
	if e.filePath == "" {
		return
	}
	_ = os.MkdirAll(filepath.Dir(e.filePath), 0755)
	data, err := json.MarshalIndent(e.sources, "", "  ")
	if err == nil {
		_ = ioutil.WriteFile(e.filePath, data, 0644)
	}
}

func (e *EPGEnricher) loadCustomMappings() {
	e.mu.Lock()
	defer e.mu.Unlock()

	if e.mappingsPath == "" {
		return
	}
	data, err := ioutil.ReadFile(e.mappingsPath)
	if err != nil {
		return
	}
	var m map[string]string
	if err := json.Unmarshal(data, &m); err == nil {
		e.customMappings = m
	}
}

func (e *EPGEnricher) saveCustomMappingsUnlocked() {
	if e.mappingsPath == "" {
		return
	}
	_ = os.MkdirAll(filepath.Dir(e.mappingsPath), 0755)
	data, err := json.MarshalIndent(e.customMappings, "", "  ")
	if err == nil {
		_ = ioutil.WriteFile(e.mappingsPath, data, 0644)
	}
}

func (e *EPGEnricher) GetCustomMappings() map[string]string {
	e.mu.RLock()
	defer e.mu.RUnlock()
	res := make(map[string]string, len(e.customMappings))
	for k, v := range e.customMappings {
		res[k] = v
	}
	return res
}

func (e *EPGEnricher) SaveCustomMappings(mappings map[string]string) {
	e.mu.Lock()
	if e.customMappingUpdated == nil {
		e.customMappingUpdated = make(map[string]time.Time)
	}
	now := time.Now().UTC()
	for key, value := range mappings {
		if old, ok := e.customMappings[key]; !ok || old != value {
			if value != "" {
				e.customMappingUpdated[key] = now
			} else {
				delete(e.customMappingUpdated, key)
			}
		}
	}
	for key := range e.customMappings {
		if _, ok := mappings[key]; !ok {
			delete(e.customMappingUpdated, key)
		}
	}
	e.customMappings = mappings
	e.saveCustomMappingsUnlocked()
	e.saveCustomMappingUpdatedUnlocked()
	updateFn := e.onUpdate
	e.mu.Unlock()

	if updateFn != nil {
		updateFn()
	}
}

func (e *EPGEnricher) loadCustomMappingUpdated() {
	data, err := ioutil.ReadFile(e.mappingUpdatedPath)
	if err == nil {
		_ = json.Unmarshal(data, &e.customMappingUpdated)
	}
}

func (e *EPGEnricher) saveCustomMappingUpdatedUnlocked() {
	_ = os.MkdirAll(filepath.Dir(e.mappingUpdatedPath), 0755)
	data, err := json.MarshalIndent(e.customMappingUpdated, "", "  ")
	if err == nil {
		_ = ioutil.WriteFile(e.mappingUpdatedPath, data, 0644)
	}
}

func (e *EPGEnricher) GetCustomMappingUpdated() map[string]time.Time {
	e.mu.RLock()
	defer e.mu.RUnlock()
	result := make(map[string]time.Time, len(e.customMappingUpdated))
	for key, value := range e.customMappingUpdated {
		result[key] = value
	}
	return result
}

func (e *EPGEnricher) loadCustomMappingSources() {
	if e.mappingSourcesPath == "" {
		return
	}
	data, err := ioutil.ReadFile(e.mappingSourcesPath)
	if err != nil {
		return
	}
	var sources map[string]string
	if json.Unmarshal(data, &sources) == nil {
		e.customMappingSources = sources
	}
}

func (e *EPGEnricher) GetCustomMappingSources() map[string]string {
	e.mu.RLock()
	defer e.mu.RUnlock()
	res := make(map[string]string, len(e.customMappingSources))
	for key, value := range e.customMappingSources {
		res[key] = value
	}
	return res
}

func (e *EPGEnricher) lookupCustomMappingLocked(streamID, virtualID, channelName string) (string, bool) {
	if e.customMappings == nil {
		return "", false
	}
	for _, key := range []string{virtualID, streamID, channelName, NormalizeEPGChannelKey(channelName)} {
		if key == "" {
			continue
		}
		if target, ok := e.customMappings[key]; ok {
			return target, true
		}
	}
	return "", false
}

func (e *EPGEnricher) lookupCustomSourceLocked(streamID, virtualID, channelName string) string {
	if e.customMappingSources == nil {
		return ""
	}
	for _, key := range []string{virtualID, streamID, channelName, NormalizeEPGChannelKey(channelName)} {
		if key == "" {
			continue
		}
		if sourceID := e.customMappingSources[key]; sourceID != "" {
			return sourceID
		}
	}
	return ""
}

func (e *EPGEnricher) GetCustomMappingSource(streamID, channelName string) string {
	return e.GetCustomMappingSourceForIDs(streamID, "", channelName)
}

func (e *EPGEnricher) GetCustomMappingSourceForIDs(streamID, virtualID, channelName string) string {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.lookupCustomSourceLocked(streamID, virtualID, channelName)
}

func (e *EPGEnricher) SaveCustomMappingSources(sources map[string]string) {
	e.mu.Lock()
	e.customMappingSources = sources
	if e.mappingSourcesPath != "" {
		_ = os.MkdirAll(filepath.Dir(e.mappingSourcesPath), 0755)
		if data, err := json.MarshalIndent(e.customMappingSources, "", "  "); err == nil {
			_ = ioutil.WriteFile(e.mappingSourcesPath, data, 0644)
		}
	}
	e.mu.Unlock()
}

func (e *EPGEnricher) loadCustomOffsets() {
	if e.mappingOffsetsPath == "" {
		return
	}
	data, err := ioutil.ReadFile(e.mappingOffsetsPath)
	if err != nil {
		return
	}
	var offsets map[string]int
	if json.Unmarshal(data, &offsets) == nil && offsets != nil {
		e.customOffsets = offsets
	}
}

func (e *EPGEnricher) saveCustomOffsetsUnlocked() {
	if e.mappingOffsetsPath == "" {
		return
	}
	_ = os.MkdirAll(filepath.Dir(e.mappingOffsetsPath), 0755)
	if data, err := json.MarshalIndent(e.customOffsets, "", "  "); err == nil {
		_ = ioutil.WriteFile(e.mappingOffsetsPath, data, 0644)
	}
}

// GetCustomOffsets returns a copy of all persisted per-channel EPG time offsets (in minutes).
func (e *EPGEnricher) GetCustomOffsets() map[string]int {
	e.mu.RLock()
	defer e.mu.RUnlock()
	res := make(map[string]int, len(e.customOffsets))
	for k, v := range e.customOffsets {
		if v != 0 {
			res[k] = v
		}
	}
	return res
}

func (e *EPGEnricher) lookupCustomOffsetLocked(streamID, virtualID, channelName string) int {
	if len(e.customOffsets) == 0 {
		return 0
	}
	for _, key := range []string{virtualID, streamID, channelName, NormalizeEPGChannelKey(channelName)} {
		if key == "" {
			continue
		}
		if offset, ok := e.customOffsets[key]; ok && offset != 0 {
			return offset
		}
	}
	return 0
}

// GetChannelOffsetForIDs returns the configured time offset in minutes for a channel.
func (e *EPGEnricher) GetChannelOffsetForIDs(streamID, virtualID, channelName string) int {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.lookupCustomOffsetLocked(streamID, virtualID, channelName)
}

// SetChannelOffset persists the time offset (in minutes) for a channel and notifies listeners.
func (e *EPGEnricher) SetChannelOffset(channelID string, offsetMinutes int) {
	channelID = strings.TrimSpace(channelID)
	if channelID == "" {
		return
	}
	e.mu.Lock()
	if e.customOffsets == nil {
		e.customOffsets = make(map[string]int)
	}
	if offsetMinutes == 0 {
		delete(e.customOffsets, channelID)
	} else {
		e.customOffsets[channelID] = offsetMinutes
	}
	e.saveCustomOffsetsUnlocked()
	updateFn := e.onUpdate
	e.mu.Unlock()

	if updateFn != nil {
		updateFn()
	}
}

// ApplyOffsetToPrograms returns a shifted copy of progs when offsetMinutes is non-zero.
func ApplyOffsetToPrograms(progs []EPGProgram, offsetMinutes int) []EPGProgram {
	if offsetMinutes == 0 || len(progs) == 0 {
		return progs
	}
	delta := time.Duration(offsetMinutes) * time.Minute
	shifted := make([]EPGProgram, len(progs))
	for i, p := range progs {
		p.Start = p.Start.Add(delta)
		p.End = p.End.Add(delta)
		shifted[i] = p
	}
	return shifted
}

func (e *EPGEnricher) GetSources() []EPGSourceItem {
	e.mu.RLock()
	defer e.mu.RUnlock()
	res := make([]EPGSourceItem, len(e.sources))
	copy(res, e.sources)
	return res
}

func parseHTTPLastModified(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	if t, err := http.ParseTime(raw); err == nil {
		return t.UTC().Format(time.RFC3339)
	}
	return raw
}

func fetchEPGWebLastModified(urlStr string) string {
	trimmed := strings.TrimSpace(urlStr)
	if trimmed == "" || !strings.Contains(trimmed, "://") || strings.HasPrefix(strings.ToLower(trimmed), "file://") {
		return ""
	}
	ua := "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/128.0.0.0 Safari/537.36"
	tryHead := func(client *http.Client) (string, bool) {
		req, err := http.NewRequest("HEAD", urlStr, nil)
		if err != nil {
			return "", false
		}
		req.Header.Set("User-Agent", ua)
		req.Header.Set("Accept", "*/*")
		resp, err := client.Do(req)
		if err != nil {
			return "", false
		}
		resp.Body.Close()
		if resp.StatusCode >= 200 && resp.StatusCode < 400 {
			return parseHTTPLastModified(resp.Header.Get("Last-Modified")), true
		}
		return "", false
	}
	if lm, ok := tryHead(epgDirectHeadClient); ok {
		return lm
	}
	if lm, ok := tryHead(epgProxyHeadClient); ok {
		return lm
	}
	return ""
}

// CheckWebUpdatesIfStale performs a lightweight background HEAD check (at most every 5 min)
// to populate online Last-Modified timestamps without downloading XMLTV payloads.
func (e *EPGEnricher) CheckWebUpdatesIfStale() {
	e.mu.Lock()
	if e.webCheckRunning || time.Since(e.webCheckAt) < 60*time.Minute {
		e.mu.Unlock()
		return
	}
	e.webCheckRunning = true
	sources := make([]EPGSourceItem, len(e.sources))
	copy(sources, e.sources)
	e.mu.Unlock()

	go func() {
		results := make(map[string]string, len(sources))
		var mu sync.Mutex
		var wg sync.WaitGroup
		sem := make(chan struct{}, 4)
		for _, s := range sources {
			if !s.Enabled || strings.TrimSpace(s.URL) == "" {
				continue
			}
			wg.Add(1)
			go func(src EPGSourceItem) {
				defer wg.Done()
				sem <- struct{}{}
				defer func() { <-sem }()
				if lm := fetchEPGWebLastModified(src.URL); lm != "" {
					mu.Lock()
					results[src.ID] = lm
					mu.Unlock()
				}
			}(s)
		}
		wg.Wait()

		e.mu.Lock()
		if e.webLastModified == nil {
			e.webLastModified = make(map[string]string)
		}
		for id, lm := range results {
			e.webLastModified[id] = lm
		}
		e.webCheckAt = time.Now()
		e.webCheckRunning = false
		e.mu.Unlock()
	}()
}

// GetSourcesWithStats returns configured EPG sources enriched with web update dates,
// actual used channel counts, and duplicate/overlap hints.
func (e *EPGEnricher) GetSourcesWithStats() []EPGSourceItem {
	e.mu.RLock()
	res := make([]EPGSourceItem, len(e.sources))
	copy(res, e.sources)
	globalIdx := e.channelIndex
	catIdx := e.categoryIndexes
	srcIdx := e.sourceIndexes
	srcChansCopy := make(map[string][]EPGChannel, len(e.sourceChannels))
	for k, v := range e.sourceChannels {
		srcChansCopy[k] = v
	}
	webLM := make(map[string]string, len(e.webLastModified))
	for k, v := range e.webLastModified {
		webLM[k] = v
	}
	e.mu.RUnlock()

	usedIDs, hasTargets := e.collectUsedEPGChannelIDs(globalIdx, catIdx, srcIdx)

	matchedSets := make([]map[string]bool, len(res))
	for i := range res {
		if lm := webLM[res[i].ID]; lm != "" {
			res[i].WebLastModified = lm
		} else if meta := loadEPGCacheMeta(e.cacheMetaPath(res[i].ID)); meta.LastModified != "" {
			res[i].WebLastModified = parseHTTPLastModified(meta.LastModified)
		}

		if !hasTargets {
			continue
		}
		chans := srcChansCopy[res[i].ID]
		if len(chans) == 0 {
			continue
		}
		m := make(map[string]bool)
		for _, ch := range chans {
			if usedIDs[ch.ID] {
				m[ch.ID] = true
			}
		}
		matchedSets[i] = m
		res[i].UsedChannels = len(m)
	}

	if hasTargets {
		for i := range res {
			if !res[i].Enabled || len(matchedSets[i]) == 0 {
				continue
			}
			for j := range res {
				if i == j || !res[j].Enabled || len(matchedSets[j]) == 0 {
					continue
				}
				// Only flag i as redundant against j if j covers at least as many matched channels (or ties with earlier priority).
				if len(matchedSets[j]) < len(matchedSets[i]) || (len(matchedSets[j]) == len(matchedSets[i]) && j > i) {
					continue
				}
				shared := 0
				for cid := range matchedSets[i] {
					if matchedSets[j][cid] {
						shared++
					}
				}
				pct := (shared * 100) / len(matchedSets[i])
				if pct >= 90 && pct > res[i].OverlapPct {
					res[i].OverlapPct = pct
					res[i].RedundantWith = res[j].Name
				}
			}
		}
	}

	return res
}

func (e *EPGEnricher) SaveSources(sources []EPGSourceItem) {
	e.mu.Lock()
	e.sources = sources
	e.saveConfigUnlocked()
	e.mu.Unlock()

	go e.RefreshAll(false)
}

func (e *EPGEnricher) AddSource(name, urlStr string) EPGSourceItem {
	e.mu.Lock()
	id := fmt.Sprintf("epg_%d", time.Now().UnixNano())
	item := EPGSourceItem{
		ID:      id,
		Name:    strings.TrimSpace(name),
		URL:     strings.TrimSpace(urlStr),
		Enabled: true,
	}
	e.sources = append(e.sources, item)
	e.saveConfigUnlocked()
	e.mu.Unlock()

	go e.RefreshAll(false)
	return item
}

func (e *EPGEnricher) DeleteSource(id string) bool {
	e.mu.Lock()
	found := false
	newSources := make([]EPGSourceItem, 0, len(e.sources))
	for _, s := range e.sources {
		if s.ID == id {
			found = true
			continue
		}
		newSources = append(newSources, s)
	}
	if found {
		e.sources = newSources
		e.saveConfigUnlocked()
	}
	e.mu.Unlock()

	if found {
		_ = os.Remove(e.cacheFilePath(id))
		_ = os.Remove(e.cacheMetaPath(id))
		go e.RefreshAll(false)
	}
	return found
}

func (e *EPGEnricher) ToggleSource(id string, enabled bool) bool {
	e.mu.Lock()
	found := false
	for i := range e.sources {
		if e.sources[i].ID == id {
			e.sources[i].Enabled = enabled
			found = true
			break
		}
	}
	if found {
		e.saveConfigUnlocked()
	}
	e.mu.Unlock()

	if found {
		go e.RefreshAll(false)
	}
	return found
}

func (e *EPGEnricher) IsRefreshing() bool {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.isRefreshing
}

func (e *EPGEnricher) setSourceProgress(id string, p EPGSourceProgress) {
	e.mu.Lock()
	if e.sourceProgress == nil {
		e.sourceProgress = make(map[string]EPGSourceProgress)
	}
	e.sourceProgress[id] = p
	e.mu.Unlock()
}

// GetSourceProgress returns a snapshot of live download/parse progress per source ID.
func (e *EPGEnricher) GetSourceProgress() map[string]EPGSourceProgress {
	e.mu.RLock()
	defer e.mu.RUnlock()
	out := make(map[string]EPGSourceProgress, len(e.sourceProgress))
	for k, v := range e.sourceProgress {
		out[k] = v
	}
	return out
}

// GetEPGChannels returns all currently indexed external EPG channels (for dropdown mapping UI).
func (e *EPGEnricher) GetEPGChannels() []EPGChannel {
	e.mu.RLock()
	defer e.mu.RUnlock()
	out := make([]EPGChannel, 0, len(e.channels))
	for _, ch := range e.channels {
		out = append(out, ch)
	}
	sort.Slice(out, func(i, j int) bool {
		nameI := out[i].ID
		if len(out[i].DisplayNames) > 0 {
			nameI = out[i].DisplayNames[0]
		}
		nameJ := out[j].ID
		if len(out[j].DisplayNames) > 0 {
			nameJ = out[j].DisplayNames[0]
		}
		return strings.ToLower(nameI) < strings.ToLower(nameJ)
	})
	return out
}

// GetChannelIcon returns the XMLTV channel icon URL for a given EPG channel ID, if available.
func (e *EPGEnricher) GetChannelIcon(epgID string) string {
	if e == nil || strings.TrimSpace(epgID) == "" {
		return ""
	}
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.getChannelIconLocked(epgID)
}

func (e *EPGEnricher) getChannelIconLocked(epgID string) string {
	if e == nil || strings.TrimSpace(epgID) == "" {
		return ""
	}
	if ch, ok := e.channels[epgID]; ok && ch.Icon != "" {
		return ch.Icon
	}
	if canonID, ok := e.channelIndex[NormalizeEPGChannelKey(epgID)]; ok {
		if ch, ok := e.channels[canonID]; ok && ch.Icon != "" {
			return ch.Icon
		}
	}
	return ""
}

func (e *EPGEnricher) GetEPGChannelOptions(now time.Time) []EPGChannelOption {
	e.ensurePreviewWindow(now, 2*time.Hour)

	e.mu.RLock()
	refDiff := now.Sub(e.optionsCacheRefTime)
	if refDiff < 0 {
		refDiff = -refDiff
	}
	if len(e.optionsCache) > 0 && time.Since(e.optionsCacheAt) < 30*time.Second && refDiff < time.Minute {
		cached := make([]EPGChannelOption, len(e.optionsCache))
		copy(cached, e.optionsCache)
		e.mu.RUnlock()
		return cached
	}

	type sortableOption struct {
		opt     EPGChannelOption
		sortKey string
	}
	items := make([]sortableOption, 0, len(e.channels))
	sourceByID := make(map[string]EPGSourceItem, len(e.sources))
	for _, item := range e.sources {
		sourceByID[item.ID] = item
	}
	for sourceID, channels := range e.sourceChannels {
		programMap := e.sourcePrograms[sourceID]
		previewMap := e.previewPrograms[sourceID]
		windowMap := e.searchWindowPrograms[sourceID]
		channelIndex := e.sourceIndexes[sourceID]
		source := sourceByID[sourceID]
		region := epgSourceRegion(source)
		for _, channel := range channels {
			canonicalID := ""
			if channelIndex != nil {
				canonicalID = channelIndex[strings.ToLower(channel.ID)]
			}
			ordered := lookupChannelProgramsInMaps(channel.ID, canonicalID, programMap, previewMap, windowMap)
			option := EPGChannelOption{
				EPGChannel: channel,
				SourceID:   sourceID,
				SourceName: source.Name,
				SourceURL:  source.URL,
				Region:     region,
			}
			for i := range ordered {
				program := ordered[i]
				if !program.End.After(now) {
					continue
				}
				brief := EPGProgramBrief{Title: program.Title, Start: program.Start, End: program.End}
				if !now.Before(program.Start) && now.Before(program.End) {
					if !isEmptyEPGTitle(program.Title) {
						option.Current = &brief
					}
					continue
				}
				if program.Start.After(now) {
					option.Upcoming = append(option.Upcoming, brief)
					if len(option.Upcoming) >= 2 {
						break
					}
				}
			}
			displayKey := channel.ID
			if len(channel.DisplayNames) > 0 && channel.DisplayNames[0] != "" {
				displayKey = channel.DisplayNames[0]
			}
			items = append(items, sortableOption{
				opt:     option,
				sortKey: strings.ToLower(displayKey),
			})
		}
	}
	e.mu.RUnlock()

	sort.Slice(items, func(i, j int) bool {
		if items[i].sortKey == items[j].sortKey {
			if items[i].opt.Region == items[j].opt.Region {
				return items[i].opt.SourceName < items[j].opt.SourceName
			}
			return items[i].opt.Region < items[j].opt.Region
		}
		return items[i].sortKey < items[j].sortKey
	})

	options := make([]EPGChannelOption, len(items))
	for i := range items {
		options[i] = items[i].opt
	}

	e.mu.Lock()
	e.optionsCache = options
	e.optionsCacheAt = time.Now()
	e.optionsCacheRefTime = now
	e.mu.Unlock()

	out := make([]EPGChannelOption, len(options))
	copy(out, options)
	return out
}

func lookupChannelProgramsInMaps(channelID, canonicalID string, maps ...map[string][]EPGProgram) []EPGProgram {
	for _, m := range maps {
		if len(m) == 0 {
			continue
		}
		if progs := m[channelID]; len(progs) > 0 {
			return progs
		}
		if canonicalID != "" {
			if progs := m[canonicalID]; len(progs) > 0 {
				return progs
			}
		}
	}
	return nil
}

// fetchEPGStream downloads an external EPG XMLTV file.
// It tries direct connection first (bypassing ALL_PROXY / VPN) to avoid Cloudflare 503 VPN blocks,
// and falls back to the configured proxy client if direct connection fails.
func fetchEPGStream(urlStr string) (io.ReadCloser, error) {
	body, _, _, err := fetchEPGStreamConditional(urlStr, epgCacheMeta{})
	return body, err
}

func fetchEPGStreamConditional(urlStr string, meta epgCacheMeta) (io.ReadCloser, epgCacheMeta, bool, error) {
	trimmed := strings.TrimSpace(urlStr)
	if strings.HasPrefix(strings.ToLower(trimmed), "file://") {
		parsed, err := url.Parse(trimmed)
		if err != nil {
			return nil, meta, false, err
		}
		localPath := parsed.Path
		if len(localPath) >= 3 && localPath[0] == '/' && localPath[2] == ':' {
			localPath = localPath[1:]
		}
		f, err := os.Open(filepath.FromSlash(localPath))
		return f, meta, false, err
	}
	if !strings.Contains(trimmed, "://") {
		f, err := os.Open(trimmed)
		return f, meta, false, err
	}

	ua := "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/128.0.0.0 Safari/537.36"
	applyConditionalHeaders := func(req *http.Request) {
		req.Header.Set("User-Agent", ua)
		req.Header.Set("Accept", "*/*")
		if meta.ETag != "" {
			req.Header.Set("If-None-Match", meta.ETag)
		}
		if meta.LastModified != "" {
			req.Header.Set("If-Modified-Since", meta.LastModified)
		}
	}
	handleResponse := func(resp *http.Response) (io.ReadCloser, epgCacheMeta, bool, bool, error) {
		if resp.StatusCode == http.StatusNotModified {
			resp.Body.Close()
			meta.CheckedAt = time.Now()
			return nil, meta, true, true, nil
		}
		if resp.StatusCode == http.StatusOK {
			lm := strings.TrimSpace(resp.Header.Get("Last-Modified"))
			etag := strings.TrimSpace(resp.Header.Get("ETag"))
			cl := resp.ContentLength
			if meta.LastModified != "" && lm != "" && lm == meta.LastModified && meta.ContentLength > 0 && cl == meta.ContentLength {
				resp.Body.Close()
				meta.CheckedAt = time.Now()
				return nil, meta, true, true, nil
			}
			newMeta := epgCacheMeta{
				ETag:          etag,
				LastModified:  lm,
				ContentLength: cl,
				CheckedAt:     time.Now(),
			}
			return resp.Body, newMeta, false, true, nil
		}
		resp.Body.Close()
		return nil, meta, false, false, fmt.Errorf("HTTP %s", resp.Status)
	}

	// 1. Try Direct connection first (bypassing ALL_PROXY / Gluetun to prevent Cloudflare 503 VPN blocks)
	if req1, err1 := http.NewRequest("GET", urlStr, nil); err1 == nil {
		applyConditionalHeaders(req1)
		if resp1, errResp1 := epgDirectFetchClient.Do(req1); errResp1 == nil {
			body, newMeta, notMod, ok, err := handleResponse(resp1)
			if ok {
				return body, newMeta, notMod, err
			}
		}
	}

	// 2. Fallback to default client (which routes through proxy if configured)
	req2, err2 := http.NewRequest("GET", urlStr, nil)
	if err2 != nil {
		return nil, meta, false, err2
	}
	applyConditionalHeaders(req2)
	resp2, errResp2 := epgProxyFetchClient.Do(req2)
	if errResp2 != nil {
		return nil, meta, false, errResp2
	}
	body, newMeta, notMod, _, err := handleResponse(resp2)
	return body, newMeta, notMod, err
}

func (e *EPGEnricher) cacheFilePath(sourceID string) string {
	key := base64.RawURLEncoding.EncodeToString([]byte(sourceID))
	return filepath.Join(e.cacheDir, key+".xmltv")
}

func (e *EPGEnricher) cacheMetaPath(sourceID string) string {
	key := base64.RawURLEncoding.EncodeToString([]byte(sourceID))
	return filepath.Join(e.cacheDir, key+".meta.json")
}

func loadEPGCacheMeta(path string) epgCacheMeta {
	raw, err := os.ReadFile(path)
	if err != nil {
		return epgCacheMeta{}
	}
	var m epgCacheMeta
	_ = json.Unmarshal(raw, &m)
	return m
}

func saveEPGCacheMeta(path string, meta epgCacheMeta) {
	if data, err := json.Marshal(meta); err == nil {
		_ = os.WriteFile(path, data, 0644)
	}
}

func (e *EPGEnricher) cachedEPGStream(source EPGSourceItem, force bool) (io.ReadCloser, bool, error) {
	rc, downloaded, _, err := e.cachedEPGStreamWithStatus(source, force)
	return rc, downloaded, err
}

func (e *EPGEnricher) cachedEPGStreamWithStatus(source EPGSourceItem, force bool) (io.ReadCloser, bool, bool, error) {
	if err := os.MkdirAll(e.cacheDir, 0755); err != nil {
		return nil, false, false, err
	}
	path := e.cacheFilePath(source.ID)
	metaPath := e.cacheMetaPath(source.ID)
	_, cacheExists := os.Stat(path)

	if !force {
		if info, err := os.Stat(path); err == nil && time.Since(info.ModTime()) < epgCacheTTL {
			f, openErr := os.Open(path)
			return f, false, true, openErr
		}
	}

	var condMeta epgCacheMeta
	if cacheExists == nil {
		condMeta = loadEPGCacheMeta(metaPath)
	}
	body, newMeta, notModified, err := fetchEPGStreamConditional(source.URL, condMeta)
	if err != nil {
		if cacheExists == nil {
			f, openErr := os.Open(path)
			return f, false, true, openErr
		}
		return nil, false, false, err
	}
	if notModified && cacheExists == nil {
		saveEPGCacheMeta(metaPath, newMeta)
		f, openErr := os.Open(path)
		return f, false, true, openErr
	}

	tmp := path + ".tmp"
	out, err := os.Create(tmp)
	if err != nil {
		body.Close()
		return nil, false, false, err
	}
	_, copyErr := io.Copy(out, body)
	body.Close()
	closeErr := out.Close()
	if copyErr != nil {
		os.Remove(tmp)
		return nil, false, false, copyErr
	}
	if closeErr != nil {
		os.Remove(tmp)
		return nil, false, false, closeErr
	}
	if err := os.Rename(tmp, path); err != nil {
		os.Remove(tmp)
		return nil, false, false, err
	}
	saveEPGCacheMeta(metaPath, newMeta)
	f, openErr := os.Open(path)
	return f, openErr == nil, false, openErr
}

func isCatchAllEPGSource(source EPGSourceItem) bool {
	lowURL := strings.ToLower(source.URL)
	lowName := strings.ToLower(source.Name)
	return strings.Contains(lowURL, "all_sources") || strings.Contains(lowName, "all channel") || strings.Contains(lowName, "all sources")
}

// RefreshAll downloads and parses all enabled external XMLTV sources.
func (e *EPGEnricher) RefreshAll(force bool) { e.refreshSources(force, "") }

func (e *EPGEnricher) RefreshSource(id string) { e.refreshSources(true, id) }

func (e *EPGEnricher) refreshSources(force bool, onlyID string) {
	e.mu.Lock()
	if e.isRefreshing {
		e.mu.Unlock()
		return
	}
	e.isRefreshing = true
	sourcesCopy := make([]EPGSourceItem, len(e.sources))
	copy(sourcesCopy, e.sources)
	e.mu.Unlock()

	refreshStart := time.Now()
	defer func() {
		e.mu.Lock()
		e.isRefreshing = false
		e.searchWindowPrograms = nil
		e.optionsCache = nil
		updateFn := e.onUpdate
		e.mu.Unlock()

		if updateFn != nil {
			updateFn()
		}
	}()

	// Order sources so specific/regional sources are indexed before catch-all bundles (e.g. ALL_SOURCES)
	// enabling cross-source channel deduplication to keep the most specific source first.
	activeSources := make([]EPGSourceItem, 0, len(sourcesCopy))
	for _, s := range sourcesCopy {
		if (!s.Enabled && onlyID == "") || strings.TrimSpace(s.URL) == "" {
			continue
		}
		activeSources = append(activeSources, s)
	}
	sort.SliceStable(activeSources, func(i, j int) bool {
		ci, cj := isCatchAllEPGSource(activeSources[i]), isCatchAllEPGSource(activeSources[j])
		if ci != cj {
			return !ci
		}
		gi, gj := epgSourceCategoryGroup(activeSources[i]) != "", epgSourceCategoryGroup(activeSources[j]) != ""
		if gi != gj {
			return gi
		}
		return false
	})

	// Single-source refresh: only download and parse that one source without touching any other list.
	if onlyID != "" {
		var targetSrc *EPGSourceItem
		for i := range sourcesCopy {
			if sourcesCopy[i].ID == onlyID {
				targetSrc = &sourcesCopy[i]
				break
			}
		}
		if targetSrc == nil {
			return
		}
		e.mu.Lock()
		e.sourceProgress = map[string]EPGSourceProgress{
			targetSrc.ID: {Stage: "downloading"},
		}
		e.mu.Unlock()

		rc, wasDownloaded, wasSkipped, err := e.cachedEPGStreamWithStatus(*targetSrc, force)
		if err != nil {
			e.updateSourceStatus(targetSrc.ID, 0, 0, err.Error(), false)
			e.setSourceProgress(targetSrc.ID, EPGSourceProgress{Stage: "error"})
			return
		}
		rc.Close()

		e.mu.RLock()
		alreadyIndexed := len(e.sourceChannels[targetSrc.ID]) > 0
		e.mu.RUnlock()
		if wasSkipped && alreadyIndexed {
			e.setSourceProgress(targetSrc.ID, EPGSourceProgress{
				Stage:    "skipped",
				Skipped:  true,
				Channels: targetSrc.ChannelCount,
				Programs: targetSrc.ProgramCount,
			})
			return
		}

		body, _, errOpen := e.cachedEPGStream(*targetSrc, false)
		if errOpen != nil {
			e.updateSourceStatus(targetSrc.ID, 0, 0, errOpen.Error(), false)
			e.setSourceProgress(targetSrc.ID, EPGSourceProgress{Stage: "error"})
			return
		}
		var totalBytes int64
		if info, statErr := os.Stat(e.cacheFilePath(targetSrc.ID)); statErr == nil {
			totalBytes = info.Size()
		}
		var bytesRead int64
		countedBody := &countingReader{r: body, read: &bytesRead}
		e.setSourceProgress(targetSrc.ID, EPGSourceProgress{
			Stage:      "parsing",
			TotalBytes: totalBytes,
		})

		var reader io.Reader = countedBody
		var gzReader *gzip.Reader
		bufHeader := make([]byte, 2)
		nRead, _ := io.ReadFull(countedBody, bufHeader)
		if nRead == 2 && bufHeader[0] == 0x1f && bufHeader[1] == 0x8b {
			combined := io.MultiReader(bytes.NewReader(bufHeader), countedBody)
			if gz, gzErr := gzip.NewReader(combined); gzErr == nil {
				gzReader = gz
				reader = gz
			} else {
				reader = combined
			}
		} else if nRead > 0 {
			reader = io.MultiReader(bytes.NewReader(bufHeader[:nRead]), countedBody)
		}

		now := time.Now()
		windowStart := now.Add(-6 * time.Hour)
		windowEnd := now.Add(36 * time.Hour)
		sourcePrograms := make(map[string][]EPGProgram)
		sourceChannels := make(map[string]EPGChannel)
		sourceIndex := make(map[string]string)
		lastProgressAt := time.Now()
		cCount, pCount, _, errParse := parseXMLTVStreamWithProgress(
			reader, windowStart, windowEnd,
			targetSrc.Name, targetSrc.URL, nil,
			sourcePrograms, sourceChannels, sourceIndex,
			func(chCount, prCount int) {
				if time.Since(lastProgressAt) >= 750*time.Millisecond {
					lastProgressAt = time.Now()
					e.setSourceProgress(targetSrc.ID, EPGSourceProgress{
						Stage:      "parsing",
						Channels:   chCount,
						Programs:   prCount,
						BytesRead:  atomic.LoadInt64(&bytesRead),
						TotalBytes: totalBytes,
					})
				}
			},
		)
		if gzReader != nil {
			gzReader.Close()
		}
		body.Close()

		chSlice := make([]EPGChannel, 0, len(sourceChannels))
		for _, ch := range sourceChannels {
			chSlice = append(chSlice, ch)
		}

		e.mu.Lock()
		if e.sourceChannels == nil {
			e.sourceChannels = make(map[string][]EPGChannel)
		}
		if e.sourceIndexes == nil {
			e.sourceIndexes = make(map[string]map[string]string)
		}
		if e.sourcePrograms == nil {
			e.sourcePrograms = make(map[string]map[string][]EPGProgram)
		}
		if e.channels == nil {
			e.channels = make(map[string]EPGChannel)
		}
		if e.channelIndex == nil {
			e.channelIndex = make(map[string]string)
		}
		if e.programsMap == nil {
			e.programsMap = make(map[string][]EPGProgram)
		}
		e.sourceChannels[targetSrc.ID] = chSlice
		e.sourceIndexes[targetSrc.ID] = sourceIndex
		e.sourcePrograms[targetSrc.ID] = sourcePrograms
		for id, ch := range sourceChannels {
			e.channels[id] = ch
		}
		for id, progs := range sourcePrograms {
			e.programsMap[id] = progs
		}
		for k, id := range sourceIndex {
			e.channelIndex[k] = id
		}
		if catGrp := epgSourceCategoryGroup(*targetSrc); catGrp != "" {
			if e.categoryPrograms == nil {
				e.categoryPrograms = make(map[string]map[string][]EPGProgram)
			}
			if e.categoryIndexes == nil {
				e.categoryIndexes = make(map[string]map[string]string)
			}
			if e.categoryPrograms[catGrp] == nil {
				e.categoryPrograms[catGrp] = make(map[string][]EPGProgram)
			}
			if e.categoryIndexes[catGrp] == nil {
				e.categoryIndexes[catGrp] = make(map[string]string)
			}
			for id, progs := range sourcePrograms {
				e.categoryPrograms[catGrp][id] = progs
			}
			for k, id := range sourceIndex {
				e.categoryIndexes[catGrp][k] = id
			}
		}
		e.previewPrograms = nil
		e.mu.Unlock()

		errMsg := ""
		if errParse != nil {
			errMsg = errParse.Error()
		}
		e.updateSourceStatus(targetSrc.ID, cCount, pCount, errMsg, wasDownloaded)
		finalStage := "done"
		if errParse != nil && cCount == 0 && pCount == 0 {
			finalStage = "error"
		}
		e.setSourceProgress(targetSrc.ID, EPGSourceProgress{
			Stage:      finalStage,
			Channels:   cCount,
			Programs:   pCount,
			BytesRead:  totalBytes,
			TotalBytes: totalBytes,
		})
		return
	}

	if !force && onlyID == "" && len(activeSources) > 0 {
		allFresh := true
		e.mu.RLock()
		hasInMemoryIndex := len(e.sourceChannels) > 0
		for _, s := range activeSources {
			if !hasInMemoryIndex || (len(e.sourceChannels[s.ID]) == 0 && s.LastUpdated.IsZero()) {
				allFresh = false
				break
			}
			info, err := os.Stat(e.cacheFilePath(s.ID))
			if err != nil || time.Since(info.ModTime()) >= epgCacheTTL {
				allFresh = false
				break
			}
		}
		e.mu.RUnlock()
		if allFresh {
			log.Printf("[iptv-proxy] EPG sources are all up-to-date (< 24h), skipping refresh")
			return
		}
	}

	for _, s := range activeSources {
		e.setSourceProgress(s.ID, EPGSourceProgress{Stage: "queued"})
	}

	// Step 1: Download / ensure disk cache in parallel (up to 4 concurrent downloads)
	fetchErrors := make([]error, len(activeSources))
	downloaded := make([]bool, len(activeSources))
	skippedCache := make([]bool, len(activeSources))
	var fetchWG sync.WaitGroup
	sem := make(chan struct{}, 4)
	for i, s := range activeSources {
		fetchWG.Add(1)
		go func(idx int, src EPGSourceItem) {
			defer fetchWG.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			forceFetch := force && (onlyID == "" || onlyID == src.ID)
			if forceFetch {
				e.setSourceProgress(src.ID, EPGSourceProgress{Stage: "downloading"})
			} else if info, statErr := os.Stat(e.cacheFilePath(src.ID)); statErr != nil || time.Since(info.ModTime()) >= epgCacheTTL {
				e.setSourceProgress(src.ID, EPGSourceProgress{Stage: "downloading"})
			}
			rc, wasDownloaded, wasSkipped, err := e.cachedEPGStreamWithStatus(src, forceFetch)
			if err != nil {
				fetchErrors[idx] = err
				e.setSourceProgress(src.ID, EPGSourceProgress{Stage: "error"})
				return
			}
			downloaded[idx] = wasDownloaded
			skippedCache[idx] = wasSkipped
			rc.Close()
			if wasSkipped {
				e.setSourceProgress(src.ID, EPGSourceProgress{
					Stage:    "skipped",
					Skipped:  true,
					Channels: src.ChannelCount,
					Programs: src.ProgramCount,
				})
			} else {
				e.setSourceProgress(src.ID, EPGSourceProgress{Stage: "queued"})
			}
		}(i, s)
	}
	fetchWG.Wait()

	// Fast path: if every source is unchanged in cache AND already indexed in memory, skip re-parsing XML completely.
	if len(activeSources) > 0 {
		allUnchangedAndIndexed := true
		e.mu.RLock()
		for i, s := range activeSources {
			if fetchErrors[i] != nil || !skippedCache[i] || (onlyID != "" && s.ID != onlyID) {
				if onlyID != "" && s.ID != onlyID {
					continue
				}
				allUnchangedAndIndexed = false
				break
			}
			if len(e.sourceChannels[s.ID]) == 0 {
				allUnchangedAndIndexed = false
				break
			}
		}
		e.mu.RUnlock()
		if allUnchangedAndIndexed {
			log.Printf("[iptv-proxy] EPG sources unchanged compared to online version, skipped re-parsing")
			return
		}
	}

	newProgMap := make(map[string][]EPGProgram)
	newChannels := make(map[string]EPGChannel)
	newIndex := make(map[string]string)
	categoryPrograms := make(map[string]map[string][]EPGProgram)
	categoryIndexes := make(map[string]map[string]string)
	newSourceChannels := make(map[string][]EPGChannel)
	newSourceIndexes := make(map[string]map[string]string)
	newSourcePrograms := make(map[string]map[string][]EPGProgram)
	seenChannels := make(map[string]bool)

	now := time.Now()
	// Retention window: now - 6 hours to now + 36 hours keeps memory footprint minimal
	windowStart := now.Add(-6 * time.Hour)
	windowEnd := now.Add(36 * time.Hour)

	// Step 2: Stream-parse cached files sequentially with cross-source deduplication & early Skip()
	for idx, s := range activeSources {
		if errFetch := fetchErrors[idx]; errFetch != nil {
			log.Printf("[iptv-proxy] Failed to download EPG %s: %v", s.URL, errFetch)
			e.updateSourceStatus(s.ID, 0, 0, errFetch.Error(), false)
			continue
		}

		body, _, errOpen := e.cachedEPGStream(s, false)
		if errOpen != nil {
			log.Printf("[iptv-proxy] Failed to open cached EPG %s: %v", s.URL, errOpen)
			e.updateSourceStatus(s.ID, 0, 0, errOpen.Error(), false)
			e.setSourceProgress(s.ID, EPGSourceProgress{Stage: "error"})
			continue
		}

		var totalBytes int64
		if info, statErr := os.Stat(e.cacheFilePath(s.ID)); statErr == nil {
			totalBytes = info.Size()
		}
		var bytesRead int64
		countedBody := &countingReader{r: body, read: &bytesRead}
		e.setSourceProgress(s.ID, EPGSourceProgress{
			Stage:      "parsing",
			TotalBytes: totalBytes,
		})

		var reader io.Reader = countedBody
		var gzReader *gzip.Reader
		bufHeader := make([]byte, 2)
		nRead, _ := io.ReadFull(countedBody, bufHeader)
		if nRead == 2 && bufHeader[0] == 0x1f && bufHeader[1] == 0x8b {
			combined := io.MultiReader(bytes.NewReader(bufHeader), countedBody)
			if gz, gzErr := gzip.NewReader(combined); gzErr == nil {
				gzReader = gz
				reader = gz
			} else {
				reader = combined
			}
		} else if nRead > 0 {
			reader = io.MultiReader(bytes.NewReader(bufHeader[:nRead]), countedBody)
		}

		sourcePrograms := make(map[string][]EPGProgram)
		sourceChannels := make(map[string]EPGChannel)
		sourceIndex := make(map[string]string)
		lastProgressAt := time.Now()
		cCount, pCount, skippedCh, errParse := parseXMLTVStreamWithProgress(
			reader, windowStart, windowEnd,
			s.Name, s.URL, seenChannels,
			sourcePrograms, sourceChannels, sourceIndex,
			func(chCount, prCount int) {
				if time.Since(lastProgressAt) >= 750*time.Millisecond {
					lastProgressAt = time.Now()
					e.setSourceProgress(s.ID, EPGSourceProgress{
						Stage:      "parsing",
						Channels:   chCount,
						Programs:   prCount,
						BytesRead:  atomic.LoadInt64(&bytesRead),
						TotalBytes: totalBytes,
					})
				}
			},
		)
		if gzReader != nil {
			gzReader.Close()
		}
		body.Close()

		// Sort programmes chronologically once per channel (shared read-only across all maps)
		for id, programs := range sourcePrograms {
			if len(programs) > 1 {
				sort.Slice(programs, func(i, j int) bool {
					return programs[i].Start.Before(programs[j].Start)
				})
				sourcePrograms[id] = programs
			}
			seenChannels[id] = true
		}

		categoryGroup := epgSourceCategoryGroup(s)
		srcChList := make([]EPGChannel, 0, len(sourceChannels))
		for id, channel := range sourceChannels {
			if _, exists := newChannels[id]; !exists || len(sourcePrograms[id]) > 0 {
				newChannels[id] = channel
			}
			srcChList = append(srcChList, channel)
		}
		newSourceChannels[s.ID] = srcChList
		newSourcePrograms[s.ID] = sourcePrograms
		newSourceIndexes[s.ID] = sourceIndex

		if categoryGroup == "" {
			for id, programs := range sourcePrograms {
				if existing := newProgMap[id]; len(existing) == 0 {
					newProgMap[id] = programs
				}
			}
			for key, id := range sourceIndex {
				if len(sourcePrograms[id]) == 0 {
					continue
				}
				if _, exists := newIndex[key]; !exists {
					newIndex[key] = id
				}
			}
		} else {
			if categoryPrograms[categoryGroup] == nil {
				categoryPrograms[categoryGroup] = make(map[string][]EPGProgram)
				categoryIndexes[categoryGroup] = make(map[string]string)
			}
			for id, programs := range sourcePrograms {
				if existing := categoryPrograms[categoryGroup][id]; len(existing) == 0 {
					categoryPrograms[categoryGroup][id] = programs
				}
			}
			for key, id := range sourceIndex {
				if len(sourcePrograms[id]) == 0 {
					continue
				}
				if _, exists := categoryIndexes[categoryGroup][key]; !exists {
					categoryIndexes[categoryGroup][key] = id
				}
			}
		}

		if errParse != nil {
			log.Printf("[iptv-proxy] Warning parsing XMLTV %s: %v (indexed %d channels, %d programs, skipped %d duplicates)", s.URL, errParse, cCount, pCount, skippedCh)
		} else {
			log.Printf("[iptv-proxy] Indexed external EPG %q: %d channels, %d programs (skipped %d duplicate channels)", s.Name, cCount, pCount, skippedCh)
		}

		errMsg := ""
		if errParse != nil {
			errMsg = errParse.Error()
		}
		e.updateSourceStatus(s.ID, cCount, pCount, errMsg, downloaded[idx])
		finalStage := "done"
		if skippedCache[idx] {
			finalStage = "skipped"
		}
		if errParse != nil && cCount == 0 && pCount == 0 {
			finalStage = "error"
		}
		e.setSourceProgress(s.ID, EPGSourceProgress{
			Stage:      finalStage,
			Skipped:    skippedCache[idx],
			Channels:   cCount,
			Programs:   pCount,
			BytesRead:  totalBytes,
			TotalBytes: totalBytes,
		})
	}

	if usedIDs, ok := e.collectUsedEPGChannelIDs(newIndex, categoryIndexes, newSourceIndexes); ok {
		prevStart, prevEnd := now.Add(-2*time.Hour), now.Add(12*time.Hour)
		preview := extractPreviewWindowPrograms(newSourcePrograms, prevStart, prevEnd)
		kept, dropped := pruneProgramMaps(usedIDs, newProgMap, categoryPrograms, newSourcePrograms)
		log.Printf("[iptv-proxy] Pruned unused EPG schedules: kept %d active channel schedules, dropped %d unused", kept, dropped)
		e.mu.Lock()
		e.programsPruned = true
		e.previewPrograms = preview
		e.previewWindowStart = prevStart
		e.previewWindowEnd = prevEnd
		e.previewBuiltAt = now
	} else {
		e.mu.Lock()
		e.programsPruned = false
		e.previewPrograms = nil
	}
	e.optionsCache = nil
	e.emptyMappedChecked = nil
	e.programsMap = newProgMap
	e.channels = newChannels
	e.channelIndex = newIndex
	e.categoryPrograms = categoryPrograms
	e.categoryIndexes = categoryIndexes
	e.sourceChannels = newSourceChannels
	e.sourcePrograms = newSourcePrograms
	e.sourceIndexes = newSourceIndexes
	e.mu.Unlock()

	readyEntries := 0
	for _, srcMap := range newSourcePrograms {
		for _, programmes := range srcMap {
			readyEntries += len(programmes)
		}
	}
	log.Printf("[iptv-proxy] External EPG index updated in %s: total %d unique channels, %d schedule entries ready.", time.Since(refreshStart).Truncate(time.Millisecond), len(newChannels), readyEntries)
}

func (e *EPGEnricher) updateSourceStatus(id string, cCount, pCount int, lastErr string, downloaded bool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	for i := range e.sources {
		if e.sources[i].ID == id {
			if cCount > 0 || pCount > 0 {
				e.sources[i].ChannelCount = cCount
				e.sources[i].ProgramCount = pCount
				if downloaded || e.sources[i].LastUpdated.IsZero() {
					e.sources[i].LastUpdated = time.Now()
				}
			}
			e.sources[i].LastError = lastErr
			break
		}
	}
	e.saveConfigUnlocked()
}

var (
	xmltvCountrySuffixRe   = regexp.MustCompile(`\.([A-Z]{2})[0-9]?$`)
	bracketedTagRe         = regexp.MustCompile(`[\[\(][^\]\)]*[\]\)]`)
	xmltvCallsignSuffixRe  = regexp.MustCompile(`^([KW][A-Z]{2,3}|C[A-Z]{3})-(DT|CD|LD|LP|TV)[0-9]?$`)
	channelCallsignParenRe = regexp.MustCompile(`(?i)[\(\[]\s*([KW][A-Z]{2,3}(?:[-\s]?(?:DT|CD|LD|LP|TV)[0-9]?)?)(?:\s*/\s*[KW][A-Z]{2,3}(?:[-\s]?(?:DT|CD|LD|LP|TV)[0-9]?)?)*\s*[\)\]]`)
	epgIDCallsignSuffixRe  = regexp.MustCompile(`(?:^|[^A-Z]|ABC|CBS|NBC|FOX|CW|PBS|ION|UNIVISION[0-9]*|TELEMUNDO[0-9]*)([KW][A-Z]{3})(?:TV|DT[0-9]?|CD|LD|LP)?$`)
	bareCallsignRe         = regexp.MustCompile(`\b([KW][A-Z]{3})\b`)
	bareCallsignStopwords  = map[string]bool{
		"KIDS": true, "KING": true, "KISS": true, "KEEP": true, "KEEN": true, "KEYS": true,
		"KICK": true, "KILL": true, "KIND": true, "KITE": true, "KNEE": true, "KNEW": true,
		"KNIT": true, "KNOW": true, "WEST": true, "WILD": true, "WORK": true, "WARM": true,
		"WAVE": true, "WISE": true, "WOOD": true, "WINE": true, "WALL": true, "WEEK": true,
		"WIDE": true, "WIND": true, "WIRE": true, "WORD": true, "WISH": true, "WOLF": true,
		"WIFE": true, "WASH": true, "WAIT": true, "WALK": true, "WANT": true, "WARD": true,
		"WARP": true, "WAYS": true, "WEAR": true, "WEED": true, "WELL": true, "WERE": true,
		"WHAT": true, "WHEN": true, "WHOM": true, "WILL": true, "WINS": true, "WITH": true,
		"WONT": true, "WOOL": true, "WORN": true, "WRAP": true, "WRIT": true,
	}
)

func normalizeMatchedCallsign(cs string) string {
	cs = strings.ToUpper(strings.TrimSpace(cs))
	cs = strings.ReplaceAll(cs, " ", "-")
	if base := xmltvCallsignSuffixRe.FindStringSubmatch(cs); base != nil {
		return strings.ToLower(base[1])
	}
	return NormalizeEPGChannelKey(cs)
}

func extractBroadcastCallsignKey(channelName, origEPGID string) string {
	if m := channelCallsignParenRe.FindStringSubmatch(channelName); m != nil {
		return normalizeMatchedCallsign(m[1])
	}
	if origEPGID != "" {
		cleaned := stripXMLTVCountrySuffix(strings.ToUpper(strings.TrimSpace(origEPGID)))
		if m := epgIDCallsignSuffixRe.FindStringSubmatch(cleaned); m != nil {
			return strings.ToLower(m[1])
		}
	}
	if matches := bareCallsignRe.FindAllStringSubmatch(strings.ToUpper(channelName), -1); len(matches) > 0 {
		for _, m := range matches {
			if !bareCallsignStopwords[m[1]] {
				return strings.ToLower(m[1])
			}
		}
	}
	return ""
}

func stripXMLTVCountrySuffix(s string) string {
	if strings.ContainsRune(s, ' ') {
		return s
	}
	m := xmltvCountrySuffixRe.FindStringSubmatchIndex(s)
	if m == nil {
		return s
	}
	code := s[m[2]:m[3]]
	switch code {
	case "TV", "FM", "AM", "HD", "SD", "ID":
		return s
	}
	return s[:m[0]]
}

func stripLeadingChannelPrefix(norm string) string {
	for pass := 0; pass < 2; pass++ {
		stripped := false
		for _, sep := range []string{"|", ":", " - "} {
			maxPrefixLen := 6
			if sep == " - " {
				maxPrefixLen = 8
			}
			if idx := strings.Index(norm, sep); idx >= 0 && idx < 20 {
				prefix := strings.TrimSpace(norm[:idx])
				if len(prefix) > 0 && len(prefix) <= maxPrefixLen {
					norm = strings.TrimSpace(norm[idx+len(sep):])
					stripped = true
					break
				}
			}
		}
		if !stripped {
			break
		}
	}
	return norm
}

func fallbackNormChannelName(channelName, primaryNorm string) string {
	stripped := strings.TrimSpace(bracketedTagRe.ReplaceAllString(channelName, " "))
	if stripped == "" || stripped == channelName {
		return ""
	}
	alt := NormalizeEPGChannelKey(stripped)
	if alt == "" || alt == primaryNorm {
		return ""
	}
	return alt
}

// NormalizeEPGChannelKey cleans channel names with word/token awareness so French & Quebec stations
// like Radio-Canada, Télé-Québec, Casa, Canal+, and RDS are never corrupted.
func NormalizeEPGChannelKey(s string) string {
	s = strings.ToUpper(strings.TrimSpace(s))
	if s == "" {
		return ""
	}

	// 1. Remove accents (Latin/French)
	var sb strings.Builder
	for _, r := range s {
		switch r {
		case 'À', 'Á', 'Â', 'Ã', 'Ä', 'Å':
			sb.WriteRune('A')
		case 'È', 'É', 'Ê', 'Ë':
			sb.WriteRune('E')
		case 'Ì', 'Í', 'Î', 'Ï':
			sb.WriteRune('I')
		case 'Ò', 'Ó', 'Ô', 'Õ', 'Ö', 'Ø':
			sb.WriteRune('O')
		case 'Ù', 'Ú', 'Û', 'Ü':
			sb.WriteRune('U')
		case 'Ç':
			sb.WriteRune('C')
		default:
			sb.WriteRune(r)
		}
	}
	norm := stripXMLTVCountrySuffix(sb.String())

	// 2. Strip bracketed country tags like [CA], (CA), [QC], (QC), |CA|, |QC|, [FR], (US)
	bracketPrefixes := []string{"[CA]", "(CA)", "[QC]", "(QC)", "|CA|", "|QC|", "[FR]", "(FR)", "[US]", "(US)", "[UK]", "(UK)"}
	for _, bp := range bracketPrefixes {
		norm = strings.ReplaceAll(norm, bp, " ")
	}

	// 3. Strip leading prefix before delimiter '|', ':', ' - '
	norm = stripLeadingChannelPrefix(norm)
	for _, p24 := range []string{"24/7 ", "24/7-", "24/7|", "24-7 ", "247 "} {
		if strings.HasPrefix(norm, p24) {
			norm = strings.TrimSpace(norm[len(p24):])
			break
		}
	}

	// 4. Tokenize by separators (spaces, dots, underscores, dashes, slashes, brackets)
	words := strings.FieldsFunc(norm, func(r rune) bool {
		return r == ' ' || r == '\t' || r == '_' || r == '-' || r == '.' || r == '/' || r == '(' || r == ')' || r == '[' || r == ']' || r == '|' || r == ':'
	})

	var filtered []string
	for _, w := range words {
		wClean := strings.TrimSpace(w)
		if wClean == "" {
			continue
		}
		if epgNoiseTokens[wClean] {
			continue
		}
		filtered = append(filtered, wClean)
	}

	// Build combined clean alphanumeric key (keeping '+')
	var clean strings.Builder
	for _, w := range filtered {
		for _, ch := range w {
			if unicode.IsLetter(ch) || unicode.IsDigit(ch) || ch == '+' {
				clean.WriteRune(unicode.ToLower(ch))
			}
		}
	}
	res := clean.String()

	// 5. Canonical Quebec & French channel aliases
	switch {
	case strings.Contains(res, "radiocanada") || strings.Contains(res, "icitele") || strings.Contains(res, "cbft") || res == "src":
		return "radiocanada"
	case strings.Contains(res, "icirdi") || res == "rdi":
		return "rdi"
	case strings.Contains(res, "telequebec") || strings.Contains(res, "civq"):
		return "telequebec"
	case strings.Contains(res, "tvasports2") || res == "tvasports2":
		return "tvasports2"
	case strings.Contains(res, "tvasports") || res == "tvasports":
		return "tvasports1"
	case res == "tva" || strings.HasPrefix(res, "tvamontreal") || strings.HasPrefix(res, "tvaquebec") || strings.Contains(res, "cftm"):
		return "tva"
	case res == "rds" || res == "rds1" || strings.Contains(res, "reseaudessports"):
		return "rds1"
	case res == "rds2":
		return "rds2"
	case strings.Contains(res, "rdsinfo"):
		return "rdsinfo"
	case strings.Contains(res, "noovo") || strings.Contains(res, "cfjp") || strings.Contains(res, "vtele"):
		return "noovo"
	case strings.Contains(res, "lcn") || strings.Contains(res, "canalnouvelles"):
		return "lcn"
	case strings.Contains(res, "superecran4"):
		return "superecran4"
	case strings.Contains(res, "superecran3"):
		return "superecran3"
	case strings.Contains(res, "superecran2"):
		return "superecran2"
	case strings.Contains(res, "superecran"):
		return "superecran1"
	case strings.Contains(res, "cinepop"):
		return "cinepop"
	case strings.Contains(res, "canald"):
		return "canald"
	case strings.Contains(res, "canalvie"):
		return "canalvie"
	case strings.Contains(res, "casa"):
		return "casa"
	case strings.Contains(res, "ztele") || res == "canalz":
		return "ztele"
	case strings.Contains(res, "evasion"):
		return "evasion"
	case strings.Contains(res, "historia"):
		return "historia"
	case strings.Contains(res, "seriesplus") || strings.Contains(res, "series+"):
		return "seriesplus"
	case strings.Contains(res, "vrak"):
		return "vrak"
	case strings.Contains(res, "meteomedia"):
		return "meteomedia"
	case strings.Contains(res, "canal+") || strings.Contains(res, "canalplus"):
		return "canalplus"
	case res == "chektv" || strings.HasPrefix(res, "chekvancouver"):
		return "chek"
	case res == "appletv" || res == "appletv+" || res == "appletvplus" || res == "appletvoriginals" || res == "appletv+originals" || res == "appletv+originalsdummy":
		return "appletv+"
	case res == "netflixdummy" || res == "bellnetflix":
		return "netflix"
	case res == "wnbadummy" || res == "wnbabasketball":
		return "wnba"
	case res == "nbadummy" || res == "nbabasketball":
		return "nba"
	case res == "paramountmoviechannel" || res == "paramountmoviechanneldummy" || res == "paramountmovies" || res == "paramount+movies" || res == "paramountplusmovies":
		return "paramountmovies"
	}

	return res
}

// isEmptyEPGTitle detects explicit "no guide data" strings without dropping valid generic
// XMLTV channel schedules such as "Movie" or "Cinema".
func isEmptyEPGTitle(title string) bool {
	t := strings.ToLower(strings.TrimSpace(title))
	if t == "" {
		return true
	}
	switch t {
	case "no information", "no info", "no epg", "no data", "n/a", "none", "unknown", "off air", "tba", "tbd",
		"pas d'information", "aucune information", "programme indéterminé", "information non disponible":
		return true
	}
	return false
}

// IsPlaceholderEPGTitle detects generic dummy titles like "CINEMA" or "NO INFORMATION".
func IsPlaceholderEPGTitle(title string) bool {
	if isEmptyEPGTitle(title) {
		return true
	}
	switch strings.ToLower(strings.TrimSpace(title)) {
	case "cinema", "cinéma", "film", "films", "movie", "movies", "show", "series":
		return true
	}
	return false
}

func parse2Digits(s string, i int) (int, bool) {
	a := s[i] - '0'
	b := s[i+1] - '0'
	if a > 9 || b > 9 {
		return 0, false
	}
	return int(a)*10 + int(b), true
}

func parseXMLTVTimestamp(s string) (time.Time, error) {
	s = strings.TrimSpace(s)
	if len(s) < 14 {
		return time.Time{}, fmt.Errorf("invalid xmltv time %q", s)
	}
	y1, ok1 := parse2Digits(s, 0)
	y2, ok2 := parse2Digits(s, 2)
	mon, ok3 := parse2Digits(s, 4)
	day, ok4 := parse2Digits(s, 6)
	hr, ok5 := parse2Digits(s, 8)
	min, ok6 := parse2Digits(s, 10)
	sec, ok7 := parse2Digits(s, 12)
	if !ok1 || !ok2 || !ok3 || !ok4 || !ok5 || !ok6 || !ok7 {
		return time.Time{}, fmt.Errorf("invalid xmltv time %q", s)
	}
	t := time.Date(y1*100+y2, time.Month(mon), day, hr, min, sec, 0, time.UTC)

	// Parse optional timezone offset (" +0000", " -0400", "+0000", "-0400")
	tzPos := 14
	for tzPos < len(s) && s[tzPos] == ' ' {
		tzPos++
	}
	if tzPos+5 <= len(s) && (s[tzPos] == '+' || s[tzPos] == '-') {
		sign := 1
		if s[tzPos] == '-' {
			sign = -1
		}
		if oh, okH := parse2Digits(s, tzPos+1); okH {
			if om, okM := parse2Digits(s, tzPos+3); okM {
				zoneOffset := time.Duration(sign*(oh*3600+om*60)) * time.Second
				t = t.Add(-zoneOffset)
			}
		}
	}
	return t, nil
}

func readXMLText(decoder *xml.Decoder) (string, error) {
	var sb strings.Builder
	depth := 1
	for depth > 0 {
		tok, err := decoder.Token()
		if err != nil {
			return "", err
		}
		switch v := tok.(type) {
		case xml.StartElement:
			depth++
		case xml.EndElement:
			depth--
		case xml.CharData:
			if depth == 1 {
				sb.Write(v)
			}
		}
	}
	return strings.TrimSpace(sb.String()), nil
}

func readProgrammeTitleDesc(decoder *xml.Decoder) (string, string, error) {
	var title, desc string
	depth := 1
	for depth > 0 {
		tok, err := decoder.Token()
		if err != nil {
			return title, desc, err
		}
		switch el := tok.(type) {
		case xml.StartElement:
			if depth == 1 && el.Name.Local == "title" && title == "" {
				t, err := readXMLText(decoder)
				if err != nil {
					return title, desc, err
				}
				title = t
			} else if depth == 1 && el.Name.Local == "desc" && desc == "" {
				d, err := readXMLText(decoder)
				if err != nil {
					return title, desc, err
				}
				desc = d
			} else {
				if err := decoder.Skip(); err != nil {
					return title, desc, err
				}
			}
		case xml.EndElement:
			depth--
		}
	}
	return title, desc, nil
}

type countingReader struct {
	r    io.Reader
	read *int64
}

func (c *countingReader) Read(p []byte) (int, error) {
	n, err := c.r.Read(p)
	if n > 0 {
		atomic.AddInt64(c.read, int64(n))
	}
	return n, err
}

func parseXMLTVStream(
	r io.Reader,
	winStart, winEnd time.Time,
	sourceName, sourceURL string,
	skipChannels map[string]bool,
	pMap map[string][]EPGProgram,
	cMap map[string]EPGChannel,
	indexMap map[string]string,
) (int, int, int, error) {
	return parseXMLTVStreamFiltered(r, winStart, winEnd, sourceName, sourceURL, skipChannels, nil, pMap, cMap, indexMap, nil)
}

func parseXMLTVStreamForChannels(
	r io.Reader,
	winStart, winEnd time.Time,
	sourceName, sourceURL string,
	onlyChannels map[string]bool,
	pMap map[string][]EPGProgram,
	cMap map[string]EPGChannel,
	indexMap map[string]string,
) (int, int, int, error) {
	return parseXMLTVStreamFiltered(r, winStart, winEnd, sourceName, sourceURL, nil, onlyChannels, pMap, cMap, indexMap, nil)
}

func parseXMLTVStreamWithProgress(
	r io.Reader,
	winStart, winEnd time.Time,
	sourceName, sourceURL string,
	skipChannels map[string]bool,
	pMap map[string][]EPGProgram,
	cMap map[string]EPGChannel,
	indexMap map[string]string,
	onProgress func(channels, programs int),
) (int, int, int, error) {
	return parseXMLTVStreamFiltered(r, winStart, winEnd, sourceName, sourceURL, skipChannels, nil, pMap, cMap, indexMap, onProgress)
}

func parseXMLTVStreamFiltered(
	r io.Reader,
	winStart, winEnd time.Time,
	sourceName, sourceURL string,
	skipChannels map[string]bool,
	onlyChannels map[string]bool,
	pMap map[string][]EPGProgram,
	cMap map[string]EPGChannel,
	indexMap map[string]string,
	onProgress func(channels, programs int),
) (int, int, int, error) {
	br := bufio.NewReaderSize(r, 256*1024)
	decoder := xml.NewDecoder(br)
	cCount := 0
	pCount := 0
	skippedCh := 0

	var curChanID string
	var curChanNames []string
	var curChanIcon string

	for {
		tok, err := decoder.Token()
		if err != nil {
			if err == io.EOF {
				break
			}
			return cCount, pCount, skippedCh, err
		}

		switch el := tok.(type) {
		case xml.StartElement:
			if el.Name.Local == "channel" {
				curChanID = ""
				curChanNames = curChanNames[:0]
				curChanIcon = ""
				for _, attr := range el.Attr {
					if attr.Name.Local == "id" {
						curChanID = attr.Value
						break
					}
				}
				if curChanID == "" || skipChannels[curChanID] || (onlyChannels != nil && !onlyChannels[curChanID]) {
					if curChanID != "" {
						skippedCh++
					}
					curChanID = ""
					if err := decoder.Skip(); err != nil {
						return cCount, pCount, skippedCh, err
					}
				}
			} else if el.Name.Local == "display-name" && curChanID != "" {
				if name, errD := readXMLText(decoder); errD == nil && name != "" {
					curChanNames = append(curChanNames, name)
				}
			} else if el.Name.Local == "icon" && curChanID != "" {
				for _, attr := range el.Attr {
					if attr.Name.Local == "src" {
						curChanIcon = attr.Value
						break
					}
				}
				if err := decoder.Skip(); err != nil {
					return cCount, pCount, skippedCh, err
				}
			} else if el.Name.Local == "programme" {
				var chanAttr, startAttr, stopAttr string
				for _, attr := range el.Attr {
					switch attr.Name.Local {
					case "channel":
						chanAttr = attr.Value
					case "start":
						startAttr = attr.Value
					case "stop":
						stopAttr = attr.Value
					}
				}
				if chanAttr == "" || skipChannels[chanAttr] || (onlyChannels != nil && !onlyChannels[chanAttr]) {
					if err := decoder.Skip(); err != nil {
						return cCount, pCount, skippedCh, err
					}
					continue
				}

				startTime, errS := parseXMLTVTimestamp(startAttr)
				stopTime, errE := parseXMLTVTimestamp(stopAttr)
				if errS != nil || errE != nil || !stopTime.After(winStart) || !startTime.Before(winEnd) {
					if err := decoder.Skip(); err != nil {
						return cCount, pCount, skippedCh, err
					}
					continue
				}

				title, desc, errProg := readProgrammeTitleDesc(decoder)
				if errProg != nil {
					return cCount, pCount, skippedCh, errProg
				}
				if !isEmptyEPGTitle(title) {
					pMap[chanAttr] = append(pMap[chanAttr], EPGProgram{
						Title:       title,
						Description: desc,
						Start:       startTime,
						End:         stopTime,
						SourceName:  sourceName,
						SourceURL:   sourceURL,
					})
					if _, hasRaw := cMap[chanAttr]; !hasRaw {
						rawKey := strings.ToLower(strings.TrimSpace(chanAttr))
						if _, ok := indexMap[rawKey]; !ok {
							indexMap[rawKey] = chanAttr
						}
						if normID := NormalizeEPGChannelKey(chanAttr); normID != "" {
							if _, ok := indexMap[normID]; !ok {
								indexMap[normID] = chanAttr
							}
						}
					}
					pCount++
					if onProgress != nil && pCount%250 == 0 {
						onProgress(cCount, pCount)
					}
				}
			}
		case xml.EndElement:
			if el.Name.Local == "channel" && curChanID != "" {
				cMap[curChanID] = EPGChannel{
					ID:           curChanID,
					DisplayNames: append([]string(nil), curChanNames...),
					Icon:         curChanIcon,
				}
				rawKey := strings.ToLower(strings.TrimSpace(curChanID))
				indexMap[rawKey] = curChanID

				normID := NormalizeEPGChannelKey(curChanID)
				if normID != "" {
					indexMap[normID] = curChanID
				}
				for _, dName := range curChanNames {
					normName := NormalizeEPGChannelKey(dName)
					if normName != "" {
						indexMap[normName] = curChanID
					}
					if m := xmltvCallsignSuffixRe.FindStringSubmatch(strings.ToUpper(strings.TrimSpace(dName))); m != nil {
						bare := strings.ToLower(m[1])
						if _, exists := indexMap[bare]; !exists || m[2] == "DT" || m[2] == "TV" {
							indexMap[bare] = curChanID
						}
					}
				}
				cCount++
				if onProgress != nil && cCount%100 == 0 {
					onProgress(cCount, pCount)
				}
				curChanID = ""
			}
		}
	}
	return cCount, pCount, skippedCh, nil
}

// ResolveChannelEPGID finds the best XMLTV channel ID for a stream using:
// 1. Manual user overrides (/data/epg_mappings.json)
// 2. Existing original epg_channel_id if already valid
// 3. Normalized fuzzy matching across all external XMLTV channels and display names
func epgSourceCategoryGroup(source EPGSourceItem) string {
	name := strings.ToLower(source.Name)
	url := strings.ToLower(source.URL)
	switch {
	case strings.Contains(url, "epg_ripper_ca2.xml.gz"), strings.Contains(url, "epg.lat/files/ca.xml.gz"), strings.Contains(name, "canada & québec"), strings.Contains(name, "canada & quebec"), strings.Contains(name, "canada alternate"):
		return "AM"
	case strings.Contains(url, "epg_ripper_us2.xml.gz"), strings.Contains(name, "united states"):
		return "AM"
	case strings.Contains(url, "epg_ripper_fr1.xml.gz"), strings.Contains(name, "france"):
		return "EU"
	case source.ID == "preset_ca_quebec" || source.ID == "preset_ca_backup" || source.ID == "preset_us":
		return "AM"
	case source.ID == "preset_fr":
		return "EU"
	default:
		return ""
	}
}

func epgSourceRegion(source EPGSourceItem) string {
	name := strings.ToLower(source.Name)
	url := strings.ToLower(source.URL)
	switch {
	case strings.Contains(name, "canada"), strings.Contains(url, "_ca"), strings.Contains(url, "/ca.xml"):
		return "CA"
	case strings.Contains(name, "united states"), strings.Contains(url, "_us"), strings.Contains(url, "/us.xml"):
		return "US"
	case strings.Contains(name, "france"), strings.Contains(url, "_fr"), strings.Contains(url, "/fr.xml"):
		return "FR"
	case strings.Contains(name, "united kingdom"), strings.Contains(name, " uk"), strings.Contains(url, "_uk"), strings.Contains(url, "/uk.xml"):
		return "UK"
	default:
		return "Other"
	}
}

func epgGroupFromCategoryName(categoryName string) string {
	categoryName = strings.TrimSpace(categoryName)
	if closeBracket := strings.Index(categoryName, "]"); strings.HasPrefix(categoryName, "[") && closeBracket >= 0 {
		categoryName = strings.TrimSpace(categoryName[closeBracket+1:])
	}
	if pipe := strings.Index(categoryName, "|"); pipe >= 0 {
		categoryName = categoryName[:pipe]
	}
	return strings.ToUpper(strings.TrimSpace(categoryName))
}

func (e *EPGEnricher) ResolveChannelEPGID(streamID, channelName, origEPGID string) string {
	return e.ResolveChannelEPGIDForIDs(streamID, "", channelName, origEPGID, "")
}

func (e *EPGEnricher) ResolveChannelEPGIDForGroup(streamID, channelName, origEPGID, categoryGroup string) string {
	return e.ResolveChannelEPGIDForIDs(streamID, "", channelName, origEPGID, categoryGroup)
}

func (e *EPGEnricher) ResolveChannelEPGIDForIDs(streamID, virtualID, channelName, origEPGID, categoryGroup string) string {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.resolveChannelEPGIDForIDsLocked(streamID, virtualID, channelName, origEPGID, categoryGroup)
}

func matchChannelIndex(index map[string]string, origEPGID, normName, altNormName, callsignKey string) string {
	if len(index) == 0 {
		return ""
	}
	if origEPGID != "" {
		if canonID, ok := index[strings.ToLower(strings.TrimSpace(origEPGID))]; ok {
			return canonID
		}
		if canonID, ok := index[NormalizeEPGChannelKey(origEPGID)]; ok {
			return canonID
		}
	}
	if normName != "" {
		if canonID, ok := index[normName]; ok {
			return canonID
		}
	}
	if altNormName != "" {
		if canonID, ok := index[altNormName]; ok {
			return canonID
		}
	}
	if callsignKey != "" {
		if canonID, ok := index[callsignKey]; ok {
			return canonID
		}
	}
	return ""
}

func (e *EPGEnricher) resolveChannelEPGIDForIDsLocked(streamID, virtualID, channelName, origEPGID, categoryGroup string) string {
	// 1. Custom overrides (by virtual ID, stream ID, exact name, or normalized name)
	if target, ok := e.lookupCustomMappingLocked(streamID, virtualID, channelName); ok {
		return target
	}

	upperGroup := strings.ToUpper(categoryGroup)
	normKey := NormalizeEPGChannelKey(channelName)
	altNormKey := fallbackNormChannelName(channelName, normKey)
	callsignKey := extractBroadcastCallsignKey(channelName, origEPGID)
	if upperGroup == "AM" || upperGroup == "EU" {
		if canonID := matchChannelIndex(e.categoryIndexes[upperGroup], origEPGID, normKey, altNormKey, callsignKey); canonID != "" {
			return canonID
		}
	}

	// 2. Search general index (non-preset/custom XMLTV sources)
	if canonID := matchChannelIndex(e.channelIndex, origEPGID, normKey, altNormKey, callsignKey); canonID != "" {
		return canonID
	}

	// 3. Fallback across regional preset indexes ("AM", "EU") when categoryGroup is
	//    more specific (e.g. "CA", "QC", "FR", "SPORTS") or empty.
	for _, group := range []string{"AM", "EU"} {
		if group == upperGroup {
			continue
		}
		if canonID := matchChannelIndex(e.categoryIndexes[group], origEPGID, normKey, altNormKey, callsignKey); canonID != "" {
			return canonID
		}
	}

	// 4. Fallback to origEPGID if set, even if not in external index
	return origEPGID
}

// LookupProgrammes returns upcoming programmes matching channel name, streamID, or epgID.
func (e *EPGEnricher) LookupProgrammes(channelName, epgID string) []EPGProgram {
	e.mu.RLock()
	defer e.mu.RUnlock()

	normName := NormalizeEPGChannelKey(channelName)
	candidates := []string{
		epgID,
		strings.ToLower(strings.TrimSpace(epgID)),
		NormalizeEPGChannelKey(epgID),
		normName,
		fallbackNormChannelName(channelName, normName),
		extractBroadcastCallsignKey(channelName, epgID),
	}

	for _, k := range candidates {
		if k == "" {
			continue
		}
		if progs, ok := e.programsMap[k]; ok && len(progs) > 0 {
			return progs
		}
		if canonID, ok := e.channelIndex[k]; ok {
			if progs, ok2 := e.programsMap[canonID]; ok2 && len(progs) > 0 {
				return progs
			}
		}
	}

	// Region-specific sources are stored separately so channels from different
	// markets do not overwrite one another. Search those indexes as a fallback
	// for admin lookups and Xtream EPG enrichment.
	for _, group := range []string{"AM", "EU"} {
		programMap := e.categoryPrograms[group]
		channelIndex := e.categoryIndexes[group]
		for _, k := range candidates {
			if k == "" {
				continue
			}
			if progs, ok := programMap[k]; ok && len(progs) > 0 {
				return progs
			}
			if canonID, ok := channelIndex[k]; ok {
				if progs, ok := programMap[canonID]; ok && len(progs) > 0 {
					return progs
				}
			}
		}
	}

	if e.programsPruned {
		if progs := e.lookupPrunedWindowLocked(candidates, ""); len(progs) > 0 {
			return progs
		}
		e.mu.RUnlock()
		e.ensurePreviewWindow(time.Now(), 2*time.Hour)
		e.mu.RLock()
		if progs := e.lookupPrunedWindowLocked(candidates, ""); len(progs) > 0 {
			return progs
		}
	}
	if progs := ParseLiveEventFromChannelName(channelName, time.Now()); len(progs) > 0 {
		return progs
	}
	if progs := ParseGoldenRelaxFromChannelName(channelName, time.Now()); len(progs) > 0 {
		return progs
	}
	return e.musicInternetFallbackPrograms(channelName, epgID, "", time.Now())
}

func (e *EPGEnricher) LookupProgrammesFromSource(channelName, epgID, sourceID string) []EPGProgram {
	if sourceID != "" {
		normName := NormalizeEPGChannelKey(channelName)
		keys := []string{
			epgID,
			strings.ToLower(strings.TrimSpace(epgID)),
			NormalizeEPGChannelKey(epgID),
			normName,
			fallbackNormChannelName(channelName, normName),
			extractBroadcastCallsignKey(channelName, epgID),
		}
		e.mu.RLock()
		programMap := e.sourcePrograms[sourceID]
		channelIndex := e.sourceIndexes[sourceID]
		for _, key := range keys {
			if key == "" {
				continue
			}
			if programs := programMap[key]; len(programs) > 0 {
				out := append([]EPGProgram(nil), programs...)
				e.mu.RUnlock()
				return out
			}
			if canonicalID := channelIndex[key]; canonicalID != "" {
				if programs := programMap[canonicalID]; len(programs) > 0 {
					out := append([]EPGProgram(nil), programs...)
					e.mu.RUnlock()
					return out
				}
			}
		}
		pruned := e.programsPruned
		if pruned {
			if progs := e.lookupPrunedWindowLocked(keys, sourceID); len(progs) > 0 {
				e.mu.RUnlock()
				return progs
			}
		}
		e.mu.RUnlock()
		if pruned {
			e.ensurePreviewWindow(time.Now(), 2*time.Hour)
			e.mu.RLock()
			progs := e.lookupPrunedWindowLocked(keys, sourceID)
			e.mu.RUnlock()
			if len(progs) > 0 {
				return progs
			}
		}
		if progs := ParseLiveEventFromChannelName(channelName, time.Now()); len(progs) > 0 {
			return progs
		}
		if progs := ParseGoldenRelaxFromChannelName(channelName, time.Now()); len(progs) > 0 {
			return progs
		}
		return e.musicInternetFallbackPrograms(channelName, epgID, "", time.Now())
	}
	return e.LookupProgrammes(channelName, epgID)
}

func (e *EPGEnricher) lookupPrunedWindowLocked(keys []string, onlySourceID string) []EPGProgram {
	checkSource := func(srcID string) []EPGProgram {
		channelIndex := e.sourceIndexes[srcID]
		for _, winSourceMap := range []map[string]map[string][]EPGProgram{e.searchWindowPrograms, e.previewPrograms} {
			if winSourceMap == nil {
				continue
			}
			programMap := winSourceMap[srcID]
			if len(programMap) == 0 {
				continue
			}
			for _, key := range keys {
				if key == "" {
					continue
				}
				if programs := programMap[key]; len(programs) > 0 {
					return append([]EPGProgram(nil), programs...)
				}
				if channelIndex != nil {
					if canonicalID := channelIndex[key]; canonicalID != "" {
						if programs := programMap[canonicalID]; len(programs) > 0 {
							return append([]EPGProgram(nil), programs...)
						}
					}
				}
			}
		}
		return nil
	}
	if onlySourceID != "" {
		return checkSource(onlySourceID)
	}
	for _, s := range e.sources {
		if !s.Enabled {
			continue
		}
		if progs := checkSource(s.ID); len(progs) > 0 {
			return progs
		}
	}
	for srcID := range e.sourceChannels {
		if progs := checkSource(srcID); len(progs) > 0 {
			return progs
		}
	}
	return nil
}

// EnrichXtreamEPGListings enriches Xtream Codes player_api JSON epg_listings.
func (e *EPGEnricher) EnrichXtreamEPGListings(channelName, epgID string, rawListings []interface{}, sourceID string) []interface{} {
	return e.EnrichXtreamEPGListingsForIDs("", "", channelName, epgID, rawListings, sourceID)
}

// EnrichXtreamEPGListingsForIDs enriches Xtream Codes player_api JSON epg_listings with per-channel offset support.
func (e *EPGEnricher) EnrichXtreamEPGListingsForIDs(streamID, virtualID, channelName, epgID string, rawListings []interface{}, sourceID string) []interface{} {
	progs := e.LookupProgrammesFromSource(channelName, epgID, sourceID)
	if len(progs) == 0 {
		return rawListings
	}
	if offsetMin := e.GetChannelOffsetForIDs(streamID, virtualID, channelName); offsetMin != 0 {
		progs = ApplyOffsetToPrograms(progs, offsetMin)
	}

	now := time.Now()
	if len(rawListings) == 0 {
		out := make([]interface{}, 0, len(progs))
		for idx, p := range progs {
			if p.End.Before(now.Add(-15 * time.Minute)) {
				continue
			}
			out = append(out, map[string]interface{}{
				"id":              fmt.Sprintf("epg_%d_%d", now.Unix(), idx),
				"epg_id":          epgID,
				"title":           base64.StdEncoding.EncodeToString([]byte(p.Title)),
				"lang":            "fr",
				"start":           p.Start.Format("2006-01-02 15:04:05"),
				"end":             p.End.Format("2006-01-02 15:04:05"),
				"description":     base64.StdEncoding.EncodeToString([]byte(p.Description)),
				"channel_id":      epgID,
				"start_timestamp": fmt.Sprint(p.Start.Unix()),
				"stop_timestamp":  fmt.Sprint(p.End.Unix()),
				"source_name":     p.SourceName,
				"source_url":      p.SourceURL,
			})
			if len(out) >= 12 {
				break
			}
		}
		return out
	}

	for _, item := range rawListings {
		listingMap, ok := item.(map[string]interface{})
		if !ok {
			continue
		}

		rawTitleB64 := fmt.Sprint(listingMap["title"])
		decodedTitle := rawTitleB64
		if b, err := base64.StdEncoding.DecodeString(rawTitleB64); err == nil && len(b) > 0 {
			decodedTitle = string(b)
		}

		if IsPlaceholderEPGTitle(decodedTitle) || sourceID != "" {
			startUnixStr := fmt.Sprint(listingMap["start_timestamp"])
			var startSec int64
			fmt.Sscanf(startUnixStr, "%d", &startSec)
			slotTime := now
			if startSec > 0 {
				slotTime = time.Unix(startSec, 0)
			}

			for _, p := range progs {
				if (slotTime.Equal(p.Start) || slotTime.After(p.Start)) && slotTime.Before(p.End) {
					listingMap["title"] = base64.StdEncoding.EncodeToString([]byte(p.Title))
					listingMap["source_name"] = p.SourceName
					listingMap["source_url"] = p.SourceURL
					if p.Description != "" {
						listingMap["description"] = base64.StdEncoding.EncodeToString([]byte(p.Description))
					}
					break
				}
			}
		}
	}

	return rawListings
}

func findProgramsInStore(programsMap map[string][]EPGProgram, channelIndex map[string]string, resolvedEPG, channelName string) []EPGProgram {
	if len(programsMap) == 0 {
		return nil
	}
	if resolvedEPG != "" {
		if p := programsMap[resolvedEPG]; len(p) > 0 {
			return p
		}
		if canonID := channelIndex[strings.ToLower(resolvedEPG)]; canonID != "" {
			if p := programsMap[canonID]; len(p) > 0 {
				return p
			}
		}
		if canonID := channelIndex[NormalizeEPGChannelKey(resolvedEPG)]; canonID != "" {
			if p := programsMap[canonID]; len(p) > 0 {
				return p
			}
		}
	}
	if normName := NormalizeEPGChannelKey(channelName); normName != "" {
		if canonID := channelIndex[normName]; canonID != "" {
			if p := programsMap[canonID]; len(p) > 0 {
				return p
			}
		}
		if altNorm := fallbackNormChannelName(channelName, normName); altNorm != "" {
			if canonID := channelIndex[altNorm]; canonID != "" {
				if p := programsMap[canonID]; len(p) > 0 {
					return p
				}
			}
		}
	}
	if csKey := extractBroadcastCallsignKey(channelName, resolvedEPG); csKey != "" {
		if canonID := channelIndex[csKey]; canonID != "" {
			if p := programsMap[canonID]; len(p) > 0 {
				return p
			}
		}
	}
	return nil
}

func (e *EPGEnricher) lookupProgramsForTargetLocked(target StreamRoutingTarget, resolvedEPG string) []EPGProgram {
	sourceID := e.lookupCustomSourceLocked(target.OriginalID, target.VirtualID, target.Name)
	if sourceID != "" {
		if progs := findProgramsInStore(e.sourcePrograms[sourceID], e.sourceIndexes[sourceID], resolvedEPG, target.Name); len(progs) > 0 {
			return progs
		}
	}

	if customTarget, hasCustom := e.lookupCustomMappingLocked(target.OriginalID, target.VirtualID, target.Name); hasCustom && customTarget == "" {
		return nil
	}

	upperGroup := strings.ToUpper(target.CategoryGroup)
	if upperGroup == "AM" || upperGroup == "EU" {
		if progs := findProgramsInStore(e.categoryPrograms[upperGroup], e.categoryIndexes[upperGroup], resolvedEPG, target.Name); len(progs) > 0 {
			return progs
		}
	}
	if progs := findProgramsInStore(e.programsMap, e.channelIndex, resolvedEPG, target.Name); len(progs) > 0 {
		return progs
	}
	for _, group := range []string{"AM", "EU"} {
		if group == upperGroup {
			continue
		}
		if progs := findProgramsInStore(e.categoryPrograms[group], e.categoryIndexes[group], resolvedEPG, target.Name); len(progs) > 0 {
			return progs
		}
	}
	if progs := ParseLiveEventFromChannelName(target.Name, time.Now()); len(progs) > 0 {
		return progs
	}
	if progs := ParseGoldenRelaxFromChannelName(target.Name, time.Now()); len(progs) > 0 {
		return progs
	}
	return e.musicInternetFallbackPrograms(target.Name, resolvedEPG, target.CategoryGroup, time.Now())
}

var (
	liveEventDateMonthFirstRe = regexp.MustCompile(`(?i)\b(JANV?|F[EÉ]V|FEB|MARS?|APR|AVR|MAY|MAI|JUIN|JUN|JUIL|JUL|AO[UÛ]T|AUG|SEPT?|OCT|NOV|D[EÉ]C)\.?\s+(\d{1,2})(?:ST|ND|RD|TH)?\b`)
	liveEventDateDayFirstRe   = regexp.MustCompile(`(?i)\b(\d{1,2})(?:ST|ND|RD|TH)?\s+(JANV?|F[EÉ]V|FEB|MARS?|APR|AVR|MAY|MAI|JUIN|JUN|JUIL|JUL|AO[UÛ]T|AUG|SEPT?|OCT|NOV|D[EÉ]C)\.?\b`)
	liveEventTimeRe           = regexp.MustCompile(`(?i)\b(\d{1,2})(?:[:h](\d{2})\s*(AM|PM)?|\s*(AM|PM))\s*(ET|EST|EDT|CT|CST|CDT|MT|MST|MDT|PT|PST|PDT|UK|GMT|BST|CET|CEST|FR|PAR|PARIS|UTC)\b`)
	liveEventCombat           = regexp.MustCompile(`(?i)\b(FURY|JOSHUA|BOXING|UFC|BKFC|ARES|MMA|PPV|WRESTLE|FIGHT|BELLATOR|PFL)\b`)
)

func resolveEventLocation(tzCode string) *time.Location {
	switch strings.ToUpper(tzCode) {
	case "ET", "EST", "EDT":
		if loc, err := time.LoadLocation("America/New_York"); err == nil {
			return loc
		}
		return time.FixedZone("ET", -5*3600)
	case "CT", "CST", "CDT":
		if loc, err := time.LoadLocation("America/Chicago"); err == nil {
			return loc
		}
		return time.FixedZone("CT", -6*3600)
	case "MT", "MST", "MDT":
		if loc, err := time.LoadLocation("America/Denver"); err == nil {
			return loc
		}
		return time.FixedZone("MT", -7*3600)
	case "PT", "PST", "PDT":
		if loc, err := time.LoadLocation("America/Los_Angeles"); err == nil {
			return loc
		}
		return time.FixedZone("PT", -8*3600)
	case "UK", "GMT", "BST":
		if loc, err := time.LoadLocation("Europe/London"); err == nil {
			return loc
		}
		return time.FixedZone("UK", 0)
	case "CET", "CEST", "FR", "PAR", "PARIS":
		if loc, err := time.LoadLocation("Europe/Paris"); err == nil {
			return loc
		}
		return time.FixedZone("CET", 1*3600)
	default:
		return time.UTC
	}
}

func parseMonthAbbr(abbr string) (time.Month, bool) {
	switch strings.ToUpper(strings.TrimSuffix(abbr, ".")) {
	case "JAN", "JANV":
		return time.January, true
	case "FEB", "FEV", "FÉV":
		return time.February, true
	case "MAR", "MARS":
		return time.March, true
	case "APR", "AVR":
		return time.April, true
	case "MAY", "MAI":
		return time.May, true
	case "JUN", "JUIN":
		return time.June, true
	case "JUL", "JUIL":
		return time.July, true
	case "AUG", "AOUT", "AOÛT":
		return time.August, true
	case "SEP", "SEPT":
		return time.September, true
	case "OCT":
		return time.October, true
	case "NOV":
		return time.November, true
	case "DEC", "DÉC":
		return time.December, true
	default:
		return 0, false
	}
}

// ParseLiveEventFromChannelName synthesizes EPG programmes from PPV / live-event channel names
// such as "VIP - EN : FURY VS JOSHUA DEC 11 – 6:00 PM ET / 11:00" when no XMLTV guide exists.
func ParseLiveEventFromChannelName(channelName string, now time.Time) []EPGProgram {
	name := strings.TrimSpace(channelName)
	if name == "" {
		return nil
	}

	// Find the first timezone-qualified time in the full name so slashes inside event titles
	// (e.g. "CLEM @ WAKE / PITT @ GT DEC 13 – 2:00 PM ET / 7:00 PM UK") are preserved.
	timeLoc := liveEventTimeRe.FindStringSubmatchIndex(name)
	if timeLoc == nil {
		return nil
	}
	primary := name[:timeLoc[1]]
	timeMatches := liveEventTimeRe.FindStringSubmatch(primary)
	hour, errH := strconv.Atoi(timeMatches[1])
	minute := 0
	var errM error
	if timeMatches[2] != "" {
		minute, errM = strconv.Atoi(timeMatches[2])
	}
	if errH != nil || errM != nil || minute < 0 || minute > 59 || hour < 0 || hour > 23 {
		return nil
	}
	ampmStr := timeMatches[3]
	if ampmStr == "" {
		ampmStr = timeMatches[4]
	}
	ampm := strings.ToUpper(ampmStr)
	if ampm == "PM" && hour < 12 {
		hour += 12
	} else if ampm == "AM" && hour == 12 {
		hour = 0
	}
	loc := resolveEventLocation(timeMatches[5])

	nowInLoc := now.In(loc)
	month, day := nowInLoc.Month(), nowInLoc.Day()
	cutIdx := timeLoc[0]

	if dateLoc := liveEventDateMonthFirstRe.FindStringSubmatchIndex(primary); dateLoc != nil {
		dateMatches := liveEventDateMonthFirstRe.FindStringSubmatch(primary)
		if parsedMonth, ok := parseMonthAbbr(dateMatches[1]); ok {
			if parsedDay, errD := strconv.Atoi(dateMatches[2]); errD == nil && parsedDay >= 1 && parsedDay <= 31 {
				month = parsedMonth
				day = parsedDay
				if dateLoc[0] < cutIdx {
					cutIdx = dateLoc[0]
				}
			}
		}
	} else if dateLoc := liveEventDateDayFirstRe.FindStringSubmatchIndex(primary); dateLoc != nil {
		dateMatches := liveEventDateDayFirstRe.FindStringSubmatch(primary)
		if parsedMonth, ok := parseMonthAbbr(dateMatches[2]); ok {
			if parsedDay, errD := strconv.Atoi(dateMatches[1]); errD == nil && parsedDay >= 1 && parsedDay <= 31 {
				month = parsedMonth
				day = parsedDay
				if dateLoc[0] < cutIdx {
					cutIdx = dateLoc[0]
				}
			}
		}
	}

	year := nowInLoc.Year()
	if month == time.January && nowInLoc.Month() == time.December {
		year++
	} else if month == time.December && nowInLoc.Month() == time.January {
		year--
	}

	startTime := time.Date(year, month, day, hour, minute, 0, 0, loc)
	duration := 3 * time.Hour
	if liveEventCombat.MatchString(name) {
		duration = 4 * time.Hour
	}
	endTime := startTime.Add(duration)

	nowUTC := now.UTC()
	if endTime.Before(nowUTC.Add(-6*time.Hour)) || startTime.After(nowUTC.Add(14*24*time.Hour)) {
		return nil
	}

	title := strings.TrimSpace(primary[:cutIdx])
	if colonIdx := strings.IndexByte(title, ':'); colonIdx >= 0 && colonIdx+1 < len(title) {
		title = strings.TrimSpace(title[colonIdx+1:])
	}
	title = strings.TrimRight(title, " -–—|:")
	title = strings.TrimSpace(title)
	if title == "" {
		title = name
	}

	timeLabel := fmt.Sprintf("%s · %s – %s",
		startTime.In(loc).Format("Jan 2"),
		startTime.In(loc).Format("3:04 PM MST"),
		endTime.In(loc).Format("3:04 PM MST"),
	)
	desc := fmt.Sprintf("%s\n%s", name, timeLabel)

	var out []EPGProgram
	if startTime.After(nowUTC) {
		preStart := nowUTC.Truncate(time.Hour)
		if preStart.Before(startTime.UTC()) {
			out = append(out, EPGProgram{
				Title:       fmt.Sprintf("Upcoming: %s (%s)", title, startTime.In(loc).Format("Jan 2 · 3:04 PM MST")),
				Description: desc,
				Start:       preStart,
				End:         startTime.UTC(),
				SourceName:  "Channel Title (Auto-Event)",
			})
		}
	}

	out = append(out, EPGProgram{
		Title:       title,
		Description: desc,
		Start:       startTime.UTC(),
		End:         endTime.UTC(),
		SourceName:  "Channel Title (Auto-Event)",
	})
	return out
}

var goldenRelaxPreserveUpper = map[string]bool{
	"4K": true, "8K": true, "2K": true, "3D": true,
	"HD": true, "UHD": true, "FHD": true, "HDR": true,
	"TV": true, "VR": true, "ASMR": true, "USA": true, "UK": true, "EU": true,
}

func formatGoldenRelaxTitle(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	words := strings.Fields(raw)
	for i, w := range words {
		upper := strings.ToUpper(w)
		if goldenRelaxPreserveUpper[upper] {
			words[i] = upper
			continue
		}
		runes := []rune(strings.ToLower(w))
		if len(runes) > 0 {
			runes[0] = unicode.ToUpper(runes[0])
		}
		words[i] = string(runes)
	}
	return strings.Join(words, " ")
}

// ParseGoldenRelaxFromChannelName generates 1-hour EPG blocks for the next 7 days
// for channels in the "4 GOLDEN RELAX" section (named "RX - <TITLE>").
func ParseGoldenRelaxFromChannelName(channelName string, now time.Time) []EPGProgram {
	name := strings.TrimSpace(channelName)
	if name == "" {
		return nil
	}
	// Match "RX - ...", "RX – ...", "RX — ...", or "4 GOLDEN - ..."
	dashIdx := strings.IndexAny(name, "-–—")
	if dashIdx <= 0 {
		return nil
	}
	prefix := strings.ToUpper(strings.TrimSpace(name[:dashIdx]))
	if prefix != "RX" && prefix != "4 GOLDEN" {
		return nil
	}
	// Skip the full dash rune (en-dash/em-dash are multi-byte UTF-8)
	afterDash := name[dashIdx:]
	for i, r := range afterDash {
		if i > 0 {
			afterDash = afterDash[i:]
			break
		}
		if r != '-' && r != '–' && r != '—' {
			break
		}
	}
	title := formatGoldenRelaxTitle(afterDash)
	if title == "" {
		return nil
	}

	const blockHours = 4
	const totalBlocks = (7 * 24) / blockHours // 7 days in 4-hour blocks
	base := now.UTC().Truncate(blockHours * time.Hour)
	out := make([]EPGProgram, totalBlocks)
	for i := 0; i < totalBlocks; i++ {
		start := base.Add(time.Duration(i*blockHours) * time.Hour)
		out[i] = EPGProgram{
			Title:      title,
			Start:      start,
			End:        start.Add(blockHours * time.Hour),
			SourceName: "4 Golden Relax (Auto)",
		}
	}
	return out
}

// SetMusicInternetMatcher registers a predicate that identifies Music Internet channels
// eligible for the 2-hour block fallback schedule when no real XMLTV programme exists.
func (e *EPGEnricher) SetMusicInternetMatcher(fn func(channelName, epgID string) bool) {
	if e == nil {
		return
	}
	e.mu.Lock()
	e.isMusicInternetFn = fn
	e.mu.Unlock()
}

// BuildChannelNameFallbackPrograms generates 2-hour EPG blocks spanning 7 days
// using the channel name for both the title and description.
func BuildChannelNameFallbackPrograms(channelName string, now time.Time, sourceName string) []EPGProgram {
	title := strings.TrimSpace(channelName)
	if title == "" {
		return nil
	}
	const blockHours = 2
	const totalBlocks = (7 * 24) / blockHours // 7 days in 2-hour blocks
	base := now.UTC().Truncate(blockHours * time.Hour)
	out := make([]EPGProgram, totalBlocks)
	for i := 0; i < totalBlocks; i++ {
		start := base.Add(time.Duration(i*blockHours) * time.Hour)
		out[i] = EPGProgram{
			Title:       title,
			Description: title,
			Start:       start,
			End:         start.Add(blockHours * time.Hour),
			SourceName:  sourceName,
		}
	}
	return out
}

func (e *EPGEnricher) musicInternetFallbackPrograms(channelName, epgID, categoryGroup string, now time.Time) []EPGProgram {
	if e == nil {
		return nil
	}
	matched := strings.EqualFold(strings.TrimSpace(categoryGroup), VirtualInternetMusicCategoryName)
	if !matched && e.isMusicInternetFn != nil {
		matched = e.isMusicInternetFn(channelName, epgID)
	}
	if !matched {
		return nil
	}
	return BuildChannelNameFallbackPrograms(channelName, now, "Music Internet (Auto)")
}

// EnrichXMLTV creates or enriches the complete XMLTV guide requested by TiviMate & other players.
// It injects full <channel> and <programme> schedules for all matched live streams and external channels.
func (e *EPGEnricher) EnrichXMLTV(rawXML []byte, liveChannels []StreamRoutingTarget) []byte {
	e.mu.RLock()
	defer e.mu.RUnlock()

	var buf bytes.Buffer
	buf.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n")
	buf.WriteString(`<!DOCTYPE tv SYSTEM "xmltv.dtd">` + "\n")
	buf.WriteString(`<tv generator-info-name="iptv-proxy-enricher">` + "\n")

	emittedChannels := make(map[string]bool)
	channelsToPrograms := make(map[string][]EPGProgram)

	// 1. For every live channel provided by the proxy, emit XMLTV <channel> elements
	for _, target := range liveChannels {
		if target.StreamType != "live" || target.Name == "" {
			continue
		}

		streamID := target.OriginalID
		resolvedEPG := e.resolveChannelEPGIDForIDsLocked(streamID, target.VirtualID, target.Name, target.EPGChannelID, target.CategoryGroup)

		// Channel IDs to register for this live stream in TiviMate
		aliasIDs := make([]string, 0, 3)
		if target.VirtualID != "" {
			aliasIDs = append(aliasIDs, target.VirtualID)
		}
		if streamID != "" && streamID != target.VirtualID {
			aliasIDs = append(aliasIDs, streamID)
		}
		if resolvedEPG != "" && resolvedEPG != streamID && resolvedEPG != target.VirtualID {
			aliasIDs = append(aliasIDs, resolvedEPG)
		}

		progs := e.lookupProgramsForTargetLocked(target, resolvedEPG)
		if offsetMin := e.lookupCustomOffsetLocked(streamID, target.VirtualID, target.Name); offsetMin != 0 {
			progs = ApplyOffsetToPrograms(progs, offsetMin)
		}

		for _, cid := range aliasIDs {
			if cid == "" || emittedChannels[cid] {
				continue
			}
			emittedChannels[cid] = true

			buf.WriteString(`  <channel id="`)
			writeXMLEscaped(&buf, cid)
			buf.WriteString(`">` + "\n" + `    <display-name>`)
			writeXMLEscaped(&buf, target.Name)
			buf.WriteString(`</display-name>` + "\n")
			if resolvedEPG != "" && resolvedEPG != target.Name {
				buf.WriteString(`    <display-name>`)
				writeXMLEscaped(&buf, resolvedEPG)
				buf.WriteString(`</display-name>` + "\n")
			}
			iconURL := strings.TrimSpace(target.Icon)
			if iconURL == "" {
				iconURL = e.getChannelIconLocked(resolvedEPG)
			}
			if iconURL == "" {
				iconURL = e.getChannelIconLocked(cid)
			}
			if iconURL != "" {
				buf.WriteString(`    <icon src="`)
				writeXMLEscaped(&buf, iconURL)
				buf.WriteString(`" />` + "\n")
			}
			buf.WriteString(`  </channel>` + "\n")

			if len(progs) > 0 {
				channelsToPrograms[cid] = progs
			}
		}
	}

	// 2. Also emit external XMLTV channels that have programmes (skip empty unmapped channels when live catalog is loaded)
	hasLiveCatalog := len(liveChannels) > 0
	for cid, ch := range e.channels {
		if emittedChannels[cid] {
			continue
		}
		var extProgs []EPGProgram
		if progs, ok := e.programsMap[cid]; ok && len(progs) > 0 {
			extProgs = progs
		} else {
			for _, groupPrograms := range e.categoryPrograms {
				if progs, ok := groupPrograms[cid]; ok && len(progs) > 0 {
					extProgs = progs
					break
				}
			}
		}
		if hasLiveCatalog && len(extProgs) == 0 {
			continue
		}
		emittedChannels[cid] = true
		buf.WriteString(`  <channel id="`)
		writeXMLEscaped(&buf, cid)
		buf.WriteString(`">` + "\n")
		for _, dn := range ch.DisplayNames {
			buf.WriteString(`    <display-name>`)
			writeXMLEscaped(&buf, dn)
			buf.WriteString(`</display-name>` + "\n")
		}
		if ch.Icon != "" {
			buf.WriteString(`    <icon src="`)
			writeXMLEscaped(&buf, ch.Icon)
			buf.WriteString(`" />` + "\n")
		}
		buf.WriteString(`  </channel>` + "\n")

		if len(extProgs) > 0 {
			channelsToPrograms[cid] = extProgs
		}
	}

	// 3. Emit <programme> elements for all channels
	var timeBuf [24]byte
	for cid, progs := range channelsToPrograms {
		for _, p := range progs {
			buf.WriteString(`  <programme start="`)
			buf.Write(p.Start.UTC().AppendFormat(timeBuf[:0], "20060102150405 +0000"))
			buf.WriteString(`" stop="`)
			buf.Write(p.End.UTC().AppendFormat(timeBuf[:0], "20060102150405 +0000"))
			buf.WriteString(`" channel="`)
			writeXMLEscaped(&buf, cid)
			buf.WriteString(`">` + "\n" + `    <title lang="fr">`)
			writeXMLEscaped(&buf, p.Title)
			buf.WriteString(`</title>` + "\n")
			if p.Description != "" {
				buf.WriteString(`    <desc lang="fr">`)
				writeXMLEscaped(&buf, p.Description)
				buf.WriteString(`</desc>` + "\n")
			}
			buf.WriteString(`  </programme>` + "\n")
		}
	}

	buf.WriteString("</tv>\n")
	return buf.Bytes()
}

func writeXMLEscaped(buf *bytes.Buffer, s string) {
	if s == "" {
		return
	}
	if !strings.ContainsAny(s, `&<>'"`+"\t\n\r") {
		buf.WriteString(s)
		return
	}
	_ = xml.EscapeText(buf, []byte(s))
}

func resolveIDInIndexes(
	candidates []string,
	used map[string]bool,
	globalIndex map[string]string,
	catIndexes map[string]map[string]string,
	srcIndexes map[string]map[string]string,
	preferredSourceID string,
) {
	if preferredSourceID != "" && srcIndexes != nil {
		if idx := srcIndexes[preferredSourceID]; idx != nil {
			for _, k := range candidates {
				if k == "" {
					continue
				}
				if cid := idx[k]; cid != "" {
					used[cid] = true
				}
			}
		}
	}
	for _, k := range candidates {
		if k == "" {
			continue
		}
		if cid := globalIndex[k]; cid != "" {
			used[cid] = true
		}
		for _, grp := range []string{"AM", "EU"} {
			if idx := catIndexes[grp]; idx != nil {
				if cid := idx[k]; cid != "" {
					used[cid] = true
				}
			}
		}
	}
}

func (e *EPGEnricher) collectUsedEPGChannelIDs(
	globalIndex map[string]string,
	catIndexes, srcIndexes map[string]map[string]string,
) (map[string]bool, bool) {
	e.mu.RLock()
	provider := e.activeTargetsProvider
	e.mu.RUnlock()
	if provider == nil {
		return nil, false
	}

	targets := provider()
	if len(targets) == 0 {
		return nil, false
	}

	e.mu.RLock()
	defer e.mu.RUnlock()

	used := make(map[string]bool, len(targets)*2)
	for _, mappedID := range e.customMappings {
		if mappedID == "" {
			continue
		}
		used[mappedID] = true
		resolveIDInIndexes([]string{
			mappedID,
			strings.ToLower(strings.TrimSpace(mappedID)),
			NormalizeEPGChannelKey(mappedID),
		}, used, globalIndex, catIndexes, srcIndexes, "")
	}

	for _, t := range targets {
		if t.EPGChannelID != "" {
			used[t.EPGChannelID] = true
		}
		normName := NormalizeEPGChannelKey(t.Name)
		candidates := []string{
			t.EPGChannelID,
			strings.ToLower(strings.TrimSpace(t.EPGChannelID)),
			NormalizeEPGChannelKey(t.EPGChannelID),
			normName,
			fallbackNormChannelName(t.Name, normName),
			extractBroadcastCallsignKey(t.Name, t.EPGChannelID),
		}
		preferredSrc := e.lookupCustomSourceLocked(t.OriginalID, t.VirtualID, t.Name)
		resolveIDInIndexes(candidates, used, globalIndex, catIndexes, srcIndexes, preferredSrc)
	}
	return used, true
}

func pruneProgramMaps(
	used map[string]bool,
	progMap map[string][]EPGProgram,
	catPrograms, srcPrograms map[string]map[string][]EPGProgram,
) (kept, dropped int) {
	for cid := range progMap {
		if used[cid] {
			kept++
		} else {
			delete(progMap, cid)
			dropped++
		}
	}
	for _, grpMap := range catPrograms {
		for cid := range grpMap {
			if !used[cid] {
				delete(grpMap, cid)
			}
		}
	}
	for _, srcMap := range srcPrograms {
		for cid := range srcMap {
			if !used[cid] {
				delete(srcMap, cid)
			}
		}
	}
	return kept, dropped
}

// PruneUnusedPrograms drops EPG schedules for unmapped/unused XMLTV channels from memory,
// while retaining a compact rolling preview window so Admin XMLTV channel browsing stays populated.
func (e *EPGEnricher) PruneUnusedPrograms() {
	if e == nil {
		return
	}
	e.mu.RLock()
	if e.programsPruned || len(e.programsMap) == 0 || e.activeTargetsProvider == nil {
		e.mu.RUnlock()
		return
	}
	globalIndex := e.channelIndex
	catIndexes := e.categoryIndexes
	srcIndexes := e.sourceIndexes
	e.mu.RUnlock()

	usedIDs, ok := e.collectUsedEPGChannelIDs(globalIndex, catIndexes, srcIndexes)
	if !ok {
		return
	}

	now := time.Now()
	prevStart, prevEnd := now.Add(-2*time.Hour), now.Add(12*time.Hour)

	e.mu.Lock()
	if e.programsPruned {
		e.mu.Unlock()
		return
	}
	preview := extractPreviewWindowPrograms(e.sourcePrograms, prevStart, prevEnd)
	kept, dropped := pruneProgramMaps(usedIDs, e.programsMap, e.categoryPrograms, e.sourcePrograms)
	e.programsPruned = true
	e.previewPrograms = preview
	e.previewWindowStart = prevStart
	e.previewWindowEnd = prevEnd
	e.previewBuiltAt = now
	e.optionsCache = nil
	e.mu.Unlock()
	log.Printf("[iptv-proxy] Pruned unused EPG schedules: kept %d active channel schedules, dropped %d unused", kept, dropped)
}

func extractPreviewWindowPrograms(
	srcPrograms map[string]map[string][]EPGProgram,
	winStart, winEnd time.Time,
) map[string]map[string][]EPGProgram {
	if len(srcPrograms) == 0 {
		return nil
	}
	out := make(map[string]map[string][]EPGProgram, len(srcPrograms))
	for srcID, chMap := range srcPrograms {
		if len(chMap) == 0 {
			continue
		}
		compactMap := make(map[string][]EPGProgram, len(chMap))
		for cid, progs := range chMap {
			var slice []EPGProgram
			for i := range progs {
				p := progs[i]
				if !p.End.After(winStart) || !p.Start.Before(winEnd) {
					continue
				}
				slice = append(slice, EPGProgram{
					Title:      p.Title,
					Start:      p.Start,
					End:        p.End,
					SourceName: p.SourceName,
					SourceURL:  p.SourceURL,
				})
			}
			if len(slice) > 0 {
				compactMap[cid] = slice
			}
		}
		if len(compactMap) > 0 {
			out[srcID] = compactMap
		}
	}
	return out
}

// EnsureWindowLoaded ensures the pruned preview window covers [refTime, refTime+minAhead] when schedules are pruned.
func (e *EPGEnricher) EnsureWindowLoaded(refTime time.Time, minAhead time.Duration) {
	if minAhead <= 0 {
		minAhead = 2 * time.Hour
	}
	e.ensurePreviewWindow(refTime, minAhead)
}

func (e *EPGEnricher) ensurePreviewWindow(refTime time.Time, minAhead time.Duration) {
	if e == nil {
		return
	}
	isWindowValid := func() bool {
		return !e.programsPruned || (e.previewPrograms != nil &&
			!refTime.Before(e.previewWindowStart) &&
			!refTime.Add(minAhead).After(e.previewWindowEnd) &&
			time.Since(e.previewBuiltAt) < 2*time.Hour)
	}
	e.mu.RLock()
	if isWindowValid() {
		e.mu.RUnlock()
		return
	}
	e.mu.RUnlock()

	e.previewWindowMu.Lock()
	defer e.previewWindowMu.Unlock()

	e.mu.RLock()
	if isWindowValid() {
		e.mu.RUnlock()
		return
	}
	var sourcesCopy []EPGSourceItem
	for _, s := range e.sources {
		if s.Enabled {
			sourcesCopy = append(sourcesCopy, s)
		}
	}
	e.mu.RUnlock()

	if len(sourcesCopy) == 0 {
		return
	}

	winStart := refTime.Add(-2 * time.Hour)
	ahead := 12 * time.Hour
	if minAhead+2*time.Hour > ahead {
		ahead = minAhead + 2*time.Hour
	}
	winEnd := refTime.Add(ahead)
	built := make(map[string]map[string][]EPGProgram, len(sourcesCopy))
	var builtMu sync.Mutex
	var wg sync.WaitGroup
	sem := make(chan struct{}, 4)
	for _, s := range sourcesCopy {
		wg.Add(1)
		go func(src EPGSourceItem) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			body, err := os.Open(e.cacheFilePath(src.ID))
			if err != nil {
				return
			}
			defer body.Close()
			reader, closeGz := openXMLTVReader(body)
			defer closeGz()
			pMap := make(map[string][]EPGProgram)
			cMap := make(map[string]EPGChannel)
			idxMap := make(map[string]string)
			_, _, _, _ = parseXMLTVStream(reader, winStart, winEnd, src.Name, src.URL, nil, pMap, cMap, idxMap)
			for cid, progs := range pMap {
				for i := range progs {
					progs[i].Description = ""
				}
				if len(progs) > 1 {
					sort.Slice(progs, func(i, j int) bool {
						return progs[i].Start.Before(progs[j].Start)
					})
				}
				pMap[cid] = progs
			}
			if len(pMap) > 0 {
				builtMu.Lock()
				built[src.ID] = pMap
				builtMu.Unlock()
			}
		}(s)
	}
	wg.Wait()

	e.mu.Lock()
	if e.programsPruned && len(built) > 0 {
		e.previewPrograms = built
		e.previewWindowStart = winStart
		e.previewWindowEnd = winEnd
		e.previewBuiltAt = time.Now()
		e.optionsCache = nil
	}
	e.mu.Unlock()
}

func openXMLTVReader(r io.Reader) (io.Reader, func()) {
	bufHeader := make([]byte, 2)
	nRead, _ := io.ReadFull(r, bufHeader)
	if nRead == 2 && bufHeader[0] == 0x1f && bufHeader[1] == 0x8b {
		combined := io.MultiReader(bytes.NewReader(bufHeader), r)
		if gz, err := gzip.NewReader(combined); err == nil {
			return gz, func() { _ = gz.Close() }
		}
		return combined, func() {}
	}
	if nRead > 0 {
		return io.MultiReader(bytes.NewReader(bufHeader[:nRead]), r), func() {}
	}
	return r, func() {}
}

func (e *EPGEnricher) openCachedXMLTVFile(source EPGSourceItem) (io.ReadCloser, error) {
	path := e.cacheFilePath(source.ID)
	if f, err := os.Open(path); err == nil {
		return f, nil
	}
	body, _, err := e.cachedEPGStream(source, false)
	return body, err
}

func (e *EPGEnricher) promoteFromPreviewLocked(targetID, preferredSrc string) bool {
	if targetID == "" {
		return false
	}
	sourcesByID := make(map[string]EPGSourceItem, len(e.sources))
	for _, s := range e.sources {
		sourcesByID[s.ID] = s
	}
	promoteFrom := func(srcID string, srcMap map[string][]EPGProgram) bool {
		if len(srcMap) == 0 {
			return false
		}
		progs := srcMap[targetID]
		if len(progs) == 0 {
			return false
		}
		copied := append([]EPGProgram(nil), progs...)
		if e.sourcePrograms[srcID] == nil {
			e.sourcePrograms[srcID] = make(map[string][]EPGProgram)
		}
		e.sourcePrograms[srcID][targetID] = copied
		catGroup := epgSourceCategoryGroup(sourcesByID[srcID])
		if catGroup == "" {
			e.programsMap[targetID] = copied
		} else {
			if e.categoryPrograms[catGroup] == nil {
				e.categoryPrograms[catGroup] = make(map[string][]EPGProgram)
			}
			e.categoryPrograms[catGroup][targetID] = copied
		}
		return true
	}

	if preferredSrc != "" {
		for _, winMap := range []map[string]map[string][]EPGProgram{e.previewPrograms, e.searchWindowPrograms} {
			if winMap != nil && promoteFrom(preferredSrc, winMap[preferredSrc]) {
				return true
			}
		}
		return false
	}

	for _, winMap := range []map[string]map[string][]EPGProgram{e.previewPrograms, e.searchWindowPrograms} {
		if winMap == nil {
			continue
		}
		for srcID, srcMap := range winMap {
			if promoteFrom(srcID, srcMap) {
				return true
			}
		}
	}
	return false
}

// PromoteMappedPreviewPrograms immediately promotes any in-memory preview schedules for custom-mapped
// channels so they are available without waiting for a full XMLTV disk re-parse.
func (e *EPGEnricher) PromoteMappedPreviewPrograms() {
	if e == nil {
		return
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if !e.programsPruned || len(e.customMappings) == 0 {
		return
	}
	for key, targetID := range e.customMappings {
		if targetID == "" {
			continue
		}
		preferredSrc := e.customMappingSources[key]
		if preferredSrc != "" {
			if len(e.sourcePrograms[preferredSrc][targetID]) == 0 {
				e.promoteFromPreviewLocked(targetID, preferredSrc)
			}
			continue
		}
		if len(e.programsMap[targetID]) > 0 {
			continue
		}
		found := false
		for _, grpMap := range e.categoryPrograms {
			if len(grpMap[targetID]) > 0 {
				found = true
				break
			}
		}
		if !found {
			e.promoteFromPreviewLocked(targetID, "")
		}
	}
}

// EnsureMappedProgramsLoaded ensures all custom-mapped XMLTV channels have their
// programme schedules loaded in memory (including when unused schedules were pruned).
func (e *EPGEnricher) EnsureMappedProgramsLoaded() {
	if e == nil {
		return
	}
	e.mappedLoadMu.Lock()
	defer e.mappedLoadMu.Unlock()

	e.PromoteMappedPreviewPrograms()

	e.mu.RLock()
	if !e.programsPruned || len(e.customMappings) == 0 {
		e.mu.RUnlock()
		return
	}
	missing := make(map[string]bool)
	missingWithoutSource := make(map[string]bool)
	missingSourceIDs := make(map[string]bool)
	for key, targetID := range e.customMappings {
		if targetID == "" {
			continue
		}
		preferredSrc := e.customMappingSources[key]
		if preferredSrc != "" {
			if len(e.sourcePrograms[preferredSrc][targetID]) == 0 && !e.emptyMappedChecked[preferredSrc+"|"+targetID] {
				missing[targetID] = true
				missingSourceIDs[preferredSrc] = true
			}
			continue
		}
		if len(e.programsMap[targetID]) > 0 {
			continue
		}
		foundInGroup := false
		for _, grpMap := range e.categoryPrograms {
			if len(grpMap[targetID]) > 0 {
				foundInGroup = true
				break
			}
		}
		if !foundInGroup {
			missing[targetID] = true
			missingWithoutSource[targetID] = true
		}
	}
	if len(missing) == 0 {
		e.mu.RUnlock()
		return
	}

	// Find which locally cached sources actually contain the missing channel IDs
	var candidateSources []EPGSourceItem
	for _, s := range e.sources {
		if !s.Enabled {
			continue
		}
		if _, statErr := os.Stat(e.cacheFilePath(s.ID)); statErr != nil {
			continue
		}
		hasChannel := false
		for _, ch := range e.sourceChannels[s.ID] {
			if missingSourceIDs[s.ID] && missing[ch.ID] && !e.emptyMappedChecked[s.ID+"|"+ch.ID] {
				hasChannel = true
				break
			}
			if missingWithoutSource[ch.ID] && !e.emptyMappedChecked[s.ID+"|"+ch.ID] {
				hasChannel = true
				break
			}
		}
		if hasChannel {
			candidateSources = append(candidateSources, s)
		}
	}
	e.mu.RUnlock()

	if len(candidateSources) == 0 {
		return
	}

	now := time.Now()
	windowStart := now.Add(-6 * time.Hour)
	windowEnd := now.Add(36 * time.Hour)

	for _, s := range candidateSources {
		body, err := os.Open(e.cacheFilePath(s.ID))
		if err != nil {
			continue
		}
		reader, closeGz := openXMLTVReader(body)
		pMap := make(map[string][]EPGProgram)
		cMap := make(map[string]EPGChannel)
		idxMap := make(map[string]string)
		_, _, _, _ = parseXMLTVStreamForChannels(reader, windowStart, windowEnd, s.Name, s.URL, missing, pMap, cMap, idxMap)
		closeGz()
		body.Close()

		catGroup := epgSourceCategoryGroup(s)
		e.mu.Lock()
		if e.sourcePrograms[s.ID] == nil {
			e.sourcePrograms[s.ID] = make(map[string][]EPGProgram)
		}
		if e.emptyMappedChecked == nil {
			e.emptyMappedChecked = make(map[string]bool)
		}
		for cid := range missing {
			progs := pMap[cid]
			if len(progs) == 0 {
				e.emptyMappedChecked[s.ID+"|"+cid] = true
				continue
			}
			sort.Slice(progs, func(i, j int) bool {
				return progs[i].Start.Before(progs[j].Start)
			})
			e.sourcePrograms[s.ID][cid] = progs
			if catGroup == "" {
				e.programsMap[cid] = progs
			} else {
				if e.categoryPrograms[catGroup] == nil {
					e.categoryPrograms[catGroup] = make(map[string][]EPGProgram)
				}
				e.categoryPrograms[catGroup][cid] = progs
			}
		}
		e.mu.Unlock()
	}
}

// EPGSearchResult represents an XMLTV channel whose schedule matches a programme search query.
type EPGSearchResult struct {
	ID           string            `json:"id"`
	DisplayNames []string          `json:"display_names,omitempty"`
	Icon         string            `json:"icon,omitempty"`
	SourceID     string            `json:"source_id"`
	SourceName   string            `json:"source_name"`
	SourceURL    string            `json:"source_url"`
	Region       string            `json:"region"`
	Matches      []EPGProgramBrief `json:"matches"`
}

func tokenizeSearchQuery(query string) []string {
	raw := strings.Fields(strings.ToLower(strings.TrimSpace(query)))
	out := make([]string, 0, len(raw))
	for _, tok := range raw {
		tok = strings.Trim(tok, ",.;:!?\"'()[]{}")
		if tok != "" {
			out = append(out, tok)
		}
	}
	return out
}

func matchesAllTokens(haystack string, tokens []string) bool {
	if len(tokens) == 0 {
		return false
	}
	lower := strings.ToLower(haystack)
	for _, tok := range tokens {
		if !strings.Contains(lower, tok) {
			return false
		}
	}
	return true
}

// SearchProgrammes searches XMLTV programmes overlapping [winStart, winEnd] across all enabled sources
// where all query tokens appear in the programme title or description.
func (e *EPGEnricher) SearchProgrammes(query string, winStart, winEnd time.Time) []EPGSearchResult {
	if e == nil {
		return nil
	}
	tokens := tokenizeSearchQuery(query)
	if len(tokens) == 0 {
		return nil
	}
	phrase := strings.ToLower(strings.TrimSpace(query))

	e.mu.RLock()
	pruned := e.programsPruned
	useWindowCache := pruned && e.searchWindowPrograms != nil &&
		e.searchWindowStart.Equal(winStart) && e.searchWindowEnd.Equal(winEnd) &&
		time.Since(e.searchWindowBuiltAt) < 15*time.Minute
	var sourcesCopy []EPGSourceItem
	if pruned && !useWindowCache {
		for _, s := range e.sources {
			if s.Enabled {
				sourcesCopy = append(sourcesCopy, s)
			}
		}
	}
	e.mu.RUnlock()

	if pruned && !useWindowCache && len(sourcesCopy) > 0 {
		built := make(map[string]map[string][]EPGProgram, len(sourcesCopy))
		var builtMu sync.Mutex
		var wg sync.WaitGroup
		sem := make(chan struct{}, 4)
		for _, s := range sourcesCopy {
			wg.Add(1)
			go func(src EPGSourceItem) {
				defer wg.Done()
				sem <- struct{}{}
				defer func() { <-sem }()
				body, err := e.openCachedXMLTVFile(src)
				if err != nil {
					return
				}
				defer body.Close()
				reader, closeGz := openXMLTVReader(body)
				defer closeGz()
				pMap := make(map[string][]EPGProgram)
				cMap := make(map[string]EPGChannel)
				idxMap := make(map[string]string)
				_, _, _, _ = parseXMLTVStream(reader, winStart, winEnd, src.Name, src.URL, nil, pMap, cMap, idxMap)
				builtMu.Lock()
				built[src.ID] = pMap
				builtMu.Unlock()
			}(s)
		}
		wg.Wait()

		e.mu.Lock()
		e.searchWindowPrograms = built
		e.searchWindowStart = winStart
		e.searchWindowEnd = winEnd
		e.searchWindowBuiltAt = time.Now()
		e.mu.Unlock()
	}

	e.mu.RLock()
	defer e.mu.RUnlock()

	programSourceMap := e.sourcePrograms
	if e.programsPruned && e.searchWindowPrograms != nil {
		programSourceMap = e.searchWindowPrograms
	}

	sourceByID := make(map[string]EPGSourceItem, len(e.sources))
	for _, item := range e.sources {
		sourceByID[item.ID] = item
	}

	type scoredResult struct {
		result     EPGSearchResult
		exactMatch bool
	}
	var results []scoredResult

	for sourceID, channels := range e.sourceChannels {
		srcPrograms := programSourceMap[sourceID]
		if len(srcPrograms) == 0 {
			continue
		}
		src := sourceByID[sourceID]
		if !src.Enabled {
			continue
		}
		region := epgSourceRegion(src)
		srcIndexes := e.sourceIndexes[sourceID]

		for _, ch := range channels {
			progs := srcPrograms[ch.ID]
			if len(progs) == 0 && srcIndexes != nil {
				if canonID := srcIndexes[strings.ToLower(ch.ID)]; canonID != "" {
					progs = srcPrograms[canonID]
				}
			}
			if len(progs) == 0 {
				continue
			}
			var matched []EPGProgramBrief
			exact := false
			for i := range progs {
				p := progs[i]
				if !p.End.After(winStart) || !p.Start.Before(winEnd) {
					continue
				}
				combined := p.Title
				if p.Description != "" {
					combined += " " + p.Description
				}
				if !matchesAllTokens(combined, tokens) {
					continue
				}
				if strings.Contains(strings.ToLower(combined), phrase) {
					exact = true
				}
				matched = append(matched, EPGProgramBrief{
					Title: p.Title,
					Start: p.Start,
					End:   p.End,
				})
			}
			if len(matched) > 0 {
				sort.Slice(matched, func(i, j int) bool {
					return matched[i].Start.Before(matched[j].Start)
				})
				results = append(results, scoredResult{
					result: EPGSearchResult{
						ID:           ch.ID,
						DisplayNames: ch.DisplayNames,
						Icon:         ch.Icon,
						SourceID:     sourceID,
						SourceName:   src.Name,
						SourceURL:    src.URL,
						Region:       region,
						Matches:      matched,
					},
					exactMatch: exact,
				})
			}
		}
	}

	sort.Slice(results, func(i, j int) bool {
		if results[i].exactMatch != results[j].exactMatch {
			return results[i].exactMatch
		}
		if len(results[i].result.Matches) != len(results[j].result.Matches) {
			return len(results[i].result.Matches) > len(results[j].result.Matches)
		}
		nameI := results[i].result.ID
		if len(results[i].result.DisplayNames) > 0 {
			nameI = results[i].result.DisplayNames[0]
		}
		nameJ := results[j].result.ID
		if len(results[j].result.DisplayNames) > 0 {
			nameJ = results[j].result.DisplayNames[0]
		}
		return strings.ToLower(nameI) < strings.ToLower(nameJ)
	})

	if len(results) > 100 {
		results = results[:100]
	}
	out := make([]EPGSearchResult, len(results))
	for i := range results {
		out[i] = results[i].result
	}
	return out
}
