package server

import (
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jamesnetherton/m3u"
	"github.com/pierre-emmanuelJ/iptv-proxy/pkg/config"
	xtream "github.com/tellytv/go.xtream-codes"
)

func TestPrecompressedCacheServingAndPlainFallback(t *testing.T) {
	gin.SetMode(gin.TestMode)
	rc := newResponseCache(time.Minute)
	rawJSON := `{"channels":[` + strings.Repeat(`{"id":101,"name":"CA | RDS FHD"},`, 60) + `{"id":102,"name":"TSN 1"}]}`
	rc.Set("get_live_streams|all", []byte(rawJSON), "application/json")

	entry, ok, expired := rc.Get("get_live_streams|all")
	if !ok || expired {
		t.Fatalf("expected valid cache hit, got ok=%v expired=%v", ok, expired)
	}
	if len(entry.gzipPayload) == 0 || len(entry.gzipPayload) >= len(entry.payload) {
		t.Fatalf("expected precompressed gzip payload smaller than raw (%d vs %d)", len(entry.gzipPayload), len(entry.payload))
	}

	r := gin.New()
	r.Use(gzipMiddleware())
	r.GET("/cached", func(ctx *gin.Context) {
		e, _, _ := rc.Get("get_live_streams|all")
		writeCachedHTTPResponse(ctx, http.StatusOK, e)
	})

	// 1. Gzip-capable client receives precompressed payload without double-gzipping
	reqGz := httptest.NewRequest(http.MethodGet, "/cached", nil)
	reqGz.Header.Set("Accept-Encoding", "gzip")
	recGz := httptest.NewRecorder()
	r.ServeHTTP(recGz, reqGz)

	if recGz.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", recGz.Code)
	}
	if recGz.Header().Get("Content-Encoding") != "gzip" {
		t.Fatalf("expected Content-Encoding: gzip, got %q", recGz.Header().Get("Content-Encoding"))
	}
	gzReader, err := gzip.NewReader(recGz.Body)
	if err != nil {
		t.Fatalf("failed to open gzip response: %v", err)
	}
	unz, err := io.ReadAll(gzReader)
	_ = gzReader.Close()
	if err != nil || string(unz) != rawJSON {
		t.Fatalf("decompressed payload mismatch: err=%v len=%d", err, len(unz))
	}

	// 2. Non-gzip client receives exact raw payload
	reqPlain := httptest.NewRequest(http.MethodGet, "/cached", nil)
	recPlain := httptest.NewRecorder()
	r.ServeHTTP(recPlain, reqPlain)
	if recPlain.Header().Get("Content-Encoding") != "" {
		t.Fatalf("did not expect Content-Encoding for plain request")
	}
	if recPlain.Body.String() != rawJSON {
		t.Fatalf("plain payload mismatch")
	}
}

func TestConvertTypedStreamsResponseAndURLRewrite(t *testing.T) {
	cfg := &Config{
		ProxyConfig: &config.ProxyConfig{
			HostConfig: &config.HostConfiguration{
				Hostname: "proxy.example.com",
				Port:     8080,
			},
			AdvertisedPort: 8080,
			XtreamUser:     "upstream_u",
			XtreamPassword: "upstream_p",
			User:           "client_u",
			Password:       "client_p",
		},
	}

	catID := xtream.FlexInt(55)
	streams := []xtream.Stream{
		{
			ID:           xtream.FlexInt(12345),
			Name:         "CA | RDS HD",
			CategoryID:   catID,
			EPGChannelID: "rds.ca",
			Icon:         "/ggFHVNu6YYI5L9pCfOacjizRGt.jpg",
			Type:         "live",
		},
	}
	list, batch, ok := convertTypedStreamsResponse(cfg, streams, 1, "live", "", true, map[string]string{})
	if !ok || len(list) != 1 {
		t.Fatalf("expected typed stream conversion to succeed, got ok=%v len=%d", ok, len(list))
	}
	expectedVID := EncodeVirtualStreamID(1, 12345)
	if list[0]["stream_id"] != expectedVID {
		t.Fatalf("expected virtual stream_id %d, got %v", expectedVID, list[0]["stream_id"])
	}
	tgt, hasTgt := batch[strings.TrimSpace(jsonScalarToString(expectedVID))]
	if !hasTgt || tgt.OriginalID != "12345" || !strings.HasPrefix(tgt.Icon, "https://image.tmdb.org/") {
		t.Fatalf("unexpected registered target: %+v", tgt)
	}

	// Test fast M3U URL rewriting context
	pl := &m3u.Playlist{
		Tracks: []m3u.Track{
			{
				Name:   "CA | RDS HD",
				Length: -1,
				URI:    "http://provider.net:8080/live/upstream_u/upstream_p/12345.ts",
				Tags:   []m3u.Tag{{Name: "tvg-id", Value: "rds.ca"}, {Name: "group-title", Value: "CA | SPORTS"}},
			},
		},
	}
	outPath := filepath.Join(t.TempDir(), "test.m3u")
	cfg.proxyfiedM3UPath = outPath
	rewritten, err := cfg.replaceURLForUser(pl.Tracks[0].URI, 0, true, "alice", "secret123")
	if err != nil {
		t.Fatalf("replaceURLForUser failed: %v", err)
	}
	wantURI := "http://proxy.example.com:8080/live/alice/secret123/12345.ts"
	if rewritten != wantURI {
		t.Fatalf("got rewritten URI %q, want %q", rewritten, wantURI)
	}
}

func TestSystemLogBufferAndAdminCredsCache(t *testing.T) {
	lb := &SystemLogBuffer{entries: make([]SystemLogEntry, maxSystemLogs)}
	_, _ = lb.Write([]byte("2026/12/21 [iptv-proxy] Server started\n2026/12/21 [iptv-proxy] Upstream timeout warning\n2026/12/21 [iptv-proxy] Fatal error sample\n"))
	all := lb.Tail(10, "ALL")
	if len(all) != 3 {
		t.Fatalf("expected 3 log entries, got %d", len(all))
	}
	if all[0].Level != "INFO" || all[1].Level != "WARN" || all[2].Level != "ERROR" {
		t.Fatalf("unexpected log level classification: %+v", all)
	}

	tmpAuth := filepath.Join(t.TempDir(), "admin.json")
	cfg := &Config{
		ProxyConfig:   &config.ProxyConfig{},
		adminAuthPath: tmpAuth,
	}
	creds := cfg.getAdminCredentials()
	if creds.Username != "admin" {
		t.Fatalf("expected fallback admin username, got %q", creds.Username)
	}
}
