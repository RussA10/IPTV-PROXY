package server

import (
	"path/filepath"
	"testing"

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
