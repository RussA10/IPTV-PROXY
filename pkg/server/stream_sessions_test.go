package server

import (
	"encoding/json"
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

func TestSeriesInfoExtractionAndPersistence(t *testing.T) {
	// 1. Large numeric episode ID (>= 1,000,000 like 1517303) must NOT become scientific notation "1.517303e+06"
	rawJSON := []byte(`{
		"seasons": [
			{"season_number": 1, "cover": "https://example.com/season1.jpg"}
		],
		"info": {
			"name": "Severance",
			"cover": "",
			"backdrop_path": ["https://example.com/severance-backdrop.jpg"]
		},
		"episodes": {
			"1": [
				{
					"id": 1517303,
					"episode_num": 1,
					"title": "Severance - S01E01 - Good News About Hell",
					"season": 1,
					"info": {"movie_image": "https://example.com/ep1.jpg"}
				}
			]
		}
	}`)
	var parsed map[string]interface{}
	if err := unmarshalJSONUseNumber(rawJSON, &parsed); err != nil {
		t.Fatalf("unmarshalJSONUseNumber failed: %v", err)
	}
	targets := extractSeriesInfoTargets(parsed, 0, "", "")
	ep, ok := targets["1517303"]
	if !ok {
		t.Fatalf("expected episode key 1517303, got keys: %+v", targets)
	}
	if ep.SeriesName != "Severance" || ep.EpisodeTitle != "S01E01 - Good News About Hell" || ep.Icon != "https://example.com/severance-backdrop.jpg" {
		t.Fatalf("unexpected episode target: %+v", ep)
	}
	if ep.StreamType != "series_episode" {
		t.Fatalf("expected StreamType series_episode, got %q", ep.StreamType)
	}

	// Also verify float64 directly (e.g. if caller decoded without UseNumber)
	var floatParsed map[string]interface{}
	if err := json.Unmarshal(rawJSON, &floatParsed); err != nil {
		t.Fatalf("json.Unmarshal failed: %v", err)
	}
	floatTargets := extractSeriesInfoTargets(floatParsed, 0, "", "")
	if _, ok := floatTargets["1517303"]; !ok {
		t.Fatalf("expected float64 episode key 1517303, got keys: %+v", floatTargets)
	}

	// 2. Episodes encoded as PHP array-of-arrays + season cover fallback
	arrayJSON := []byte(`{
		"seasons": [{"season_number": 2, "cover_big": "https://example.com/s2-cover.jpg"}],
		"info": {"name": "Dark"},
		"episodes": [
			[
				{"id": "2045678", "episode_num": 3, "season": 2, "title": "Ghosts", "info": []}
			]
		]
	}`)
	var arrayParsed map[string]interface{}
	if err := unmarshalJSONUseNumber(arrayJSON, &arrayParsed); err != nil {
		t.Fatalf("unmarshal arrayJSON failed: %v", err)
	}
	arrayTargets := extractSeriesInfoTargets(arrayParsed, 0, "", "")
	ep2, ok := arrayTargets["2045678"]
	if !ok {
		t.Fatalf("expected episode 2045678 from array episodes, got: %+v", arrayTargets)
	}
	if ep2.SeriesName != "Dark" || ep2.EpisodeTitle != "S02E03 · Ghosts" || ep2.Icon != "https://example.com/s2-cover.jpg" {
		t.Fatalf("unexpected array episode target: %+v", ep2)
	}

	// 3. Persistence across restarts & no collision with series show ID
	tmpDir := t.TempDir()
	cfg1 := &Config{dataDir: tmpDir}
	cfg1.RegisterStreamTarget("1517303", StreamRoutingTarget{
		StreamType: "series",
		Name:       "Unrelated Show With Same ID",
		SeriesName: "Unrelated Show With Same ID",
	})
	cfg1.RegisterStreamTargetsBatch(targets)
	if err := cfg1.saveSeriesMetadataCache(); err != nil {
		t.Fatalf("saveSeriesMetadataCache failed: %v", err)
	}

	cfg2 := &Config{dataDir: tmpDir}
	cfg2.loadSeriesMetadataCache()
	restored, found := cfg2.LookupStreamMetadataByType("series_episode", "1517303.mp4")
	if !found {
		t.Fatalf("expected persisted episode 1517303.mp4 to be restored after restart")
	}
	if restored.SeriesName != "Severance" || restored.EpisodeTitle != "S01E01 - Good News About Hell" || restored.Icon != "https://example.com/severance-backdrop.jpg" {
		t.Fatalf("unexpected restored episode metadata: %+v", restored)
	}
}
