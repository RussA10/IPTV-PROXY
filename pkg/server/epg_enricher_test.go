package server

import (
	"bytes"
	"compress/gzip"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

func TestParseXMLTVTimestampFast(t *testing.T) {
	ts1, err := parseXMLTVTimestamp("20261209170000 -0500")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want1 := time.Date(2026, 12, 9, 22, 0, 0, 0, time.UTC)
	if !ts1.Equal(want1) {
		t.Fatalf("got %v, want %v", ts1, want1)
	}

	ts2, err := parseXMLTVTimestamp("20261209170000+0200")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want2 := time.Date(2026, 12, 9, 15, 0, 0, 0, time.UTC)
	if !ts2.Equal(want2) {
		t.Fatalf("got %v, want %v", ts2, want2)
	}

	if _, err := parseXMLTVTimestamp("bad"); err == nil {
		t.Fatalf("expected error for invalid timestamp")
	}
}

func TestParseXMLTVStreamDedupAndWindowSkip(t *testing.T) {
	xmlData := `<?xml version="1.0" encoding="UTF-8"?>
<tv>
  <channel id="TSN1.ca2">
    <display-name lang="en">TSN 1</display-name>
    <icon src="https://example.com/tsn1.png"/>
  </channel>
  <channel id="DUP.ca2">
    <display-name lang="en">Duplicate Channel</display-name>
  </channel>
  <programme start="20261209170000 +0000" stop="20261209180000 +0000" channel="TSN1.ca2">
    <title>SportsCentre</title>
    <desc>Sports highlights.</desc>
  </programme>
  <programme start="20261220170000 +0000" stop="20261220180000 +0000" channel="TSN1.ca2">
    <title>Far Future Show</title>
  </programme>
  <programme start="20261209170000 +0000" stop="20261209180000 +0000" channel="DUP.ca2">
    <title>Skipped Duplicate Show</title>
  </programme>
</tv>`

	winStart := time.Date(2026, 12, 9, 12, 0, 0, 0, time.UTC)
	winEnd := time.Date(2026, 12, 11, 0, 0, 0, 0, time.UTC)
	skip := map[string]bool{"DUP.ca2": true}
	pMap := map[string][]EPGProgram{}
	cMap := map[string]EPGChannel{}
	idxMap := map[string]string{}

	cCount, pCount, skipped, err := parseXMLTVStream(
		strings.NewReader(xmlData), winStart, winEnd,
		"CA2", "https://example.com/ca2.xml.gz", skip,
		pMap, cMap, idxMap,
	)
	if err != nil {
		t.Fatalf("parseXMLTVStream failed: %v", err)
	}
	if cCount != 1 || pCount != 1 || skipped != 1 {
		t.Fatalf("got cCount=%d pCount=%d skipped=%d, want 1, 1, 1", cCount, pCount, skipped)
	}
	if len(pMap) != 1 {
		t.Fatalf("expected single canonical key in pMap (no normID slice duplicate), got %d keys", len(pMap))
	}
	if pMap["TSN1.ca2"][0].Title != "SportsCentre" || pMap["TSN1.ca2"][0].SourceName != "CA2" {
		t.Fatalf("unexpected programme: %+v", pMap["TSN1.ca2"][0])
	}
	if idxMap[NormalizeEPGChannelKey("TSN 1")] != "TSN1.ca2" {
		t.Fatalf("normalized display name index missing: %+v", idxMap)
	}
}

func TestParseLiveEventFromChannelName(t *testing.T) {
	etLoc := resolveEventLocation("ET")
	now := time.Date(2026, time.December, 11, 14, 50, 0, 0, etLoc)

	cases := []struct {
		name      string
		wantTitle string
		wantHour  int
		wantMin   int
		wantDurH  int
	}{
		{"VIP - EN : FURY VS JOSHUA DEC 11 – 6:00 PM ET / 11:00", "FURY VS JOSHUA", 18, 0, 4},
		{"VIP - EN : ARES 46 DEC 11 – 1:30 PM ET / 6:00 PM UK", "ARES 46", 13, 30, 4},
		{"VIP - EN : BKFC 97 HENRY @ COLLARD DEC 11 – 7:00 PM ET / 12:00 AM UK (DEC 12)", "BKFC 97 HENRY @ COLLARD", 19, 0, 4},
		{"US - NBA GAME 01 : SAN ANTONIO SPURS @ BOSTON CELTICS DEC 11 – 8:00 PM ET / DEC 12 – 1:00 AM UK", "SAN ANTONIO SPURS @ BOSTON CELTICS", 20, 0, 3},
	}

	for _, tc := range cases {
		progs := ParseLiveEventFromChannelName(tc.name, now)
		if len(progs) == 0 {
			t.Fatalf("%q: expected programmes, got none", tc.name)
		}
		mainProg := progs[len(progs)-1]
		if mainProg.Title != tc.wantTitle {
			t.Fatalf("%q: got title %q, want %q", tc.name, mainProg.Title, tc.wantTitle)
		}
		startET := mainProg.Start.In(etLoc)
		if startET.Month() != time.December || startET.Day() != 11 || startET.Hour() != tc.wantHour || startET.Minute() != tc.wantMin {
			t.Fatalf("%q: got start %v, want Dec 11 %02d:%02d ET", tc.name, startET, tc.wantHour, tc.wantMin)
		}
		if gotDur := int(mainProg.End.Sub(mainProg.Start).Hours()); gotDur != tc.wantDurH {
			t.Fatalf("%q: got duration %dh, want %dh", tc.name, gotDur, tc.wantDurH)
		}
	}

	if normal := ParseLiveEventFromChannelName("CA | RDS HD", now); len(normal) != 0 {
		t.Fatalf("expected normal channel to return nil, got %+v", normal)
	}
}

func TestNormalizeEPGChannelKeyAndFallbackMatching(t *testing.T) {
	normCases := []struct {
		in   string
		want string
	}{
		{"UK - BBC ONE HD", "bbcone"},
		{"NL - COMEDY CENTRAL FHD", "comedycentral"},
		{"SE - TV10 8K", "tv10"},
		{"ALB - NATIONAL GEOGRAPHIC HD", "nationalgeographic"},
		{"LAT - TUDN HD", "tudn"},
		{"TSN1.ca2", "tsn1"},
		{"comedycentral.nl", "comedycentral"},
		{"Pluto.tv", "plutotv"},
		{"VIP - EN : TSN 1 FHD", "tsn1"},
	}

	for _, tc := range normCases {
		if got := NormalizeEPGChannelKey(tc.in); got != tc.want {
			t.Fatalf("NormalizeEPGChannelKey(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}

	index := map[string]string{
		"univision14":           "Univision14.us2",
		"bbcone":                "BBC.One.uk1",
		"comedycentral":         "ComedyCentral.nl",
		"univision45newyork":    "Univision45NY.us",
		"pink film":             "PinkFilm.rs",
	}

	if got := matchChannelIndex(index, "", NormalizeEPGChannelKey("US - UNIVISION 14 HD [SAN FRANCISCO]"), fallbackNormChannelName("US - UNIVISION 14 HD [SAN FRANCISCO]", NormalizeEPGChannelKey("US - UNIVISION 14 HD [SAN FRANCISCO]")), ""); got != "Univision14.us2" {
		t.Fatalf("expected fallback bracket strip to match Univision14.us2, got %q", got)
	}
	if got := matchChannelIndex(index, "", NormalizeEPGChannelKey("UK - BBC ONE HD"), "", ""); got != "BBC.One.uk1" {
		t.Fatalf("expected UK - BBC ONE HD to match BBC.One.uk1, got %q", got)
	}
	if got := matchChannelIndex(index, "comedycentral.nl", NormalizeEPGChannelKey("NL - COMEDY CENTRAL HEVC"), "", ""); got != "ComedyCentral.nl" {
		t.Fatalf("expected comedycentral.nl to match ComedyCentral.nl, got %q", got)
	}
	if got := matchChannelIndex(index, "Pink Film", "", "", ""); got != "PinkFilm.rs" {
		t.Fatalf("expected case-insensitive origEPGID Pink Film to match PinkFilm.rs, got %q", got)
	}

	// Callsign extraction & -DT suffix indexing
	xmlLocals := `<?xml version="1.0" encoding="UTF-8"?>
<tv>
  <channel id="KSTP-DT.us_locals1"><display-name lang="en">KSTP-DT</display-name></channel>
  <channel id="KDTV-CD.us_locals1"><display-name lang="en">KDTV-CD</display-name></channel>
  <channel id="KDTV-DT.us_locals1"><display-name lang="en">KDTV-DT</display-name></channel>
  <programme start="20261209170000 +0000" stop="20261209180000 +0000" channel="KSTP-DT.us_locals1"><title>Local News</title></programme>
  <programme start="20261209170000 +0000" stop="20261209180000 +0000" channel="KDTV-CD.us_locals1"><title>CD Feed</title></programme>
  <programme start="20261209170000 +0000" stop="20261209180000 +0000" channel="KDTV-DT.us_locals1"><title>Univision 14 News</title></programme>
</tv>`
	winStart := time.Date(2026, 12, 9, 12, 0, 0, 0, time.UTC)
	winEnd := time.Date(2026, 12, 11, 0, 0, 0, 0, time.UTC)
	pMap, cMap, idxMap := map[string][]EPGProgram{}, map[string]EPGChannel{}, map[string]string{}
	if _, _, _, err := parseXMLTVStream(strings.NewReader(xmlLocals), winStart, winEnd, "US_LOCALS1", "https://example.com/locals.xml.gz", nil, pMap, cMap, idxMap); err != nil {
		t.Fatalf("parseXMLTVStream locals failed: %v", err)
	}
	if got := matchChannelIndex(idxMap, "ABC ST PAUL MN KSTP", NormalizeEPGChannelKey("US - ABC 05 MINNEAPOLIS MN (KSTP) HD"), "", extractBroadcastCallsignKey("US - ABC 05 MINNEAPOLIS MN (KSTP) HD", "ABC ST PAUL MN KSTP")); got != "KSTP-DT.us_locals1" {
		t.Fatalf("expected KSTP callsign match to KSTP-DT.us_locals1, got %q", got)
	}
	if got := matchChannelIndex(idxMap, "univision14kdtv.us", NormalizeEPGChannelKey("US - UNIVISION 14 HD [SAN FRANCISCO]"), "", extractBroadcastCallsignKey("US - UNIVISION 14 HD [SAN FRANCISCO]", "univision14kdtv.us")); got != "KDTV-DT.us_locals1" {
		t.Fatalf("expected univision14kdtv.us to prefer KDTV-DT.us_locals1, got %q", got)
	}

	// Live event with "/" inside the matchup title before the date/time
	etLoc := resolveEventLocation("ET")
	now := time.Date(2026, time.December, 11, 23, 20, 0, 0, etLoc)
	espnProgs := ParseLiveEventFromChannelName("US - ESPN+ 441 : NCAA WOMEN'S BASKETBALL – CLEM @ WAKE / PITT @ GT DEC 13 – 2:00 PM ET / 7:00 PM UK", now)
	if len(espnProgs) == 0 {
		t.Fatalf("expected ESPN+ multi-game title with slash to parse into programmes")
	}
	mainEvt := espnProgs[len(espnProgs)-1]
	if mainEvt.Title != "NCAA WOMEN'S BASKETBALL – CLEM @ WAKE / PITT @ GT" {
		t.Fatalf("unexpected parsed title: %q", mainEvt.Title)
	}

	// Event ~39h in the future must still have an Upcoming programme covering "now"
	lateNow := time.Date(2026, time.December, 11, 23, 58, 0, 0, etLoc)
	futureProgs := ParseLiveEventFromChannelName("US - ESPN+ 487 : E TEXAS A&M @ LOUISIANA TECH DEC 13 – 3:01 PM ET / 8:01 PM UK", lateNow)
	if len(futureProgs) != 2 {
		t.Fatalf("expected 2 programmes (Upcoming + Event), got %d", len(futureProgs))
	}
	upcoming := futureProgs[0]
	if upcoming.Start.After(lateNow) || !upcoming.End.After(lateNow) {
		t.Fatalf("expected Upcoming programme [%v, %v] to cover now (%v)", upcoming.Start, upcoming.End, lateNow)
	}
	if !strings.Contains(upcoming.Title, "Dec 13") {
		t.Fatalf("expected Upcoming title to include date Dec 13, got %q", upcoming.Title)
	}

	// Regression cases from epg_missing_channels_NEW3.json
	callsignCases := []struct {
		name      string
		origEPGID string
		want      string
	}{
		{"US - CW 09 CHICAGO (WGN-TV) HD", "", "wgn"},
		{"US - ABC 29 LAKE CHARLES  (KVHP DT) HD", "", "kvhp"},
		{"US - MYTV 17 MISSOULA (KTMF-DT2) HD", "", "ktmf"},
		{"US - CW 31 BURLINGTON (WNNE/WPTZ) HD", "", "wnne"},
		{"US - WPIX 11 New York HD", "", "wpix"},
		{"US - ABC 13 HOUSTON HD ◉", "abc13ktrktv.us", "ktrk"},
		{"US - KIDS TV HD", "", ""},
	}
	for _, tc := range callsignCases {
		if got := extractBroadcastCallsignKey(tc.name, tc.origEPGID); got != tc.want {
			t.Fatalf("extractBroadcastCallsignKey(%q, %q) = %q, want %q", tc.name, tc.origEPGID, got, tc.want)
		}
	}

	if NormalizeEPGChannelKey("CA - CHEK TV HD") != "chek" || NormalizeEPGChannelKey("CHEK VANCOUVER.ca") != "chek" {
		t.Fatalf("expected CHEK TV and CHEK VANCOUVER.ca to normalize to chek")
	}

	dec13Now := time.Date(2026, time.December, 13, 12, 17, 0, 0, etLoc)
	if progs := ParseLiveEventFromChannelName("CA - CBC PPV 25 : PWHL ON CBC: OTTAWA CHARGE AT MONTRÉAL VICTOIRE DEC 26 – 02:00 PM ET / 07:00 PM UK", dec13Now); len(progs) != 2 {
		t.Fatalf("expected multi-day future event DEC 26 to parse into Upcoming + Event, got %d", len(progs))
	}
	if progs := ParseLiveEventFromChannelName("AR - OLYMPIQUE LYONNAIS VS OLYMPIQUE MARSEILLE 20:45 FR", dec13Now); len(progs) == 0 {
		t.Fatalf("expected 20:45 FR event to parse")
	}
}

func TestPruneUnusedPrograms(t *testing.T) {
	e := &EPGEnricher{
		customMappings: map[string]string{"101": "mapped.id"},
		channels: map[string]EPGChannel{
			"used.id":   {ID: "used.id", DisplayNames: []string{"Used Channel"}},
			"mapped.id": {ID: "mapped.id", DisplayNames: []string{"Mapped Channel"}},
			"unused.id": {ID: "unused.id", DisplayNames: []string{"Unused Channel"}},
		},
		channelIndex: map[string]string{
			"used.id":       "used.id",
			"usedchannel":   "used.id",
			"mapped.id":     "mapped.id",
			"unused.id":     "unused.id",
			"unusedchannel": "unused.id",
		},
		programsMap: map[string][]EPGProgram{
			"used.id":   {{Title: "Used Show"}},
			"mapped.id": {{Title: "Mapped Show"}},
			"unused.id": {{Title: "Unused Show"}},
		},
		categoryPrograms: map[string]map[string][]EPGProgram{},
		categoryIndexes:  map[string]map[string]string{},
		sourcePrograms:   map[string]map[string][]EPGProgram{},
		sourceIndexes:    map[string]map[string]string{},
	}
	e.SetActiveTargetsProvider(func() []StreamRoutingTarget {
		return []StreamRoutingTarget{
			{VirtualID: "100", OriginalID: "100", StreamType: "live", Name: "Used Channel", EPGChannelID: "used.id"},
			{VirtualID: "101", OriginalID: "101", StreamType: "live", Name: "Custom Channel"},
		}
	})

	e.PruneUnusedPrograms()

	if len(e.programsMap["used.id"]) != 1 {
		t.Fatalf("expected used.id programs to be kept")
	}
	if len(e.programsMap["mapped.id"]) != 1 {
		t.Fatalf("expected mapped.id programs to be kept")
	}
	if _, exists := e.programsMap["unused.id"]; exists {
		t.Fatalf("expected unused.id programs to be pruned")
	}
	if len(e.channels) != 3 {
		t.Fatalf("expected channel metadata index to remain intact (3 channels), got %d", len(e.channels))
	}
}

func TestChannelOffsetAndXMLTV(t *testing.T) {
	tmpDir := t.TempDir()
	offsetsPath := filepath.Join(tmpDir, "epg_offsets.json")

	start := time.Date(2026, 12, 13, 19, 0, 0, 0, time.UTC)
	end := time.Date(2026, 12, 13, 20, 0, 0, 0, time.UTC)

	e := &EPGEnricher{
		mappingOffsetsPath: offsetsPath,
		customOffsets:      make(map[string]int),
		channelIndex:       map[string]string{"bblack.id": "bblack.id"},
		programsMap: map[string][]EPGProgram{
			"bblack.id": {{Title: "Playlist Week-end", Start: start, End: end}},
		},
		categoryPrograms: map[string]map[string][]EPGProgram{},
		categoryIndexes:  map[string]map[string]string{},
		sourcePrograms:   map[string]map[string][]EPGProgram{},
		sourceIndexes:    map[string]map[string]string{},
	}

	e.SetChannelOffset("3", -30)
	if got := e.GetChannelOffsetForIDs("3", "3", "BBLACK CARRABEAN"); got != -30 {
		t.Fatalf("expected offset -30, got %d", got)
	}

	// Reload from disk to verify persistence
	eReloaded := &EPGEnricher{mappingOffsetsPath: offsetsPath, customOffsets: make(map[string]int)}
	eReloaded.loadCustomOffsets()
	if got := eReloaded.GetChannelOffsetForIDs("3", "3", "BBLACK CARRABEAN"); got != -30 {
		t.Fatalf("expected persisted offset -30 after reload, got %d", got)
	}

	xmlBytes := e.EnrichXMLTV(nil, []StreamRoutingTarget{
		{VirtualID: "3", OriginalID: "3", StreamType: "live", Name: "BBLACK CARRABEAN", EPGChannelID: "bblack.id"},
	})
	xmlStr := string(xmlBytes)
	if !strings.Contains(xmlStr, `start="20261213183000 +0000"`) || !strings.Contains(xmlStr, `stop="20261213193000 +0000"`) {
		t.Fatalf("expected XMLTV programme times to be shifted by -30m, got:\n%s", xmlStr)
	}
	// Original stored slice must remain unmutated
	if !e.programsMap["bblack.id"][0].Start.Equal(start) {
		t.Fatalf("expected underlying programsMap slice to remain unmutated")
	}
}

func TestSearchProgrammes(t *testing.T) {
	winStart := time.Date(2026, 12, 14, 8, 0, 0, 0, time.UTC)
	winEnd := winStart.Add(3 * time.Hour)

	e := &EPGEnricher{
		sources: []EPGSourceItem{
			{ID: "src1", Name: "USA List", URL: "https://example.com/unitedstates.xml.gz", Enabled: true},
		},
		sourceChannels: map[string][]EPGChannel{
			"src1": {
				{ID: "NECN.us", DisplayNames: []string{"NECN New England Cable News"}},
				{ID: "Other.us", DisplayNames: []string{"Other News"}},
			},
		},
		sourcePrograms: map[string]map[string][]EPGProgram{
			"src1": {
				"NECN.us": {
					{
						Title:       "Morning News",
						Description: "Live, your news all morning on spectrum.",
						Start:       winStart.Add(30 * time.Minute),
						End:         winStart.Add(90 * time.Minute),
					},
				},
				"Other.us": {
					{
						Title:       "Late Show",
						Description: "Comedy tonight.",
						Start:       winStart.Add(4 * time.Hour),
						End:         winStart.Add(5 * time.Hour),
					},
				},
			},
		},
		sourceIndexes: map[string]map[string]string{},
	}

	res1 := e.SearchProgrammes("News Morning", winStart, winEnd)
	if len(res1) != 1 || res1[0].ID != "NECN.us" {
		t.Fatalf("expected NECN.us for 'News Morning', got %+v", res1)
	}

	res2 := e.SearchProgrammes("Live, your news all morning on spectrum", winStart, winEnd)
	if len(res2) != 1 || res2[0].ID != "NECN.us" {
		t.Fatalf("expected NECN.us for full description query, got %+v", res2)
	}

	res3 := e.SearchProgrammes("Comedy", winStart, winEnd)
	if len(res3) != 0 {
		t.Fatalf("expected 0 results outside 3h window, got %+v", res3)
	}
}

func TestSearchProgrammesPrunedGzipCache(t *testing.T) {
	tmpDir := t.TempDir()
	cacheDir := filepath.Join(tmpDir, "epg_cache")
	if err := os.MkdirAll(cacheDir, 0755); err != nil {
		t.Fatal(err)
	}

	now := time.Now().UTC().Truncate(time.Hour)
	startStr := now.Add(-30 * time.Minute).Format("20060102150405 -0700")
	stopStr := now.Add(90 * time.Minute).Format("20060102150405 -0700")
	xmlPayload := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<tv>
  <channel id="ACC.Digital.Network.us2">
    <display-name>ACC Digital Network</display-name>
  </channel>
  <programme start="%s" stop="%s" channel="ACC.Digital.Network.us2">
    <title>2022 Women's Lacrosse Championship -- Boston College vs. North Carolina</title>
  </programme>
</tv>`, startStr, stopStr)

	src := EPGSourceItem{
		ID:      "src_us2",
		Name:    "us United States",
		URL:     "https://example.com/epg_ripper_US2.xml.gz",
		Enabled: true,
	}
	e := &EPGEnricher{
		cacheDir: cacheDir,
		sources:  []EPGSourceItem{src},
		sourceChannels: map[string][]EPGChannel{
			src.ID: {{ID: "ACC.Digital.Network.us2", DisplayNames: []string{"ACC Digital Network"}}},
		},
		sourcePrograms:       map[string]map[string][]EPGProgram{},
		sourceIndexes:        map[string]map[string]string{},
		programsMap:          map[string][]EPGProgram{},
		categoryPrograms:     map[string]map[string][]EPGProgram{},
		customMappings:       map[string]string{"71501": "ACC.Digital.Network.us2"},
		customMappingSources: map[string]string{"71501": src.ID},
		programsPruned:       true,
	}

	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	if _, err := gz.Write([]byte(xmlPayload)); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(e.cacheFilePath(src.ID), buf.Bytes(), 0644); err != nil {
		t.Fatal(err)
	}

	results := e.SearchProgrammes("women", now, now.Add(3*time.Hour))
	if len(results) != 1 || results[0].ID != "ACC.Digital.Network.us2" {
		t.Fatalf("expected ACC.Digital.Network.us2 from pruned gzip cache, got %+v", results)
	}

	e.EnsureMappedProgramsLoaded()
	if len(e.sourcePrograms[src.ID]["ACC.Digital.Network.us2"]) != 1 {
		t.Fatalf("expected EnsureMappedProgramsLoaded to load gzipped programme into sourcePrograms")
	}
}

func TestPrunedChannelOptionsAndLookupKeepPreview(t *testing.T) {
	now := time.Now().UTC()
	src := EPGSourceItem{
		ID:      "src_usa",
		Name:    "USA List",
		URL:     "https://example.com/unitedstates.xml.gz",
		Enabled: true,
	}
	e := &EPGEnricher{
		sources: []EPGSourceItem{src},
		channels: map[string]EPGChannel{
			"used.us":  {ID: "used.us", DisplayNames: []string{"Used US"}},
			"FXMHD.us": {ID: "FXMHD.us", DisplayNames: []string{"FXMHD.us"}},
		},
		channelIndex: map[string]string{
			"used.us":  "used.us",
			"fxmhd.us": "FXMHD.us",
		},
		programsMap: map[string][]EPGProgram{
			"used.us": {
				{Title: "Used Show", Start: now.Add(-15 * time.Minute), End: now.Add(45 * time.Minute)},
			},
			"FXMHD.us": {
				{Title: "Can-Can", Description: "Musical comedy", Start: now.Add(-25 * time.Minute), End: now.Add(110 * time.Minute)},
				{Title: "Next Movie", Description: "Drama", Start: now.Add(110 * time.Minute), End: now.Add(230 * time.Minute)},
			},
		},
		categoryPrograms: map[string]map[string][]EPGProgram{},
		categoryIndexes:  map[string]map[string]string{},
		sourceChannels: map[string][]EPGChannel{
			src.ID: {
				{ID: "used.us", DisplayNames: []string{"Used US"}},
				{ID: "FXMHD.us", DisplayNames: []string{"FXMHD.us"}},
			},
		},
		sourcePrograms: map[string]map[string][]EPGProgram{
			src.ID: {
				"used.us": {
					{Title: "Used Show", Start: now.Add(-15 * time.Minute), End: now.Add(45 * time.Minute)},
				},
				"FXMHD.us": {
					{Title: "Can-Can", Description: "Musical comedy", Start: now.Add(-25 * time.Minute), End: now.Add(110 * time.Minute)},
					{Title: "Next Movie", Description: "Drama", Start: now.Add(110 * time.Minute), End: now.Add(230 * time.Minute)},
				},
			},
		},
		sourceIndexes: map[string]map[string]string{
			src.ID: {"used.us": "used.us", "fxmhd.us": "FXMHD.us"},
		},
	}
	e.SetActiveTargetsProvider(func() []StreamRoutingTarget {
		return []StreamRoutingTarget{
			{VirtualID: "1", OriginalID: "1", StreamType: "live", Name: "Used US", EPGChannelID: "used.us"},
		}
	})

	e.PruneUnusedPrograms()

	if _, exists := e.sourcePrograms[src.ID]["FXMHD.us"]; exists {
		t.Fatalf("expected full FXMHD.us schedule to be pruned from sourcePrograms")
	}

	opts := e.GetEPGChannelOptions(now)
	var fxmOpt *EPGChannelOption
	for i := range opts {
		if opts[i].ID == "FXMHD.us" {
			fxmOpt = &opts[i]
			break
		}
	}
	if fxmOpt == nil || fxmOpt.Current == nil || fxmOpt.Current.Title != "Can-Can" {
		t.Fatalf("expected FXMHD.us current programme 'Can-Can' in options after pruning, got %+v", fxmOpt)
	}
	if len(fxmOpt.Upcoming) != 1 || fxmOpt.Upcoming[0].Title != "Next Movie" {
		t.Fatalf("expected FXMHD.us upcoming programme 'Next Movie' after pruning, got %+v", fxmOpt.Upcoming)
	}

	progs := e.LookupProgrammesFromSource("FXMHD.us", "FXMHD.us", src.ID)
	if len(progs) != 2 || progs[0].Title != "Can-Can" {
		t.Fatalf("expected LookupProgrammesFromSource to return preview programmes for unmapped channel, got %+v", progs)
	}
}

func TestGzipMiddleware(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(gzipMiddleware())
	r.GET("/json", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, gin.H{"hello": strings.Repeat("world ", 100)})
	})
	r.GET("/unauth", func(ctx *gin.Context) {
		ctx.AbortWithStatus(http.StatusUnauthorized)
	})

	req := httptest.NewRequest(http.MethodGet, "/json", nil)
	req.Header.Set("Accept-Encoding", "gzip")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	if rec.Header().Get("Content-Encoding") != "gzip" {
		t.Fatalf("expected Content-Encoding: gzip, got %q", rec.Header().Get("Content-Encoding"))
	}
	gz, err := gzip.NewReader(rec.Body)
	if err != nil {
		t.Fatalf("failed to read gzip body: %v", err)
	}
	body, err := io.ReadAll(gz)
	_ = gz.Close()
	if err != nil || !strings.Contains(string(body), "world world") {
		t.Fatalf("unexpected decompressed body: %v / %s", err, string(body))
	}

	req2 := httptest.NewRequest(http.MethodGet, "/unauth", nil)
	req2.Header.Set("Accept-Encoding", "gzip")
	rec2 := httptest.NewRecorder()
	r.ServeHTTP(rec2, req2)
	if rec2.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", rec2.Code)
	}
	if rec2.Header().Get("Content-Encoding") != "" {
		t.Fatalf("expected empty Content-Encoding on empty 401 response, got %q", rec2.Header().Get("Content-Encoding"))
	}
}

func TestPromoteMappedPreviewProgramsAndDeletePrefixes(t *testing.T) {
	now := time.Now().UTC()
	src := EPGSourceItem{
		ID:      "preset_ca_quebec",
		Name:    "CA",
		URL:     "https://example.com/epg_ripper_CA2.xml.gz",
		Enabled: true,
	}
	e := &EPGEnricher{
		sources:              []EPGSourceItem{src},
		programsMap:          map[string][]EPGProgram{},
		categoryPrograms:     map[string]map[string][]EPGProgram{},
		sourcePrograms:       map[string]map[string][]EPGProgram{},
		customMappings:       map[string]string{"16126": "Makeful.TV.SD.ca2"},
		customMappingSources: map[string]string{"16126": src.ID},
		programsPruned:       true,
		previewPrograms: map[string]map[string][]EPGProgram{
			src.ID: {
				"Makeful.TV.SD.ca2": {
					{Title: "The Repair Shop", Start: now.Add(-10 * time.Minute), End: now.Add(50 * time.Minute)},
				},
			},
		},
	}

	e.PromoteMappedPreviewPrograms()

	if got := e.sourcePrograms[src.ID]["Makeful.TV.SD.ca2"]; len(got) != 1 || got[0].Title != "The Repair Shop" {
		t.Fatalf("expected Makeful.TV.SD.ca2 promoted into sourcePrograms immediately, got %+v", got)
	}
	if got := e.categoryPrograms["AM"]["Makeful.TV.SD.ca2"]; len(got) != 1 || got[0].Title != "The Repair Shop" {
		t.Fatalf("expected Makeful.TV.SD.ca2 promoted into categoryPrograms[AM], got %+v", got)
	}

	rc := newResponseCache(time.Minute)
	rc.Set("get_live_streams|all", []byte("live"), "application/json")
	rc.Set("get_vod_streams|all", []byte("vod"), "application/json")
	rc.DeletePrefixes("get_live_streams", "get_short_epg")
	if _, ok, _ := rc.Get("get_live_streams|all"); ok {
		t.Fatalf("expected get_live_streams|all to be evicted")
	}
	if _, ok, _ := rc.Get("get_vod_streams|all"); !ok {
		t.Fatalf("expected get_vod_streams|all to remain cached")
	}
}

func TestEPGGuideAndEventImprovements(t *testing.T) {
	etLoc := resolveEventLocation("ET")
	now := time.Date(2026, time.December, 14, 15, 0, 0, 0, etLoc)

	// 1. WNBA / day-first / hour-only / French HhMM event formats
	if progs := ParseLiveEventFromChannelName("US - WNBA 01 : ACES @ LIBERTY 15 DEC – 7 PM ET", now); len(progs) != 2 {
		t.Fatalf("expected day-first + hour-only WNBA event to produce Upcoming + Event, got %d", len(progs))
	}
	if progs := ParseLiveEventFromChannelName("FR - WNBA : LYON @ PARIS 15 DÉC 20h45 FR", now); len(progs) != 2 {
		t.Fatalf("expected French HhMM WNBA event to produce Upcoming + Event, got %d", len(progs))
	}
	if progs := ParseLiveEventFromChannelName("FR - FRANCE 2 FR", now); len(progs) != 0 {
		t.Fatalf("expected normal channel 'FR - FRANCE 2 FR' not to parse as live event, got %+v", progs)
	}

	// 2. Apple TV+, Netflix 24/7, WNBA, Movie normalization aliases
	aliasPairs := [][2]string{
		{"US | APPLE TV+", "Apple TV+ Originals"},
		{"CA | APPLE TV", "Apple.TV+.Originals.Dummy.us"},
		{"24/7 NETFLIX", "Netflix.Dummy.us"},
		{"US | WNBA", "WNBA.dummy.us"},
		{"US | PARAMOUNT MOVIE CHANNEL", "Paramount+ Movies"},
	}
	for _, pair := range aliasPairs {
		k1 := NormalizeEPGChannelKey(pair[0])
		k2 := NormalizeEPGChannelKey(pair[1])
		if k1 == "" || k1 != k2 {
			t.Fatalf("expected NormalizeEPGChannelKey(%q)=%q to match NormalizeEPGChannelKey(%q)=%q", pair[0], k1, pair[1], k2)
		}
	}

	// 3. Movie/Cinema XMLTV programmes must not be dropped, while "No Information" is still dropped
	xmlData := `<?xml version="1.0" encoding="UTF-8"?>
<tv>
  <channel id="Movie.Dummy.us"><display-name>Movie</display-name></channel>
  <programme start="20261214190000 +0000" stop="20261214210000 +0000" channel="Movie.Dummy.us"><title>Movie</title></programme>
  <programme start="20261214210000 +0000" stop="20261214220000 +0000" channel="Movie.Dummy.us"><title>No Information</title></programme>
</tv>`
	winStart := time.Date(2026, 12, 14, 18, 0, 0, 0, time.UTC)
	winEnd := time.Date(2026, 12, 14, 23, 0, 0, 0, time.UTC)
	pMap, cMap, idxMap := map[string][]EPGProgram{}, map[string]EPGChannel{}, map[string]string{}
	if _, _, _, err := parseXMLTVStream(strings.NewReader(xmlData), winStart, winEnd, "Dummy", "https://example.com/dummy.xml.gz", nil, pMap, cMap, idxMap); err != nil {
		t.Fatalf("parseXMLTVStream failed: %v", err)
	}
	if len(pMap["Movie.Dummy.us"]) != 1 || pMap["Movie.Dummy.us"][0].Title != "Movie" {
		t.Fatalf("expected Movie programme to be kept and No Information dropped, got %+v", pMap["Movie.Dummy.us"])
	}

	// 4. LookupProgrammesFromSource falls back to ParseLiveEventFromChannelName when source has no match
	e := &EPGEnricher{
		sourcePrograms: map[string]map[string][]EPGProgram{"src1": {}},
		sourceIndexes:  map[string]map[string]string{"src1": {}},
	}
	futureTime := time.Now().Add(2 * time.Hour).In(etLoc)
	chName := fmt.Sprintf("US - WNBA GAME 01 : ACES @ LIBERTY %s – %s", strings.ToUpper(futureTime.Format("Jan 2")), futureTime.Format("3:04 PM ET"))
	if progs := e.LookupProgrammesFromSource(chName, "WNBA.GAME.01", "src1"); len(progs) == 0 {
		t.Fatalf("expected LookupProgrammesFromSource to fall back to ParseLiveEventFromChannelName for %q", chName)
	}
}
