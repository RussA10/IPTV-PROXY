package config

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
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
	ID    string `json:"id"`
	Name  string `json:"name"`
	URL   string `json:"url"`
	Logo  string `json:"logo,omitempty"`
	EPGID string `json:"epg_id,omitempty"`
}

type FilterData struct {
	AllowedLiveCategories   []string             `json:"allowed_live_categories"`
	AllowedVODCategories    []string             `json:"allowed_vod_categories"`
	AllowedSeriesCategories []string             `json:"allowed_series_categories"`
	ExcludedMusicChannels   []string             `json:"excluded_music_channels,omitempty"`
	CustomMusicChannels     []CustomMusicChannel `json:"custom_music_channels,omitempty"`
}

type Filters struct {
	sync.RWMutex
	Data FilterData
	Path string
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
	f.Data = data

	return f.saveUnlocked()
}

func (f *Filters) saveUnlocked() error {
	bytes, err := json.MarshalIndent(f.Data, "", "  ")
	if err != nil {
		return err
	}

	dir := filepath.Dir(f.Path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		log.Printf("[iptv-proxy] error creating directory %s for filters: %v", dir, err)
	}

	err = ioutil.WriteFile(f.Path, bytes, 0644)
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
	for _, ex := range f.Data.ExcludedMusicChannels {
		if strings.TrimSpace(ex) == id {
			return nil
		}
	}
	f.Data.ExcludedMusicChannels = append(f.Data.ExcludedMusicChannels, id)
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
	for _, ch := range f.Data.CustomMusicChannels {
		if strings.TrimSpace(ch.ID) == id {
			return ch, true
		}
	}
	return CustomMusicChannel{}, false
}

func (f *Filters) AddCustomMusicChannels(channels []CustomMusicChannel) (int, int, error) {
	f.Lock()
	defer f.Unlock()

	existingURLs := make(map[string]bool, len(f.Data.CustomMusicChannels))
	nextID := customMusicBaseID
	for _, ch := range f.Data.CustomMusicChannels {
		if u := strings.TrimSpace(ch.URL); u != "" {
			existingURLs[u] = true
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
			ch.Name = fmt.Sprintf("Music Stream %d", nextID-customMusicBaseID+1)
		}
		ch.ID = strconv.Itoa(nextID)
		nextID++
		existingURLs[ch.URL] = true
		f.Data.CustomMusicChannels = append(f.Data.CustomMusicChannels, ch)
		added++
	}

	if added == 0 {
		return 0, len(f.Data.CustomMusicChannels), nil
	}
	if err := f.saveUnlocked(); err != nil {
		return 0, len(f.Data.CustomMusicChannels), err
	}
	return added, len(f.Data.CustomMusicChannels), nil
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
	return true, f.saveUnlocked()
}

func (f *Filters) ClearCustomMusicChannels() error {
	f.Lock()
	defer f.Unlock()
	if len(f.Data.CustomMusicChannels) == 0 {
		return nil
	}
	f.Data.CustomMusicChannels = nil
	return f.saveUnlocked()
}

func (f *Filters) IsAllowed(categoryType string, categoryName string) bool {
	f.RLock()
	defer f.RUnlock()

	var allowedPrefixes []string
	switch categoryType {
	case "live":
		allowedPrefixes = f.Data.AllowedLiveCategories
	case "vod":
		allowedPrefixes = f.Data.AllowedVODCategories
	case "series":
		allowedPrefixes = f.Data.AllowedSeriesCategories
	}

	if len(allowedPrefixes) == 0 {
		return true
	}

	nameUpper := strings.ToUpper(categoryName)
	for _, prefix := range allowedPrefixes {
		if strings.HasPrefix(nameUpper, strings.ToUpper(prefix)) {
			return true
		}
	}
	return false
}
