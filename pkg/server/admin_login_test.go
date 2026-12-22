package server

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/pierre-emmanuelJ/iptv-proxy/pkg/config"
)

func TestAdminLoginFlowAndFallback(t *testing.T) {
	gin.SetMode(gin.TestMode)
	tmpDir := t.TempDir()
	usersPath := filepath.Join(tmpDir, "users.json")
	adminPath := filepath.Join(tmpDir, "admin.json")

	um := config.NewUserManager(usersPath, "admin", "admin")
	_ = um.Save([]config.UserItem{
		{ID: "1", Username: "admin", Password: "admin", Enabled: true},
		{ID: "2", Username: "Salon", Password: "secret", Enabled: true},
	})

	cfg := &Config{
		ProxyConfig: &config.ProxyConfig{
			User:     "admin",
			Password: "admin",
		},
		userManager:   um,
		adminAuthPath: adminPath,
	}

	router := gin.New()
	cfg.adminRoutes(router.Group("/"))

	postLogin := func(path, user, pass string) *httptest.ResponseRecorder {
		payload, _ := json.Marshal(map[string]string{"username": user, "password": pass})
		req := httptest.NewRequest(http.MethodPost, path, bytes.NewReader(payload))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		return w
	}

	// 0. Unauthenticated GET /admin/ with Accept-Encoding: gzip must return true 302 (never gzipped 200 "Found" page)
	reqUnauth := httptest.NewRequest(http.MethodGet, "/admin/", nil)
	reqUnauth.Header.Set("Accept-Encoding", "gzip, deflate, br")
	wUnauth := httptest.NewRecorder()
	router.ServeHTTP(wUnauth, reqUnauth)
	if wUnauth.Code != http.StatusFound || wUnauth.Header().Get("Location") != "/admin/login" {
		t.Fatalf("expected 302 redirect to /admin/login, got status=%d loc=%q enc=%q", wUnauth.Code, wUnauth.Header().Get("Location"), wUnauth.Header().Get("Content-Encoding"))
	}
	if enc := wUnauth.Header().Get("Content-Encoding"); enc != "" {
		t.Fatalf("expected redirect not to be gzipped, got Content-Encoding=%q", enc)
	}

	// 1. Default admin/admin works (case-insensitive username)
	if w := postLogin("/admin/login", "Admin", "admin"); w.Code != http.StatusOK {
		t.Fatalf("expected 200 for Admin/admin before admin.json exists, got %d (%s)", w.Code, w.Body.String())
	}

	// 2. Existing users.json account works (case-insensitive username) when admin.json is not yet created
	wSalon := postLogin("/login", "salon", "secret")
	if wSalon.Code != http.StatusOK {
		t.Fatalf("expected 200 for salon/secret via /login alias, got %d (%s)", wSalon.Code, wSalon.Body.String())
	}
	var validSessionCookie *http.Cookie
	for _, c := range wSalon.Result().Cookies() {
		if c.Name == adminSessionCookieName && c.Value != "" && c.MaxAge > 0 {
			validSessionCookie = c
		}
	}
	if validSessionCookie == nil {
		t.Fatalf("expected valid %s cookie to be set", adminSessionCookieName)
	}

	// 3. Even if browser sends a stale /admin cookie FIRST (RFC 6265 longest-path ordering), GET /admin/ still succeeds
	reqDash := httptest.NewRequest(http.MethodGet, "/admin/", nil)
	reqDash.Header.Set("Accept-Encoding", "gzip")
	reqDash.AddCookie(&http.Cookie{Name: legacyAdminSessionCookieName, Value: "stale_dead_token_from_previous_run"})
	reqDash.AddCookie(&http.Cookie{Name: adminSessionCookieName, Value: "another_stale_token"})
	reqDash.AddCookie(validSessionCookie)
	wDash := httptest.NewRecorder()
	router.ServeHTTP(wDash, reqDash)
	if wDash.Code != http.StatusOK {
		t.Fatalf("expected 200 on /admin/ even with stale cookie preceding valid cookie, got %d", wDash.Code)
	}

	// 4. Once dedicated admin.json is saved via /admin/api/admin-auth, users.json accounts are blocked from /admin
	savePayload, _ := json.Marshal(map[string]string{"username": "boss", "password": "unique123"})
	reqSave := httptest.NewRequest(http.MethodPost, "/admin/api/admin-auth", bytes.NewReader(savePayload))
	reqSave.Header.Set("Content-Type", "application/json")
	reqSave.AddCookie(validSessionCookie)
	wSave := httptest.NewRecorder()
	router.ServeHTTP(wSave, reqSave)
	if wSave.Code != http.StatusOK {
		t.Fatalf("expected 200 saving dedicated admin credentials, got %d (%s)", wSave.Code, wSave.Body.String())
	}

	if w := postLogin("/admin/login", "Salon", "secret"); w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for TiviMate user Salon once admin.json is set, got %d", w.Code)
	}
	if w := postLogin("/admin/login", "boss", "unique123"); w.Code != http.StatusOK {
		t.Fatalf("expected 200 for dedicated admin boss/unique123, got %d", w.Code)
	}
}
