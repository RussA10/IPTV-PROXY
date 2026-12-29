package server

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/pierre-emmanuelJ/iptv-proxy/pkg/config"
)

func TestShouldProxyLogoURL(t *testing.T) {
	tests := []struct {
		url         string
		alwaysProxy bool
		want        bool
	}{
		{"https://i.imgur.com/abc123.png", false, true},
		{"https://upload.wikimedia.org/wikipedia/commons/a/a9/Example.svg", false, true},
		{"https://cdn.example.com/logo.png", false, false},
		{"https://cdn.example.com/logo.png", true, true},
		{"ftp://i.imgur.com/a.png", true, false},
		{"", true, false},
	}
	for _, tc := range tests {
		got := shouldProxyLogoURL(tc.url, tc.alwaysProxy)
		if got != tc.want {
			t.Errorf("shouldProxyLogoURL(%q, %v) = %v, want %v", tc.url, tc.alwaysProxy, got, tc.want)
		}
	}
}

func TestLogoCacheFetchAndServe(t *testing.T) {
	gin.SetMode(gin.TestMode)

	var hits int32
	pngBytes := []byte{0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a, 0x00, 0x00, 0x00, 0x0d}
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&hits, 1)
		if !strings.Contains(r.Header.Get("User-Agent"), "Mozilla/5.0") {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		w.Header().Set("Content-Type", "image/png")
		_, _ = w.Write(pngBytes)
	}))
	defer upstream.Close()

	lc := NewLogoCache(t.TempDir())
	cfg := &Config{
		ProxyConfig: &config.ProxyConfig{},
		logoCache:   lc,
	}

	router := gin.New()
	router.GET("/logo/:key", cfg.handleLogoProxy)

	imgURL := upstream.URL + "/music.png"
	reqCtx, _ := gin.CreateTestContext(httptest.NewRecorder())
	reqCtx.Request = httptest.NewRequest(http.MethodGet, "http://proxy.local:8080/player_api.php", nil)
	proxyURL := cfg.buildProxyLogoURL(reqCtx, imgURL, true)

	if !strings.HasPrefix(proxyURL, "http://proxy.local:8080/logo/") {
		t.Fatalf("unexpected proxy URL: %q", proxyURL)
	}
	key := strings.TrimPrefix(proxyURL, "http://proxy.local:8080/logo/")

	// First request fetches from upstream and caches on disk.
	rec1 := httptest.NewRecorder()
	router.ServeHTTP(rec1, httptest.NewRequest(http.MethodGet, "/logo/"+key, nil))
	if rec1.Code != http.StatusOK {
		t.Fatalf("first GET /logo/%s status = %d, want 200", key, rec1.Code)
	}
	if ct := rec1.Header().Get("Content-Type"); ct != "image/png" {
		t.Fatalf("Content-Type = %q, want image/png", ct)
	}
	if atomic.LoadInt32(&hits) != 1 {
		t.Fatalf("expected 1 upstream hit, got %d", hits)
	}

	// Second request is served from disk cache without hitting upstream again.
	rec2 := httptest.NewRecorder()
	router.ServeHTTP(rec2, httptest.NewRequest(http.MethodGet, "/logo/"+key, nil))
	if rec2.Code != http.StatusOK {
		t.Fatalf("second GET /logo/%s status = %d, want 200", key, rec2.Code)
	}
	if atomic.LoadInt32(&hits) != 1 {
		t.Fatalf("expected cached hit without upstream request, got %d hits", hits)
	}

	// Invalid key returns 400.
	recBad := httptest.NewRecorder()
	router.ServeHTTP(recBad, httptest.NewRequest(http.MethodGet, "/logo/not-a-valid-key", nil))
	if recBad.Code != http.StatusBadRequest {
		t.Fatalf("invalid key status = %d, want 400", recBad.Code)
	}
}
