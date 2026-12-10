package server

import (
	"testing"
	"time"
)

func TestStreamSessionMetadataHelpers(t *testing.T) {
	// 1. Typed lookup prevents ID collisions between live, movie, and series
	cfg := &Config{}
	cfg.RegisterStreamTarget("100", StreamRoutingTarget{
		StreamType: "live",
		Name:       "FR - GOLD TV 24/7",
		Icon:       "https://example.com/goldtv.png",
	})
	cfg.RegisterStreamTarget("100", StreamRoutingTarget{
		StreamType: "movie",
		Name:       "The Matrix (1999)",
		Icon:       "https://example.com/matrix.jpg",
	})
	cfg.RegisterStreamTarget("100", StreamRoutingTarget{
		StreamType:   "series",
		Name:         "Breaking Bad",
		SeriesName:   "Breaking Bad",
		EpisodeTitle: "S01E04 · Cancer Man",
		Icon:         "https://example.com/bb.jpg",
	})

	liveMeta, ok := cfg.LookupStreamMetadataByType("live", "100.ts")
	if !ok || liveMeta.Name != "FR - GOLD TV 24/7" || liveMeta.Icon != "https://example.com/goldtv.png" {
		t.Fatalf("unexpected live metadata: %+v (ok=%v)", liveMeta, ok)
	}
	movieMeta, ok := cfg.LookupStreamMetadataByType("movie", "100.mp4")
	if !ok || movieMeta.Name != "The Matrix (1999)" || movieMeta.Icon != "https://example.com/matrix.jpg" {
		t.Fatalf("unexpected movie metadata: %+v (ok=%v)", movieMeta, ok)
	}
	seriesMeta, ok := cfg.LookupStreamMetadataByType("series", "100.mkv")
	if !ok || seriesMeta.SeriesName != "Breaking Bad" || seriesMeta.EpisodeTitle != "S01E04 · Cancer Man" || seriesMeta.Icon != "https://example.com/bb.jpg" {
		t.Fatalf("unexpected series metadata: %+v (ok=%v)", seriesMeta, ok)
	}

	// 2. Series episode label formatting
	if got := formatSeriesEpisodeLabel("Breaking Bad", "Cancer Man", "1", "4"); got != "S01E04 · Cancer Man" {
		t.Fatalf("got %q, want %q", got, "S01E04 · Cancer Man")
	}
	if got := formatSeriesEpisodeLabel("Breaking Bad", "Breaking Bad - S01E04 - Cancer Man", "1", "4"); got != "S01E04 - Cancer Man" {
		t.Fatalf("got %q, want %q", got, "S01E04 - Cancer Man")
	}

	// 3. VOD info extraction
	vodResp := map[string]interface{}{
		"info": map[string]interface{}{
			"name":        "Inception",
			"movie_image": "https://example.com/inception.jpg",
		},
	}
	if name, icon := extractVODInfoMetadata(vodResp); name != "Inception" || icon != "https://example.com/inception.jpg" {
		t.Fatalf("extractVODInfoMetadata = (%q, %q)", name, icon)
	}

	// 4. Live EPG title + XMLTV icon fallback
	now := time.Now()
	cfg.epgEnricher = &EPGEnricher{
		channels: map[string]EPGChannel{
			"gold.fr": {ID: "gold.fr", DisplayNames: []string{"Gold TV"}, Icon: "https://example.com/epg-gold.png"},
		},
		channelIndex: map[string]string{},
		programsMap: map[string][]EPGProgram{
			"gold.fr": {
				{Title: "Les Schtroumpfs", Start: now.Add(-15 * time.Minute), End: now.Add(45 * time.Minute)},
			},
		},
	}
	epgTitle, epgIcon := cfg.resolveLiveSessionEPG("622475.ts", StreamRoutingTarget{
		StreamType:   "live",
		Name:         "FR - GOLD TV 24/7",
		EPGChannelID: "gold.fr",
	})
	if epgTitle != "Les Schtroumpfs" || epgIcon != "https://example.com/epg-gold.png" {
		t.Fatalf("resolveLiveSessionEPG = (%q, %q)", epgTitle, epgIcon)
	}
}
