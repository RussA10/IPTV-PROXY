package config

import (
	"encoding/json"
	"os"
	"sync"
)

// AppearanceSettings controls UI theme, accent color, density, and localization.
type AppearanceSettings struct {
	Theme       string `json:"theme"`        // "dark" | "light" | "system"
	AccentColor string `json:"accent_color"` // "emerald" | "cyan" | "violet" | "amber" | "rose"
	Density     string `json:"density"`      // "comfortable" | "compact"
	TimeFormat  string `json:"time_format"`  // "24h" | "12h"
}

// EPGCatalogSettings controls EPG/M3U sync schedule, cleanup rules, and caching.
type EPGCatalogSettings struct {
	SyncIntervalHours   int    `json:"sync_interval_hours"`
	DeduplicateChannels bool   `json:"deduplicate_channels"`
	CategoryNamingRule  string `json:"category_naming_rule"` // "none" | "titlecase" | "uppercase" | "strip_prefix"
	CacheTTLHours       int    `json:"cache_ttl_hours"`
}

// SystemSettings controls automated backups and maintenance options.
type SystemSettings struct {
	AutoBackupEnabled       bool `json:"auto_backup_enabled"`
	AutoBackupIntervalHours int  `json:"auto_backup_interval_hours"`
}

// AppSettings aggregates all v2.0 global configuration sections.
type AppSettings struct {
	Appearance AppearanceSettings `json:"appearance"`
	EPGCatalog EPGCatalogSettings `json:"epg_catalog"`
	System     SystemSettings     `json:"system"`
}

// DefaultAppSettings returns sensible defaults for IPTV Proxy v2.0.
func DefaultAppSettings() AppSettings {
	return AppSettings{
		Appearance: AppearanceSettings{
			Theme:       "dark",
			AccentColor: "emerald",
			Density:     "comfortable",
			TimeFormat:  "24h",
		},
		EPGCatalog: EPGCatalogSettings{
			SyncIntervalHours:   12,
			DeduplicateChannels: false,
			CategoryNamingRule:  "none",
			CacheTTLHours:       24,
		},
		System: SystemSettings{
			AutoBackupEnabled:       false,
			AutoBackupIntervalHours: 24,
		},
	}
}

// SettingsManager manages thread-safe loading and persistence of AppSettings.
type SettingsManager struct {
	sync.RWMutex
	Path string
	Data AppSettings
}

// NewSettingsManager loads settings.json from disk or initializes defaults.
func NewSettingsManager(path string) *SettingsManager {
	sm := &SettingsManager{
		Path: path,
		Data: DefaultAppSettings(),
	}
	sm.Load()
	return sm
}

// Load reads settings from disk, applying defaults for any missing fields.
func (sm *SettingsManager) Load() {
	sm.Lock()
	defer sm.Unlock()

	defaults := DefaultAppSettings()
	sm.Data = defaults

	if sm.Path == "" {
		return
	}
	raw, err := os.ReadFile(sm.Path)
	if err != nil {
		return
	}
	var loaded AppSettings
	if err := json.Unmarshal(raw, &loaded); err != nil {
		return
	}
	normalizeAppSettings(&loaded, defaults)
	sm.Data = loaded
}

func normalizeAppSettings(s *AppSettings, d AppSettings) {
	if s.Appearance.Theme == "" {
		s.Appearance.Theme = d.Appearance.Theme
	}
	if s.Appearance.AccentColor == "" {
		s.Appearance.AccentColor = d.Appearance.AccentColor
	}
	if s.Appearance.Density == "" {
		s.Appearance.Density = d.Appearance.Density
	}
	if s.Appearance.TimeFormat == "" {
		s.Appearance.TimeFormat = d.Appearance.TimeFormat
	}
	if s.EPGCatalog.SyncIntervalHours <= 0 {
		s.EPGCatalog.SyncIntervalHours = d.EPGCatalog.SyncIntervalHours
	}
	if s.EPGCatalog.CategoryNamingRule == "" {
		s.EPGCatalog.CategoryNamingRule = d.EPGCatalog.CategoryNamingRule
	}
	if s.EPGCatalog.CacheTTLHours <= 0 {
		s.EPGCatalog.CacheTTLHours = d.EPGCatalog.CacheTTLHours
	}
	if s.System.AutoBackupIntervalHours <= 0 {
		s.System.AutoBackupIntervalHours = d.System.AutoBackupIntervalHours
	}
}

// Get returns a snapshot of the current AppSettings.
func (sm *SettingsManager) Get() AppSettings {
	sm.RLock()
	defer sm.RUnlock()
	return sm.Data
}

// Update replaces AppSettings and persists it to disk.
func (sm *SettingsManager) Update(next AppSettings) error {
	sm.Lock()
	defer sm.Unlock()
	normalizeAppSettings(&next, DefaultAppSettings())
	sm.Data = next
	return sm.saveUnlocked()
}

// Save writes AppSettings to disk.
func (sm *SettingsManager) Save() error {
	sm.RLock()
	defer sm.RUnlock()
	return sm.saveUnlocked()
}

func (sm *SettingsManager) saveUnlocked() error {
	if sm.Path == "" {
		return nil
	}
	data, err := json.MarshalIndent(sm.Data, "", "  ")
	if err != nil {
		return err
	}
	return WriteFileAtomic(sm.Path, data, 0600)
}
