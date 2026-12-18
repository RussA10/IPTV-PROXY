package config

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"os"
	"sync"
	"time"
)

// AppearanceSettings controls UI theme, accent color, density, and localization.
type AppearanceSettings struct {
	Theme       string `json:"theme"`        // "dark" | "light" | "system"
	AccentColor string `json:"accent_color"` // "emerald" | "cyan" | "violet" | "amber" | "rose"
	Density     string `json:"density"`      // "comfortable" | "compact"
	TimeFormat  string `json:"time_format"`  // "24h" | "12h"
	Timezone    string `json:"timezone"`     // e.g. "Local", "UTC", "America/New_York"
}

// ProxyNetworkSettings controls background monitoring, buffering, and access security.
type ProxyNetworkSettings struct {
	MonitorIntervalMin    int      `json:"monitor_interval_min"`
	LatencyAlertMs        int      `json:"latency_alert_ms"`
	StreamTimeoutSec      int      `json:"stream_timeout_sec"`
	ReconnectRetries      int      `json:"reconnect_retries"`
	IPWhitelist           []string `json:"ip_whitelist"`
	IPBlacklist           []string `json:"ip_blacklist"`
	AllowedUserAgents     []string `json:"allowed_user_agents"`
	DefaultMaxConnections int      `json:"default_max_connections"`
	DetailedAccessLogging bool     `json:"detailed_access_logging"`
}

// EPGCatalogSettings controls EPG/M3U sync schedule, cleanup rules, and caching.
type EPGCatalogSettings struct {
	SyncIntervalHours    int    `json:"sync_interval_hours"`
	AutoHideOfflineAfter int    `json:"auto_hide_offline_after"`
	DeduplicateChannels  bool   `json:"deduplicate_channels"`
	CategoryNamingRule   string `json:"category_naming_rule"` // "none" | "titlecase" | "uppercase" | "strip_prefix"
	CacheTTLHours        int    `json:"cache_ttl_hours"`
}

// APIKeyItem represents a named API token for programmatic access.
type APIKeyItem struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Key       string `json:"key"`
	CreatedAt string `json:"created_at"`
	LastUsed  string `json:"last_used,omitempty"`
}

// NotificationSettings controls admin API keys and alert webhooks.
type NotificationSettings struct {
	Enabled              bool         `json:"enabled"`
	DiscordWebhook       string       `json:"discord_webhook"`
	TelegramBotToken     string       `json:"telegram_bot_token"`
	TelegramChatID       string       `json:"telegram_chat_id"`
	CustomWebhookURL     string       `json:"custom_webhook_url"`
	AlertOnProviderDown  bool         `json:"alert_on_provider_down"`
	AlertOnEPGFail       bool         `json:"alert_on_epg_fail"`
	AlertOnPeakThreshold int          `json:"alert_on_peak_threshold"`
	APIKeys              []APIKeyItem `json:"api_keys"`
}

// SystemSettings controls automated backups and maintenance options.
type SystemSettings struct {
	AutoBackupEnabled       bool `json:"auto_backup_enabled"`
	AutoBackupIntervalHours int  `json:"auto_backup_interval_hours"`
}

// AppSettings aggregates all v2.0 global configuration sections.
type AppSettings struct {
	Appearance    AppearanceSettings   `json:"appearance"`
	ProxyNetwork  ProxyNetworkSettings `json:"proxy_network"`
	EPGCatalog    EPGCatalogSettings   `json:"epg_catalog"`
	Notifications NotificationSettings `json:"notifications"`
	System        SystemSettings       `json:"system"`
}

// DefaultAppSettings returns sensible defaults for IPTV Proxy v2.0.
func DefaultAppSettings() AppSettings {
	return AppSettings{
		Appearance: AppearanceSettings{
			Theme:       "dark",
			AccentColor: "emerald",
			Density:     "comfortable",
			TimeFormat:  "24h",
			Timezone:    "Local",
		},
		ProxyNetwork: ProxyNetworkSettings{
			MonitorIntervalMin:    5,
			LatencyAlertMs:        800,
			StreamTimeoutSec:      15,
			ReconnectRetries:      3,
			IPWhitelist:           []string{},
			IPBlacklist:           []string{},
			AllowedUserAgents:     []string{},
			DefaultMaxConnections: 2,
			DetailedAccessLogging: true,
		},
		EPGCatalog: EPGCatalogSettings{
			SyncIntervalHours:    12,
			AutoHideOfflineAfter: 3,
			DeduplicateChannels:  false,
			CategoryNamingRule:   "none",
			CacheTTLHours:        24,
		},
		Notifications: NotificationSettings{
			Enabled:              false,
			AlertOnProviderDown:  true,
			AlertOnEPGFail:       true,
			AlertOnPeakThreshold: 80,
			APIKeys:              []APIKeyItem{},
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
	if s.Appearance.Timezone == "" {
		s.Appearance.Timezone = d.Appearance.Timezone
	}
	if s.ProxyNetwork.MonitorIntervalMin <= 0 {
		s.ProxyNetwork.MonitorIntervalMin = d.ProxyNetwork.MonitorIntervalMin
	}
	if s.ProxyNetwork.LatencyAlertMs <= 0 {
		s.ProxyNetwork.LatencyAlertMs = d.ProxyNetwork.LatencyAlertMs
	}
	if s.ProxyNetwork.StreamTimeoutSec <= 0 {
		s.ProxyNetwork.StreamTimeoutSec = d.ProxyNetwork.StreamTimeoutSec
	}
	if s.ProxyNetwork.ReconnectRetries < 0 {
		s.ProxyNetwork.ReconnectRetries = d.ProxyNetwork.ReconnectRetries
	}
	if s.ProxyNetwork.IPWhitelist == nil {
		s.ProxyNetwork.IPWhitelist = []string{}
	}
	if s.ProxyNetwork.IPBlacklist == nil {
		s.ProxyNetwork.IPBlacklist = []string{}
	}
	if s.ProxyNetwork.AllowedUserAgents == nil {
		s.ProxyNetwork.AllowedUserAgents = []string{}
	}
	if s.ProxyNetwork.DefaultMaxConnections <= 0 {
		s.ProxyNetwork.DefaultMaxConnections = d.ProxyNetwork.DefaultMaxConnections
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
	if s.Notifications.AlertOnPeakThreshold <= 0 {
		s.Notifications.AlertOnPeakThreshold = d.Notifications.AlertOnPeakThreshold
	}
	if s.Notifications.APIKeys == nil {
		s.Notifications.APIKeys = []APIKeyItem{}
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
	normalizeAppSettings(&next, DefaultAppSettings())
	sm.Data = next
	sm.Unlock()
	return sm.Save()
}

// Save writes AppSettings to disk.
func (sm *SettingsManager) Save() error {
	sm.RLock()
	data, err := json.MarshalIndent(sm.Data, "", "  ")
	path := sm.Path
	sm.RUnlock()
	if err != nil || path == "" {
		return err
	}
	return os.WriteFile(path, data, 0600)
}

// CreateAPIKey generates a new API key and persists it.
func (sm *SettingsManager) CreateAPIKey(name string) (APIKeyItem, error) {
	buf := make([]byte, 20)
	_, _ = rand.Read(buf)
	idBuf := make([]byte, 6)
	_, _ = rand.Read(idBuf)

	item := APIKeyItem{
		ID:        hex.EncodeToString(idBuf),
		Name:      name,
		Key:       "iptv_" + hex.EncodeToString(buf),
		CreatedAt: time.Now().UTC().Format(time.RFC3339),
	}

	sm.Lock()
	sm.Data.Notifications.APIKeys = append(sm.Data.Notifications.APIKeys, item)
	sm.Unlock()
	return item, sm.Save()
}

// DeleteAPIKey removes an API key by ID and persists the change.
func (sm *SettingsManager) DeleteAPIKey(id string) error {
	sm.Lock()
	filtered := make([]APIKeyItem, 0, len(sm.Data.Notifications.APIKeys))
	for _, k := range sm.Data.Notifications.APIKeys {
		if k.ID != id {
			filtered = append(filtered, k)
		}
	}
	sm.Data.Notifications.APIKeys = filtered
	sm.Unlock()
	return sm.Save()
}
