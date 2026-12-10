package server

import (
	"strings"
	"testing"
	"time"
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
