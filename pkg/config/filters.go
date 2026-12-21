package config

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"os"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

const customMusicBaseID = 99000001

var (
	customMusicParensRe = regexp.MustCompile(`\s*\([^)]*\)`)
	customMusicSpacesRe = regexp.MustCompile(`\s{2,}`)
)

// CleanCustomMusicChannelName strips parenthetical metadata (such as "(720p)" or "(1080p)")
// from imported custom music channel names while keeping the rest of the title intact.
func CleanCustomMusicChannelName(name string) string {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return ""
	}
	cleaned := customMusicParensRe.ReplaceAllString(trimmed, " ")
	cleaned = customMusicSpacesRe.ReplaceAllString(cleaned, " ")
	cleaned = strings.TrimSpace(cleaned)
	if cleaned == "" {
		return trimmed
	}
	return cleaned
}

type CustomMusicChannel struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	URL         string `json:"url"`
	Logo        string `json:"logo,omitempty"`
	EPGID       string `json:"epg_id,omitempty"`
	Category    string `json:"category,omitempty"`
	ImportID    string `json:"import_id,omitempty"`
	Status      string `json:"status,omitempty"` // "online" | "offline" | ""
	LastChecked string `json:"last_checked,omitempty"`
}

// CustomImportBatch tracks a single M3U/M3U8 import into a custom section.
type CustomImportBatch struct {
	ID           string `json:"id"`
	Section      string `json:"section"`
	Filename     string `json:"filename"`
	ImportedAt   string `json:"imported_at"`
	TotalCount   int    `json:"total_count"`
	OnlineCount  int    `json:"online_count"`
	OfflineCount int    `json:"offline_count"`
}

// WatchlistItem represents a user-bookmarked movie or series for the TiviMate "À VOIR" section.
type WatchlistItem struct {
	ID      string `json:"id"`
	Type    string `json:"type"` // "vod" or "series"
	Title   string `json:"title"`
	Poster  string `json:"poster,omitempty"`
	Year    string `json:"year,omitempty"`
	Genre   string `json:"genre,omitempty"`
	Rating  string `json:"rating,omitempty"`
	Plot    string `json:"plot,omitempty"`
	AddedAt string `json:"added_at,omitempty"`
}

type FilterData struct {
	AllowedLiveCategories   []string             `json:"allowed_live_categories"`
	AllowedVODCategories    []string             `json:"allowed_vod_categories"`
	AllowedSeriesCategories []string             `json:"allowed_series_categories"`
	ExcludedMusicChannels   []string             `json:"excluded_music_channels,omitempty"`
	CustomMusicChannels     []CustomMusicChannel `json:"custom_music_channels,omitempty"`
	CustomImportBatches     []CustomImportBatch  `json:"custom_import_batches,omitempty"`
	Watchlist               []WatchlistItem      `json:"watchlist,omitempty"`
}

type Filters struct {
	sync.RWMutex
	Data               FilterData
	Path               string
	upperLive          []string
	upperVOD           []string
	upperSeries        []string
	excludedMusicIndex map[string]bool
	customMusicByID    map[string]CustomMusicChannel
}

func toUpperSlice(src []string) []string {
	if len(src) == 0 {
		return nil
	}
	out := make([]string, len(src))
	for i, s := range src {
		out[i] = strings.ToUpper(s)
	}
	return out
}

func (f *Filters) rebuildUpperCacheUnlocked() {
	f.upperLive = toUpperSlice(f.Data.AllowedLiveCategories)
	f.upperVOD = toUpperSlice(f.Data.AllowedVODCategories)
	f.upperSeries = toUpperSlice(f.Data.AllowedSeriesCategories)

	if len(f.Data.ExcludedMusicChannels) > 0 {
		f.excludedMusicIndex = make(map[string]bool, len(f.Data.ExcludedMusicChannels))
		for _, ex := range f.Data.ExcludedMusicChannels {
			if id := strings.TrimSpace(ex); id != "" {
				f.excludedMusicIndex[id] = true
			}
		}
	} else {
		f.excludedMusicIndex = nil
	}

	if len(f.Data.CustomMusicChannels) > 0 {
		f.customMusicByID = make(map[string]CustomMusicChannel, len(f.Data.CustomMusicChannels))
		for _, ch := range f.Data.CustomMusicChannels {
			if id := strings.TrimSpace(ch.ID); id != "" {
				f.customMusicByID[id] = ch
			}
		}
	} else {
		f.customMusicByID = nil
	}
}

func NewFilters(path string) *Filters {
	f := &Filters{
		Path: path,
		Data: FilterData{
			AllowedLiveCategories:   []string{},
			AllowedVODCategories:    []string{},
			AllowedSeriesCategories: []string{},
		},
	}
	f.Load()
	return f
}

func (f *Filters) Load() {
	f.Lock()
	defer f.Unlock()

	file, err := os.Open(f.Path)
	if err != nil {
		if os.IsNotExist(err) {
			log.Printf("[iptv-proxy] filters file not found at %s, using empty filters (allowing all)", f.Path)
		} else {
			log.Printf("[iptv-proxy] error opening filters file at %s: %v", f.Path, err)
		}
		return
	}
	defer file.Close()

	bytes, err := ioutil.ReadAll(file)
	if err != nil {
		log.Printf("[iptv-proxy] error reading filters file at %s: %v", f.Path, err)
		return
	}

	if err := json.Unmarshal(bytes, &f.Data); err != nil {
		log.Printf("[iptv-proxy] error parsing filters file at %s: %v", f.Path, err)
		return
	}
	cleanedAny := false
	for i := range f.Data.CustomMusicChannels {
		cleaned := CleanCustomMusicChannelName(f.Data.CustomMusicChannels[i].Name)
		if cleaned != f.Data.CustomMusicChannels[i].Name {
			f.Data.CustomMusicChannels[i].Name = cleaned
			cleanedAny = true
		}
	}
	if cleanedAny {
		if err := f.saveUnlocked(); err != nil {
			log.Printf("[iptv-proxy] error saving cleaned custom music channel names to %s: %v", f.Path, err)
		}
	}
	f.rebuildUpperCacheUnlocked()
	log.Printf("[iptv-proxy] Loaded filters successfully from %s (%d live, %d vod, %d series allowed)",
		f.Path, len(f.Data.AllowedLiveCategories), len(f.Data.AllowedVODCategories), len(f.Data.AllowedSeriesCategories))
}

func (f *Filters) Save(data FilterData) error {
	f.Lock()
	defer f.Unlock()

	if data.ExcludedMusicChannels == nil && len(f.Data.ExcludedMusicChannels) > 0 {
		data.ExcludedMusicChannels = append([]string(nil), f.Data.ExcludedMusicChannels...)
	}
	if data.CustomMusicChannels == nil && len(f.Data.CustomMusicChannels) > 0 {
		data.CustomMusicChannels = append([]CustomMusicChannel(nil), f.Data.CustomMusicChannels...)
	}
	if data.CustomImportBatches == nil && len(f.Data.CustomImportBatches) > 0 {
		data.CustomImportBatches = append([]CustomImportBatch(nil), f.Data.CustomImportBatches...)
	}
	f.Data = data
	f.rebuildUpperCacheUnlocked()

	return f.saveUnlocked()
}

func (f *Filters) saveUnlocked() error {
	bytes, err := json.MarshalIndent(f.Data, "", "  ")
	if err != nil {
		return err
	}

	err = WriteFileAtomic(f.Path, bytes, 0644)
	if err != nil {
		log.Printf("[iptv-proxy] error writing filters file at %s: %v", f.Path, err)
		return err
	}
	log.Printf("[iptv-proxy] Saved filters to %s successfully (%d live, %d vod, %d series allowed, %d music excluded)",
		f.Path, len(f.Data.AllowedLiveCategories), len(f.Data.AllowedVODCategories), len(f.Data.AllowedSeriesCategories), len(f.Data.ExcludedMusicChannels))
	return nil
}

func (f *Filters) GetExcludedMusicChannels() []string {
	f.RLock()
	defer f.RUnlock()
	return append([]string(nil), f.Data.ExcludedMusicChannels...)
}

func (f *Filters) IsMusicChannelExcluded(streamID string) bool {
	id := strings.TrimSpace(streamID)
	if id == "" {
		return false
	}
	f.RLock()
	defer f.RUnlock()
	if f.excludedMusicIndex != nil {
		return f.excludedMusicIndex[id]
	}
	for _, ex := range f.Data.ExcludedMusicChannels {
		if strings.TrimSpace(ex) == id {
			return true
		}
	}
	return false
}

func (f *Filters) ExcludeMusicChannel(streamID string) error {
	id := strings.TrimSpace(streamID)
	if id == "" {
		return nil
	}
	f.Lock()
	defer f.Unlock()
	if f.excludedMusicIndex != nil && f.excludedMusicIndex[id] {
		return nil
	}
	for _, ex := range f.Data.ExcludedMusicChannels {
		if strings.TrimSpace(ex) == id {
			return nil
		}
	}
	f.Data.ExcludedMusicChannels = append(f.Data.ExcludedMusicChannels, id)
	if f.excludedMusicIndex == nil {
		f.excludedMusicIndex = make(map[string]bool)
	}
	f.excludedMusicIndex[id] = true
	return f.saveUnlocked()
}

func (f *Filters) GetCustomMusicChannels() []CustomMusicChannel {
	f.RLock()
	defer f.RUnlock()
	return append([]CustomMusicChannel(nil), f.Data.CustomMusicChannels...)
}

func (f *Filters) GetCustomMusicChannelByID(streamID string) (CustomMusicChannel, bool) {
	id := strings.TrimSpace(streamID)
	if id == "" {
		return CustomMusicChannel{}, false
	}
	f.RLock()
	defer f.RUnlock()
	if f.customMusicByID != nil {
		ch, ok := f.customMusicByID[id]
		return ch, ok
	}
	for _, ch := range f.Data.CustomMusicChannels {
		if strings.TrimSpace(ch.ID) == id {
			return ch, true
		}
	}
	return CustomMusicChannel{}, false
}

func (f *Filters) AddCustomMusicChannels(channels []CustomMusicChannel) (int, int, error) {
	_, added, total, err := f.AddCustomChannelsToSection(channels, "MUSIC | INTERNET", "playlist.m3u")
	return added, total, err
}

// AddCustomChannelsToSection imports channels into a specific custom section and records an import batch.
func (f *Filters) AddCustomChannelsToSection(channels []CustomMusicChannel, section, filename string) (CustomImportBatch, int, int, error) {
	f.Lock()
	defer f.Unlock()

	section = strings.TrimSpace(section)
	if section == "" {
		section = "MUSIC | INTERNET"
	}
	filename = strings.TrimSpace(filename)
	if filename == "" {
		filename = "playlist.m3u"
	}

	batchID := fmt.Sprintf("imp_%d", time.Now().UnixNano())
	existingURLs := make(map[string]bool, len(f.Data.CustomMusicChannels))
	nextID := customMusicBaseID
	for _, ch := range f.Data.CustomMusicChannels {
		if u := strings.TrimSpace(ch.URL); u != "" {
			// Deduplicate within the same section
			chSec := strings.TrimSpace(ch.Category)
			if chSec == "" {
				chSec = "MUSIC | INTERNET"
			}
			if strings.EqualFold(chSec, section) {
				existingURLs[u] = true
			}
		}
		if n, err := strconv.Atoi(strings.TrimSpace(ch.ID)); err == nil && n >= nextID {
			nextID = n + 1
		}
	}

	added := 0
	for _, ch := range channels {
		ch.URL = strings.TrimSpace(ch.URL)
		if ch.URL == "" || existingURLs[ch.URL] {
			continue
		}
		ch.Name = CleanCustomMusicChannelName(ch.Name)
		if ch.Name == "" {
			ch.Name = fmt.Sprintf("Custom Stream %d", nextID-customMusicBaseID+1)
		}
		ch.ID = strconv.Itoa(nextID)
		ch.Category = section
		ch.ImportID = batchID
		nextID++
		existingURLs[ch.URL] = true
		f.Data.CustomMusicChannels = append(f.Data.CustomMusicChannels, ch)
		added++
	}

	if added == 0 {
		return CustomImportBatch{}, 0, len(f.Data.CustomMusicChannels), nil
	}

	batch := CustomImportBatch{
		ID:         batchID,
		Section:    section,
		Filename:   filename,
		ImportedAt: time.Now().UTC().Format(time.RFC3339),
		TotalCount: added,
	}
	f.Data.CustomImportBatches = append([]CustomImportBatch{batch}, f.Data.CustomImportBatches...)
	f.rebuildUpperCacheUnlocked()

	if err := f.saveUnlocked(); err != nil {
		return CustomImportBatch{}, 0, len(f.Data.CustomMusicChannels), err
	}
	return batch, added, len(f.Data.CustomMusicChannels), nil
}

// GetCustomSections returns distinct custom section names in order.
func (f *Filters) GetCustomSections() []string {
	f.RLock()
	defer f.RUnlock()
	seen := make(map[string]bool)
	var sections []string
	for _, ch := range f.Data.CustomMusicChannels {
		sec := strings.TrimSpace(ch.Category)
		if sec == "" {
			sec = "MUSIC | INTERNET"
		}
		if !seen[sec] {
			seen[sec] = true
			sections = append(sections, sec)
		}
	}
	return sections
}

// GetCustomOverview returns synthesized + recorded import batches with live channel counts.
func (f *Filters) GetCustomOverview() ([]string, []CustomImportBatch, []CustomMusicChannel) {
	f.RLock()
	defer f.RUnlock()

	channels := make([]CustomMusicChannel, len(f.Data.CustomMusicChannels))
	seenSec := make(map[string]bool)
	var sections []string
	batchStats := make(map[string]*CustomImportBatch)

	for i, ch := range f.Data.CustomMusicChannels {
		if strings.TrimSpace(ch.Category) == "" {
			ch.Category = "MUSIC | INTERNET"
		}
		channels[i] = ch
		if !seenSec[ch.Category] {
			seenSec[ch.Category] = true
			sections = append(sections, ch.Category)
		}
	}

	// Build batches from stored batches + synthesize legacy batch if needed
	batchesOut := make([]CustomImportBatch, 0, len(f.Data.CustomImportBatches)+1)
	for _, b := range f.Data.CustomImportBatches {
		cp := b
		cp.TotalCount = 0
		cp.OnlineCount = 0
		cp.OfflineCount = 0
		batchesOut = append(batchesOut, cp)
		batchStats[cp.ID] = &batchesOut[len(batchesOut)-1]
	}

	var legacyBatch *CustomImportBatch
	for _, ch := range channels {
		b, ok := batchStats[ch.ImportID]
		if !ok {
			if legacyBatch == nil {
				legacyDate := time.Date(2026, 12, 15, 20, 30, 0, 0, time.Local).UTC().Format(time.RFC3339)
				legacyBatch = &CustomImportBatch{
					ID:         "legacy-" + ch.Category,
					Section:    ch.Category,
					Filename:   "Initial Import",
					ImportedAt: legacyDate,
				}
			}
			b = legacyBatch
		}
		b.TotalCount++
		switch ch.Status {
		case "online":
			b.OnlineCount++
		case "offline":
			b.OfflineCount++
		}
	}
	if legacyBatch != nil && legacyBatch.TotalCount > 0 {
		batchesOut = append(batchesOut, *legacyBatch)
	}

	// Filter out empty batches
	nonEmpty := make([]CustomImportBatch, 0, len(batchesOut))
	for _, b := range batchesOut {
		if b.TotalCount > 0 {
			nonEmpty = append(nonEmpty, b)
		}
	}
	return sections, nonEmpty, channels
}

// DeleteCustomSection removes all channels and import batches belonging to a section.
func (f *Filters) DeleteCustomSection(section string) (int, error) {
	section = strings.TrimSpace(section)
	if section == "" {
		return 0, nil
	}
	f.Lock()
	defer f.Unlock()

	removed := 0
	kept := make([]CustomMusicChannel, 0, len(f.Data.CustomMusicChannels))
	for _, ch := range f.Data.CustomMusicChannels {
		sec := strings.TrimSpace(ch.Category)
		if sec == "" {
			sec = "MUSIC | INTERNET"
		}
		if strings.EqualFold(sec, section) {
			removed++
			continue
		}
		kept = append(kept, ch)
	}
	keptBatches := make([]CustomImportBatch, 0, len(f.Data.CustomImportBatches))
	for _, b := range f.Data.CustomImportBatches {
		if !strings.EqualFold(strings.TrimSpace(b.Section), section) {
			keptBatches = append(keptBatches, b)
		}
	}
	f.Data.CustomMusicChannels = kept
	f.Data.CustomImportBatches = keptBatches
	f.rebuildUpperCacheUnlocked()
	return removed, f.saveUnlocked()
}

// DeleteCustomBatch removes all channels and the batch record for a specific import ID.
func (f *Filters) DeleteCustomBatch(batchID string) (int, error) {
	batchID = strings.TrimSpace(batchID)
	if batchID == "" {
		return 0, nil
	}
	if strings.HasPrefix(batchID, "legacy-") {
		return f.DeleteCustomSection(strings.TrimPrefix(batchID, "legacy-"))
	}
	f.Lock()
	defer f.Unlock()

	removed := 0
	kept := make([]CustomMusicChannel, 0, len(f.Data.CustomMusicChannels))
	for _, ch := range f.Data.CustomMusicChannels {
		if ch.ImportID == batchID {
			removed++
			continue
		}
		kept = append(kept, ch)
	}
	keptBatches := make([]CustomImportBatch, 0, len(f.Data.CustomImportBatches))
	for _, b := range f.Data.CustomImportBatches {
		if b.ID != batchID {
			keptBatches = append(keptBatches, b)
		}
	}
	f.Data.CustomMusicChannels = kept
	f.Data.CustomImportBatches = keptBatches
	f.rebuildUpperCacheUnlocked()
	return removed, f.saveUnlocked()
}

// UpdateCustomChannelStatuses updates online/offline status for checked channel IDs.
func (f *Filters) UpdateCustomChannelStatuses(statuses map[string]string, checkedAt string) error {
	if len(statuses) == 0 {
		return nil
	}
	f.Lock()
	defer f.Unlock()
	changed := false
	for i := range f.Data.CustomMusicChannels {
		if st, ok := statuses[f.Data.CustomMusicChannels[i].ID]; ok {
			f.Data.CustomMusicChannels[i].Status = st
			f.Data.CustomMusicChannels[i].LastChecked = checkedAt
			changed = true
		}
	}
	if !changed {
		return nil
	}
	f.rebuildUpperCacheUnlocked()
	return f.saveUnlocked()
}

func (f *Filters) RemoveCustomMusicChannel(streamID string) (bool, error) {
	id := strings.TrimSpace(streamID)
	if id == "" {
		return false, nil
	}
	f.Lock()
	defer f.Unlock()

	filtered := f.Data.CustomMusicChannels[:0]
	removed := false
	for _, ch := range f.Data.CustomMusicChannels {
		if strings.TrimSpace(ch.ID) == id {
			removed = true
			continue
		}
		filtered = append(filtered, ch)
	}
	if !removed {
		return false, nil
	}
	f.Data.CustomMusicChannels = filtered
	f.rebuildUpperCacheUnlocked()
	return true, f.saveUnlocked()
}

func (f *Filters) ClearCustomMusicChannels() error {
	f.Lock()
	defer f.Unlock()
	if len(f.Data.CustomMusicChannels) == 0 {
		return nil
	}
	f.Data.CustomMusicChannels = nil
	f.Data.CustomImportBatches = nil
	f.customMusicByID = nil
	return f.saveUnlocked()
}

func (f *Filters) GetWatchlist(itemType string) []WatchlistItem {
	f.RLock()
	defer f.RUnlock()
	var out []WatchlistItem
	for _, it := range f.Data.Watchlist {
		if itemType == "" || it.Type == itemType {
			out = append(out, it)
		}
	}
	return out
}

func (f *Filters) IsInWatchlist(itemType, id string) bool {
	f.RLock()
	defer f.RUnlock()
	for _, it := range f.Data.Watchlist {
		if it.Type == itemType && it.ID == id {
			return true
		}
	}
	return false
}

func (f *Filters) ToggleWatchlist(item WatchlistItem) (bool, error) {
	f.Lock()
	defer f.Unlock()
	for i, existing := range f.Data.Watchlist {
		if existing.Type == item.Type && existing.ID == item.ID {
			f.Data.Watchlist = append(f.Data.Watchlist[:i], f.Data.Watchlist[i+1:]...)
			return false, f.saveUnlocked()
		}
	}
	if item.AddedAt == "" {
		item.AddedAt = time.Now().UTC().Format(time.RFC3339)
	}
	f.Data.Watchlist = append([]WatchlistItem{item}, f.Data.Watchlist...)
	return true, f.saveUnlocked()
}

func (f *Filters) IsAllowed(categoryType string, categoryName string) bool {
	f.RLock()
	defer f.RUnlock()

	var allowedPrefixes []string
	switch categoryType {
	case "live":
		allowedPrefixes = f.upperLive
		if len(allowedPrefixes) == 0 && len(f.Data.AllowedLiveCategories) > 0 {
			allowedPrefixes = toUpperSlice(f.Data.AllowedLiveCategories)
		}
	case "vod":
		allowedPrefixes = f.upperVOD
		if len(allowedPrefixes) == 0 && len(f.Data.AllowedVODCategories) > 0 {
			allowedPrefixes = toUpperSlice(f.Data.AllowedVODCategories)
		}
	case "series":
		allowedPrefixes = f.upperSeries
		if len(allowedPrefixes) == 0 && len(f.Data.AllowedSeriesCategories) > 0 {
			allowedPrefixes = toUpperSlice(f.Data.AllowedSeriesCategories)
		}
	}

	if len(allowedPrefixes) == 0 {
		return true
	}

	nameUpper := strings.ToUpper(categoryName)
	for _, prefix := range allowedPrefixes {
		if strings.HasPrefix(nameUpper, prefix) {
			return true
		}
	}
	return false
}
