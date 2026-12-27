package server

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/pierre-emmanuelJ/iptv-proxy/pkg/config"
)

func TestIsMusicCategoryName(t *testing.T) {
	tests := []struct {
		name string
		want bool
	}{
		{"AM | CA | MUSIC", true},
		{"EU | FR | MUSIC", true},
		{"EU | UK | MUSIC", true},
		{"AM | USA | MUSIC", true},
		{"VIP | MUSIC CONCERTS", true},
		{"MUSIC", true},
		{"music | 24/7", true},
		{"EU | FR | SPORTS", false},
		{"AM | USA | NEWS", false},
		{"", false},
	}

	for _, tc := range tests {
		if got := IsMusicCategoryName(tc.name); got != tc.want {
			t.Errorf("IsMusicCategoryName(%q) = %v, want %v", tc.name, got, tc.want)
		}
	}
}

func TestVirtualMusicFilterAllowed(t *testing.T) {
	f := &config.Filters{
		Data: config.FilterData{
			AllowedLiveCategories: []string{"EU | FR | GÉNÉRAL", VirtualMusicCategoryName},
		},
	}

	if !f.IsAllowed("live", VirtualMusicCategoryName) {
		t.Fatalf("expected %q to be allowed in live filters", VirtualMusicCategoryName)
	}
	if f.IsAllowed("live", "EU | UK | MUSIC") {
		t.Fatalf("expected unselected upstream category not to be directly allowed")
	}
	if VirtualMusicCategoryID == "" {
		t.Fatalf("expected VirtualMusicCategoryID to be non-empty")
	}
}

func TestIsMusicChannelName(t *testing.T) {
	tests := []struct {
		name string
		want bool
	}{
		{"STINGRAY HITS", true},
		{"CA | Stingray Classica", true},
		{"stingray jazz", true},
		{"US | MC MUSIC 80s", true},
		{"FR | TRACE URBAN", true},
		{"UK | MTV LIVE", true},
		{"UK | NOW 80s", true},
		{"US | VEVO POP", true},
		{"NL | XITE HITS", true},
		{"CA | SXM Hits 1", true},
		{"US - SXM", true},
		{"SiriusXM Chill", true},
		{"Sirius XM Pop2K", true},
		{"SNOW NEWS", false},
		{"CNN HD", false},
		{"RDS", false},
		{"", false},
	}

	for _, tc := range tests {
		if got := IsMusicChannelName(tc.name); got != tc.want {
			t.Errorf("IsMusicChannelName(%q) = %v, want %v", tc.name, got, tc.want)
		}
	}
}

func TestMusicChannelExclusionPersistence(t *testing.T) {
	filtersPath := filepath.Join(t.TempDir(), "filters.json")
	f := config.NewFilters(filtersPath)

	if err := f.ExcludeMusicChannel("1124992"); err != nil {
		t.Fatalf("ExcludeMusicChannel failed: %v", err)
	}
	if err := f.ExcludeMusicChannel("1124992"); err != nil {
		t.Fatalf("duplicate ExcludeMusicChannel failed: %v", err)
	}
	if !f.IsMusicChannelExcluded("1124992") {
		t.Fatalf("expected 1124992 to be excluded")
	}
	if f.IsMusicChannelExcluded("999999") {
		t.Fatalf("did not expect 999999 to be excluded")
	}

	// Saving category filters with nil ExcludedMusicChannels must preserve existing exclusions.
	if err := f.Save(config.FilterData{AllowedLiveCategories: []string{"MUSIC"}}); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	reloaded := config.NewFilters(filtersPath)
	if !reloaded.IsMusicChannelExcluded("1124992") {
		t.Fatalf("expected 1124992 exclusion to persist across reload and category filter save")
	}
	if len(reloaded.GetExcludedMusicChannels()) != 1 {
		t.Fatalf("expected 1 excluded music channel, got %d", len(reloaded.GetExcludedMusicChannels()))
	}
}

func TestParseM3UMusicChannelsAndPersistence(t *testing.T) {
	m3uContent := `#EXTM3U
#EXTINF:-1 tvg-id="chill.radio" tvg-logo="https://example.com/chill.png",Chillout Radio
https://stream.example.com/chill/playlist.m3u8
#EXTINF:-1 tvg-name="Jazz FM",Jazz FM
http://stream.example.com/jazz.m3u8
`
	parsed := parseM3UMusicChannels(m3uContent)
	if len(parsed) != 2 {
		t.Fatalf("expected 2 parsed channels, got %d", len(parsed))
	}
	if parsed[0].Name != "Chillout Radio" || parsed[0].EPGID != "chill.radio" || parsed[0].Logo != "https://example.com/chill.png" {
		t.Fatalf("unexpected first channel: %+v", parsed[0])
	}
	if parsed[1].Name != "Jazz FM" || parsed[1].URL != "http://stream.example.com/jazz.m3u8" {
		t.Fatalf("unexpected second channel: %+v", parsed[1])
	}

	filtersPath := filepath.Join(t.TempDir(), "filters.json")
	f := config.NewFilters(filtersPath)
	added, total, err := f.AddCustomMusicChannels(parsed)
	if err != nil || added != 2 || total != 2 {
		t.Fatalf("AddCustomMusicChannels = (%d, %d, %v), want (2, 2, nil)", added, total, err)
	}

	// Re-adding the same URLs should deduplicate.
	added2, total2, err := f.AddCustomMusicChannels(parsed)
	if err != nil || added2 != 0 || total2 != 2 {
		t.Fatalf("duplicate AddCustomMusicChannels = (%d, %d, %v), want (0, 2, nil)", added2, total2, err)
	}

	// Saving category filters must preserve CustomMusicChannels.
	if err := f.Save(config.FilterData{AllowedLiveCategories: []string{"MUSIC"}}); err != nil {
		t.Fatalf("Save failed: %v", err)
	}
	reloaded := config.NewFilters(filtersPath)
	got := reloaded.GetCustomMusicChannels()
	if len(got) != 2 {
		t.Fatalf("expected 2 persisted custom music channels, got %d", len(got))
	}
	if _, ok := reloaded.GetCustomMusicChannelByID(got[0].ID); !ok {
		t.Fatalf("expected GetCustomMusicChannelByID(%q) to succeed", got[0].ID)
	}
	if removed, err := reloaded.RemoveCustomMusicChannel(got[0].ID); err != nil || !removed {
		t.Fatalf("RemoveCustomMusicChannel = (%v, %v), want (true, nil)", removed, err)
	}
	if len(reloaded.GetCustomMusicChannels()) != 1 {
		t.Fatalf("expected 1 remaining custom music channel, got %d", len(reloaded.GetCustomMusicChannels()))
	}
}

func TestBuildInternetMusicLiveStreams(t *testing.T) {
	filtersPath := filepath.Join(t.TempDir(), "filters.json")
	f := config.NewFilters(filtersPath)
	_, _, err := f.AddCustomMusicChannels([]config.CustomMusicChannel{
		{Name: "9XM (1080p)", URL: "https://example.com/9xm.m3u8"},
		{Name: "4 Fun TV", URL: "https://example.com/4fun.m3u8"},
	})
	if err != nil {
		t.Fatalf("AddCustomMusicChannels failed: %v", err)
	}

	cfg := &Config{
		ProxyConfig: &config.ProxyConfig{
			Filters: f,
		},
	}

	list, targets := cfg.buildInternetMusicLiveStreams()
	if len(list) != 2 {
		t.Fatalf("expected 2 internet music streams, got %d", len(list))
	}
	if list[0]["name"] != "4 Fun TV" || list[0]["category_id"] != VirtualInternetMusicCategoryID {
		t.Fatalf("unexpected first stream: %+v", list[0])
	}
	if len(targets) != 2 {
		t.Fatalf("expected 2 stream routing targets, got %d", len(targets))
	}
	for _, tgt := range targets {
		if tgt.CategoryGroup != VirtualInternetMusicCategoryName {
			t.Fatalf("expected target CategoryGroup %q, got %q", VirtualInternetMusicCategoryName, tgt.CategoryGroup)
		}
	}
}

func TestCleanCustomMusicChannelName(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		{"9X Jalwa (1080p)", "9X Jalwa"},
		{"30A Music (720p)", "30A Music"},
		{"4 Fun TV (288p) [Not 24/7]", "4 Fun TV [Not 24/7]"},
		{"MTV Hits (720p) (Geo-blocked)", "MTV Hits"},
		{"Chillout Radio", "Chillout Radio"},
		{"(1080p)", "(1080p)"},
	}
	for _, tc := range tests {
		if got := config.CleanCustomMusicChannelName(tc.in); got != tc.want {
			t.Errorf("CleanCustomMusicChannelName(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}

	m3u := "#EXTM3U\n#EXTINF:-1,9XM (1080p)\nhttps://example.com/9xm.m3u8\n"
	parsed := parseM3UMusicChannels(m3u)
	if len(parsed) != 1 || parsed[0].Name != "9XM" {
		t.Fatalf("expected parsed channel name %q, got %+v", "9XM", parsed)
	}
}

func TestMusicInternetFallbackPrograms(t *testing.T) {
	now := time.Date(2026, 12, 27, 23, 35, 0, 0, time.UTC)
	blocks := BuildChannelNameFallbackPrograms("X 102.7 FM", now, "Music Internet (Auto)")
	if len(blocks) != 84 {
		t.Fatalf("expected 84 two-hour blocks (7 days), got %d", len(blocks))
	}
	if blocks[0].Title != "X 102.7 FM" || blocks[0].Description != "X 102.7 FM" {
		t.Fatalf("unexpected first block: %+v", blocks[0])
	}
	if blocks[0].End.Sub(blocks[0].Start) != 2*time.Hour {
		t.Fatalf("expected 2h block duration, got %v", blocks[0].End.Sub(blocks[0].Start))
	}

	tmpDir := t.TempDir()
	e := NewEPGEnricher(filepath.Join(tmpDir, "epg_sources.json"), filepath.Join(tmpDir, "epg_mappings.json"))
	e.SetMusicInternetMatcher(func(channelName, epgID string) bool {
		return channelName == "X 102.7 FM"
	})

	got := e.LookupProgrammes("X 102.7 FM", "X1027FM.us@SD")
	if len(got) != 84 || got[0].Title != "X 102.7 FM" || got[0].Description != "X 102.7 FM" {
		t.Fatalf("expected fallback 2h blocks for Music Internet channel, got len=%d", len(got))
	}

	if other := e.LookupProgrammes("Random Channel", "Random.us@SD"); len(other) != 0 {
		t.Fatalf("expected no fallback for unrelated channel, got %d programmes", len(other))
	}
}
