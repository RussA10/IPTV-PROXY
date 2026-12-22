package server

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/subtle"
	"embed"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"html"
	"io"
	"io/ioutil"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/pierre-emmanuelJ/iptv-proxy/pkg/config"
	xtreamapi "github.com/pierre-emmanuelJ/iptv-proxy/pkg/xtream-proxy"
)

//go:embed web/*
var webFS embed.FS

var serverStartTime = time.Now().UTC().Format(time.RFC3339Nano)

type AdminCredentials struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func (c *Config) hasSavedAdminAuthFile() bool {
	c.adminAuthMu.RLock()
	if c.adminAuthLoaded {
		has := c.adminAuthCached != nil
		c.adminAuthMu.RUnlock()
		return has
	}
	c.adminAuthMu.RUnlock()
	_ = c.getAdminCredentials()
	c.adminAuthMu.RLock()
	has := c.adminAuthCached != nil
	c.adminAuthMu.RUnlock()
	return has
}

func (c *Config) getAdminCredentials() AdminCredentials {
	c.adminAuthMu.RLock()
	if c.adminAuthLoaded && c.adminAuthCached != nil {
		creds := *c.adminAuthCached
		c.adminAuthMu.RUnlock()
		return creds
	}
	loaded := c.adminAuthLoaded
	c.adminAuthMu.RUnlock()

	if !loaded && c.adminAuthPath != "" {
		c.adminAuthMu.Lock()
		if !c.adminAuthLoaded {
			c.adminAuthLoaded = true
			if data, err := ioutil.ReadFile(c.adminAuthPath); err == nil {
				var parsed AdminCredentials
				if json.Unmarshal(data, &parsed) == nil && parsed.Username != "" && parsed.Password != "" {
					c.adminAuthCached = &parsed
				}
			}
		}
		if c.adminAuthCached != nil {
			creds := *c.adminAuthCached
			c.adminAuthMu.Unlock()
			return creds
		}
		c.adminAuthMu.Unlock()
	}

	user := strings.TrimSpace(os.Getenv("ADMIN_USER"))
	pass := strings.TrimSpace(os.Getenv("ADMIN_PASSWORD"))
	if user == "" {
		user = c.User.String()
	}
	if pass == "" {
		pass = c.Password.String()
	}
	if user == "" {
		user = "admin"
	}
	if pass == "" {
		pass = "admin"
	}
	return AdminCredentials{Username: user, Password: pass}
}

// verifyAdminLogin checks dedicated admin credentials first, and if no custom
// admin.json file has been saved yet, also accepts enabled userManager accounts
// so existing deployments are never locked out before setting a dedicated admin login.
func (c *Config) verifyAdminLogin(rawUser, rawPass string) (string, bool) {
	user := strings.TrimSpace(rawUser)
	if user == "" || rawPass == "" {
		return "", false
	}

	passMatches := func(expected string) bool {
		if subtle.ConstantTimeCompare([]byte(rawPass), []byte(expected)) == 1 {
			return true
		}
		trimmed := strings.TrimSpace(rawPass)
		return trimmed != "" && subtle.ConstantTimeCompare([]byte(trimmed), []byte(expected)) == 1
	}

	creds := c.getAdminCredentials()
	if strings.EqualFold(user, creds.Username) && passMatches(creds.Password) {
		return creds.Username, true
	}

	// If no dedicated admin.json has been saved yet, allow existing enabled accounts
	// in users.json (case-insensitive username) and fallback "admin".
	if !c.hasSavedAdminAuthFile() {
		if os.Getenv("ADMIN_USER") == "" && strings.EqualFold(user, "admin") && passMatches(creds.Password) {
			return "admin", true
		}
		if c.userManager != nil {
			c.userManager.RLock()
			for _, u := range c.userManager.Users {
				if u.Enabled && strings.EqualFold(u.Username, user) && passMatches(u.Password) {
					matchedName := u.Username
					c.userManager.RUnlock()
					return matchedName, true
				}
			}
			c.userManager.RUnlock()
		}
	}

	return "", false
}

const (
	adminSessionCookieName       = "iptv_admin_sid"
	legacyAdminSessionCookieName = "iptv_admin_session"
	adminSessionTTL              = 7 * 24 * time.Hour
)

type adminSessionEntry struct {
	username  string
	expiresAt time.Time
}

var (
	adminSessionsMu sync.RWMutex
	adminSessions   = make(map[string]adminSessionEntry)
)

func createAdminSession(username string) (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	token := hex.EncodeToString(b)
	now := time.Now()
	adminSessionsMu.Lock()
	for k, v := range adminSessions {
		if now.After(v.expiresAt) {
			delete(adminSessions, k)
		}
	}
	adminSessions[token] = adminSessionEntry{
		username:  username,
		expiresAt: now.Add(adminSessionTTL),
	}
	adminSessionsMu.Unlock()
	return token, nil
}

func validateAdminSession(token string) (string, bool) {
	if token == "" {
		return "", false
	}
	adminSessionsMu.RLock()
	entry, ok := adminSessions[token]
	adminSessionsMu.RUnlock()
	if !ok || time.Now().After(entry.expiresAt) {
		if ok {
			adminSessionsMu.Lock()
			delete(adminSessions, token)
			adminSessionsMu.Unlock()
		}
		return "", false
	}
	return entry.username, true
}

func deleteAdminSession(token string) {
	if token == "" {
		return
	}
	adminSessionsMu.Lock()
	delete(adminSessions, token)
	adminSessionsMu.Unlock()
}

func getValidAdminSessionFromRequest(ctx *gin.Context) (string, bool) {
	for _, ck := range ctx.Request.Cookies() {
		if ck.Name != adminSessionCookieName && ck.Name != legacyAdminSessionCookieName {
			continue
		}
		val, err := url.QueryUnescape(ck.Value)
		if err != nil {
			val = ck.Value
		}
		if user, ok := validateAdminSession(val); ok {
			return user, true
		}
	}
	return "", false
}

func deleteAdminSessionsFromRequest(ctx *gin.Context) {
	for _, ck := range ctx.Request.Cookies() {
		if ck.Name == adminSessionCookieName || ck.Name == legacyAdminSessionCookieName {
			val, err := url.QueryUnescape(ck.Value)
			if err != nil {
				val = ck.Value
			}
			deleteAdminSession(val)
		}
	}
}

func clearLegacyAndCurrentAdminCookies(ctx *gin.Context) {
	ctx.SetSameSite(http.SameSiteLaxMode)
	for _, name := range []string{adminSessionCookieName, legacyAdminSessionCookieName} {
		for _, p := range []string{"/", "/admin", "/admin/"} {
			ctx.SetCookie(name, "", -1, p, "", false, true)
		}
	}
}

func (c *Config) adminRoutes(r *gin.RouterGroup) {
	// Public login/logout endpoints (do NOT affect TiviMate/Xtream user routes)
	serveLoginBg := func(ctx *gin.Context) {
		raw, err := webFS.ReadFile("web/login-bg.jpg")
		if err != nil {
			ctx.Status(http.StatusNotFound)
			return
		}
		ctx.Header("Cache-Control", "public, max-age=86400")
		ctx.Data(http.StatusOK, "image/jpeg", raw)
	}

	serveLoginPage := func(ctx *gin.Context) {
		if _, ok := getValidAdminSessionFromRequest(ctx); ok {
			target := "/admin/"
			if !strings.HasPrefix(ctx.Request.URL.Path, "/admin") {
				target = "/"
			}
			ctx.Redirect(http.StatusFound, target)
			return
		}
		raw, err := webFS.ReadFile("web/login.html")
		if err != nil {
			ctx.String(http.StatusInternalServerError, "Failed to load login page")
			return
		}
		ctx.Header("Cache-Control", "no-cache, no-store, must-revalidate")
		ctx.Data(http.StatusOK, "text/html; charset=utf-8", raw)
	}

	handleLoginPost := func(ctx *gin.Context) {
		var req struct {
			Username string `json:"username"`
			Password string `json:"password"`
		}
		ct := strings.ToLower(ctx.GetHeader("Content-Type"))
		if strings.Contains(ct, "json") {
			body, err := ioutil.ReadAll(io.LimitReader(ctx.Request.Body, 16*1024))
			if err != nil || json.Unmarshal(body, &req) != nil {
				ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request."})
				return
			}
		} else {
			req.Username = ctx.PostForm("username")
			req.Password = ctx.PostForm("password")
		}
		authedUser, ok := c.verifyAdminLogin(req.Username, req.Password)
		if !ok {
			ctx.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid username or password."})
			return
		}
		token, err := createAdminSession(authedUser)
		if err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create session."})
			return
		}
		ctx.SetSameSite(http.SameSiteLaxMode)
		// Purge any stale /admin-scoped cookie from older builds so RFC 6265 longest-path ordering never shadows "/"
		ctx.SetCookie(legacyAdminSessionCookieName, "", -1, "/admin", "", false, true)
		ctx.SetCookie(legacyAdminSessionCookieName, "", -1, "/", "", false, true)
		ctx.SetCookie(adminSessionCookieName, "", -1, "/admin", "", false, true)
		ctx.SetCookie(adminSessionCookieName, token, int(adminSessionTTL.Seconds()), "/", "", false, true)
		ctx.JSON(http.StatusOK, gin.H{"ok": true})
	}

	handleLogoutPost := func(ctx *gin.Context) {
		deleteAdminSessionsFromRequest(ctx)
		clearLegacyAndCurrentAdminCookies(ctx)
		ctx.JSON(http.StatusOK, gin.H{"ok": true})
	}

	serveEmbeddedAsset := func(embeddedPath, contentType string) gin.HandlerFunc {
		return func(ctx *gin.Context) {
			raw, err := webFS.ReadFile(embeddedPath)
			if err != nil {
				ctx.Status(http.StatusNotFound)
				return
			}
			ctx.Header("Cache-Control", "public, max-age=86400")
			ctx.Data(http.StatusOK, contentType, raw)
		}
	}

	serveFaviconICO := serveEmbeddedAsset("web/favicon.ico", "image/x-icon")
	serveFavicon32 := serveEmbeddedAsset("web/favicon-32.png", "image/png")
	serveFavicon64 := serveEmbeddedAsset("web/favicon-64.png", "image/png")
	serveAppleTouchIcon := serveEmbeddedAsset("web/apple-touch-icon.png", "image/png")

	for _, prefix := range []string{"", "/admin"} {
		r.GET(prefix+"/favicon.ico", serveFaviconICO)
		r.HEAD(prefix+"/favicon.ico", serveFaviconICO)
		r.GET(prefix+"/favicon-32.png", serveFavicon32)
		r.GET(prefix+"/favicon-64.png", serveFavicon64)
		r.GET(prefix+"/apple-touch-icon.png", serveAppleTouchIcon)
	}

	r.GET("/admin/login-bg.jpg", serveLoginBg)
	r.GET("/admin/login", serveLoginPage)
	r.POST("/admin/login", handleLoginPost)
	r.POST("/admin/logout", handleLogoutPost)

	// Reverse-proxy root aliases (when VPS Nginx/Traefik strips /admin prefix -> /login)
	r.GET("/login-bg.jpg", serveLoginBg)
	r.GET("/login", serveLoginPage)
	r.POST("/login", handleLoginPost)
	r.POST("/logout", handleLogoutPost)

	admin := r.Group("/admin")
	admin.Use(func(ctx *gin.Context) {
		// 1. Check session cookies (iterates all matching cookies so stale /admin cookies cannot shadow "/")
		if user, ok := getValidAdminSessionFromRequest(ctx); ok {
			ctx.Set("admin_user", user)
			ctx.Next()
			return
		}

		// 2. Fallback: Basic Auth
		if user, pass, hasAuth := ctx.Request.BasicAuth(); hasAuth {
			if authedUser, ok := c.verifyAdminLogin(user, pass); ok {
				ctx.Set("admin_user", authedUser)
				ctx.Next()
				return
			}
		}

		// Unauthenticated: return 401 JSON for API calls, redirect browsers to /admin/login
		if strings.Contains(ctx.Request.URL.Path, "/admin/api/") {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Authentication required."})
			return
		}
		ctx.Redirect(http.StatusFound, "/admin/login")
		ctx.Abort()
	})
	admin.Use(gzipMiddleware())

	// Admin Authentication Management
	admin.GET("/api/admin-auth", c.adminGetAdminAuth)
	admin.POST("/api/admin-auth", c.adminSaveAdminAuth)

	// API endpoints
	admin.GET("/api/categories", c.adminGetCategories)
	admin.GET("/api/categories/items", c.adminGetCategoryItems)
	admin.GET("/api/categories/item-detail", c.adminGetCategoryItemDetail)
	admin.GET("/api/watchlist", c.adminGetWatchlist)
	admin.POST("/api/watchlist/toggle", c.adminToggleWatchlist)
	admin.POST("/api/filters", c.adminSaveFilters)
	admin.GET("/api/music-channels/custom", c.adminGetCustomMusicChannels)
	admin.POST("/api/music-channels/import", c.adminImportMusicM3U)
	admin.DELETE("/api/music-channels/custom", c.adminClearCustomMusicChannels)
	admin.DELETE("/api/music-channels/:id", c.adminDeleteMusicChannel)
	admin.GET("/api/providers", c.adminGetProviders)
	admin.POST("/api/providers", c.adminSaveProviders)
	admin.POST("/api/providers/test", c.adminTestProviders)
	admin.GET("/api/provider", c.adminGetProvider)
	admin.POST("/api/provider", c.adminSaveProvider)
	admin.POST("/api/provider/test", c.adminTestProvider)
	admin.POST("/api/provider/rotate", c.adminRotateProvider)
	admin.GET("/api/users", c.adminGetUsers)
	admin.POST("/api/users", c.adminSaveUsers)
	admin.DELETE("/api/users/:id", c.adminDeleteUser)
	admin.GET("/api/streams", c.adminGetStreams)
	admin.GET("/api/media-proxy", c.adminMediaProxy)
	admin.GET("/api/stream-relay", c.adminGetStreamRelay)
	admin.POST("/api/stream-relay", c.adminSaveStreamRelay)
	admin.GET("/api/inspect", c.adminInspectStream)
	admin.GET("/api/inspect/:type/:id", c.adminInspectStream)
	admin.GET("/api/epg-sources", c.adminGetEPGSources)
	admin.POST("/api/epg-sources", c.adminSaveEPGSources)
	admin.DELETE("/api/epg-sources/:id", c.adminDeleteEPGSource)
	admin.POST("/api/epg-sources/refresh", c.adminRefreshEPGSources)
	admin.POST("/api/epg-sources/:id/refresh", c.adminRefreshEPGSource)
	admin.GET("/api/epg-channels", c.adminGetEPGChannels)
	admin.GET("/api/epg-channel-options", c.adminGetEPGChannelOptions)
	admin.GET("/api/epg-live-streams", c.adminGetEPGLiveStreams)
	admin.GET("/api/epg-programme", c.adminGetEPGProgramme)
	admin.GET("/api/epg-search-programmes", c.adminSearchEPGProgrammes)
	admin.GET("/api/epg-mappings", c.adminGetEPGMappings)
	admin.POST("/api/epg-mappings", c.adminSaveEPGMappings)
	admin.POST("/api/epg-offset", c.adminSetEPGOffset)
	admin.GET("/api/epg-missing-export", c.adminExportMissingEPG)
	admin.GET("/api/user-agent-settings", c.adminGetUserAgentSettings)
	admin.POST("/api/user-agent-settings", c.adminSaveUserAgentSettings)
	admin.GET("/api/vpn-proxy", c.adminGetVpnProxy)
	admin.POST("/api/vpn-proxy", c.adminSaveVpnProxy)
	admin.POST("/api/vpn-proxy/test", c.adminTestVpnProxy)
	admin.GET("/api/gluetun/status", c.adminGetGluetunStatus)
	admin.POST("/api/gluetun/deploy", c.adminDeployGluetun)
	admin.POST("/api/gluetun/stop", c.adminStopGluetun)
	admin.GET("/api/gluetun/logs", c.adminGetGluetunLogs)
	admin.GET("/api/version", c.adminGetVersion)
	admin.POST("/api/update", c.adminTriggerUpdate)
	admin.GET("/api/update/logs", c.adminGetUpdateLogs)
	admin.GET("/api/logs", c.adminGetLogs)
	c.registerAdminV2Routes(admin)

	// Static files from embedded FS
	adminHandler := func(ctx *gin.Context) {
		raw, err := webFS.ReadFile("web/admin.html")
		if err != nil {
			ctx.String(http.StatusInternalServerError, "Failed to load admin UI")
			return
		}
		rendered := bytes.ReplaceAll(raw, []byte("__ASSET_V__"), []byte(url.QueryEscape(serverStartTime)))
		ctx.Header("Cache-Control", "no-cache, no-store, must-revalidate")
		ctx.Header("Pragma", "no-cache")
		ctx.Header("Expires", "0")
		ctx.Data(http.StatusOK, "text/html; charset=utf-8", rendered)
	}
	admin.GET("", adminHandler)
	admin.GET("/", adminHandler)
	admin.HEAD("", adminHandler)
	admin.HEAD("/", adminHandler)

	admin.GET("/assets/:file", func(ctx *gin.Context) {
		name := path.Base(ctx.Param("file"))
		if name == "" || name == "." || name == "/" {
			ctx.Status(http.StatusNotFound)
			return
		}
		data, err := webFS.ReadFile("web/" + name)
		if err != nil {
			ctx.Status(http.StatusNotFound)
			return
		}
		contentType := "application/octet-stream"
		switch path.Ext(name) {
		case ".css":
			contentType = "text/css; charset=utf-8"
		case ".js":
			contentType = "application/javascript; charset=utf-8"
		case ".svg":
			contentType = "image/svg+xml"
		case ".json":
			contentType = "application/json; charset=utf-8"
		}
		ctx.Header("Cache-Control", "public, max-age=86400")
		ctx.Data(http.StatusOK, contentType, data)
	})
}

func (c *Config) adminGetCategoryItems(ctx *gin.Context) {
	catType := strings.ToLower(strings.TrimSpace(ctx.Query("type")))
	catID := strings.TrimSpace(ctx.Query("category_id"))
	query := strings.ToLower(strings.TrimSpace(ctx.Query("q")))
	if (catType != "vod" && catType != "series") || (catID == "" && query == "") {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "type (vod|series) and either category_id or q are required"})
		return
	}

	enabled := c.GetEnabledProvidersOrFallback()
	if len(enabled) == 0 {
		ctx.JSON(http.StatusOK, gin.H{"type": catType, "category_id": catID, "items": []interface{}{}})
		return
	}

	type catalogPosterItem struct {
		ID       string `json:"id"`
		Title    string `json:"title"`
		Poster   string `json:"poster"`
		Rating   string `json:"rating,omitempty"`
		Year     string `json:"year,omitempty"`
		Genre    string `json:"genre,omitempty"`
		Plot     string `json:"plot,omitempty"`
		Category string `json:"category,omitempty"`
	}

	items := make([]catalogPosterItem, 0)

	// Global search across enabled categories when category_id is empty and q is provided
	if catID == "" && query != "" {
		const maxResults = 240
		for _, prov := range enabled {
			if len(items) >= maxResults {
				break
			}
			client, err := getClientForProvider(prov)
			if err != nil {
				continue
			}
			prefix := ""
			if len(enabled) > 1 {
				prefix = fmt.Sprintf("[%s] ", prov.Name)
			}
			isCatAllowed := func(name string) bool {
				if c.ProxyConfig == nil || c.ProxyConfig.Filters == nil {
					return true
				}
				return c.ProxyConfig.Filters.IsAllowed(catType, name) || (prefix != "" && c.ProxyConfig.Filters.IsAllowed(catType, prefix+name))
			}

			allowedCatNames := make(map[string]string)
			if catType == "vod" {
				if cats, errC := client.GetVideoOnDemandCategories(); errC == nil {
					for _, cat := range cats {
						if isCatAllowed(cat.Name) {
							allowedCatNames[fmt.Sprint(cat.ID)] = cat.Name
						}
					}
				}
				streams, errS := client.GetVideoOnDemandStreams("")
				if errS != nil {
					continue
				}
				for _, st := range streams {
					catName, ok := allowedCatNames[fmt.Sprint(int(st.CategoryID))]
					if !ok || !strings.Contains(strings.ToLower(st.Name), query) {
						continue
					}
					rating := ""
					if float64(st.Rating) > 0 {
						rating = fmt.Sprintf("%.1f", float64(st.Rating))
					} else if float64(st.Rating5based) > 0 {
						rating = fmt.Sprintf("%.1f", float64(st.Rating5based)*2)
					}
					items = append(items, catalogPosterItem{
						ID:       fmt.Sprint(int(st.ID)),
						Title:    st.Name,
						Poster:   strings.TrimSpace(st.Icon),
						Rating:   rating,
						Category: catName,
					})
					if len(items) >= maxResults {
						break
					}
				}
			} else {
				if cats, errC := client.GetSeriesCategories(); errC == nil {
					for _, cat := range cats {
						if isCatAllowed(cat.Name) {
							allowedCatNames[fmt.Sprint(cat.ID)] = cat.Name
						}
					}
				}
				seriesList, errS := client.GetSeries("")
				if errS != nil {
					continue
				}
				for _, sr := range seriesList {
					catKey := ""
					if sr.CategoryID != nil {
						catKey = fmt.Sprint(int(*sr.CategoryID))
					}
					catName, ok := allowedCatNames[catKey]
					if !ok || !strings.Contains(strings.ToLower(sr.Name), query) {
						continue
					}
					rating := ""
					if float64(sr.Rating5) > 0 {
						rating = fmt.Sprintf("%.1f", float64(sr.Rating5)*2)
					} else if int(sr.Rating) > 0 {
						rating = fmt.Sprint(int(sr.Rating))
					}
					year := strings.TrimSpace(sr.ReleaseDate)
					if len(year) >= 4 {
						year = year[:4]
					}
					items = append(items, catalogPosterItem{
						ID:       fmt.Sprint(int(sr.SeriesID)),
						Title:    sr.Name,
						Poster:   strings.TrimSpace(sr.Cover),
						Rating:   rating,
						Year:     year,
						Genre:    strings.TrimSpace(sr.Genre),
						Plot:     strings.TrimSpace(sr.Plot),
						Category: catName,
					})
					if len(items) >= maxResults {
						break
					}
				}
			}
		}

		sort.SliceStable(items, func(i, j int) bool {
			ci := strings.ToLower(items[i].Category)
			cj := strings.ToLower(items[j].Category)
			if ci != cj {
				return ci < cj
			}
			return strings.ToLower(items[i].Title) < strings.ToLower(items[j].Title)
		})

		ctx.JSON(http.StatusOK, gin.H{
			"type":        catType,
			"category_id": "",
			"query":       query,
			"items":       items,
		})
		return
	}

	provIdx := 0
	origCatID := catID
	if strings.HasPrefix(catID, "p") {
		if parts := strings.SplitN(strings.TrimPrefix(catID, "p"), "_", 2); len(parts) == 2 {
			if idx, err := strconv.Atoi(parts[0]); err == nil && idx >= 0 && idx < len(enabled) {
				provIdx = idx
				origCatID = parts[1]
			}
		}
	} else if len(enabled) > 1 {
		provIdx, origCatID = DecodeVirtualCategoryID(catID, len(enabled))
		if provIdx < 0 || provIdx >= len(enabled) {
			provIdx = 0
		}
	}

	client, err := getClientForProvider(enabled[provIdx])
	if err != nil {
		ctx.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
		return
	}

	if catType == "vod" {
		streams, err := client.GetVideoOnDemandStreams(origCatID)
		if err != nil {
			ctx.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
			return
		}
		for _, st := range streams {
			rating := ""
			if float64(st.Rating) > 0 {
				rating = fmt.Sprintf("%.1f", float64(st.Rating))
			} else if float64(st.Rating5based) > 0 {
				rating = fmt.Sprintf("%.1f", float64(st.Rating5based)*2)
			}
			items = append(items, catalogPosterItem{
				ID:     fmt.Sprint(int(st.ID)),
				Title:  st.Name,
				Poster: strings.TrimSpace(st.Icon),
				Rating: rating,
			})
		}
	} else {
		seriesList, err := client.GetSeries(origCatID)
		if err != nil {
			ctx.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
			return
		}
		for _, sr := range seriesList {
			rating := ""
			if float64(sr.Rating5) > 0 {
				rating = fmt.Sprintf("%.1f", float64(sr.Rating5)*2)
			} else if int(sr.Rating) > 0 {
				rating = fmt.Sprint(int(sr.Rating))
			}
			year := strings.TrimSpace(sr.ReleaseDate)
			if len(year) >= 4 {
				year = year[:4]
			}
			items = append(items, catalogPosterItem{
				ID:     fmt.Sprint(int(sr.SeriesID)),
				Title:  sr.Name,
				Poster: strings.TrimSpace(sr.Cover),
				Rating: rating,
				Year:   year,
				Genre:  strings.TrimSpace(sr.Genre),
				Plot:   strings.TrimSpace(sr.Plot),
			})
		}
	}

	ctx.JSON(http.StatusOK, gin.H{
		"type":        catType,
		"category_id": catID,
		"items":       items,
	})
}

func (c *Config) adminGetCategoryItemDetail(ctx *gin.Context) {
	itemType := strings.ToLower(strings.TrimSpace(ctx.Query("type")))
	rawID := strings.TrimSpace(ctx.Query("id"))
	if (itemType != "vod" && itemType != "series") || rawID == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "type (vod|series) and id are required"})
		return
	}

	enabled := c.GetEnabledProvidersOrFallback()
	if len(enabled) == 0 {
		ctx.JSON(http.StatusBadGateway, gin.H{"error": "No IPTV providers configured"})
		return
	}

	targetStreamType := "movie"
	if itemType == "series" {
		targetStreamType = "series"
	}
	targetProv, origID := c.ResolveTargetStream(targetStreamType, rawID)
	if targetProv.XtreamBaseURL == "" {
		targetProv = enabled[0]
		origID = rawID
	}

	client, err := getClientForProvider(targetProv)
	if err != nil {
		ctx.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
		return
	}

	action := "get_vod_info"
	q := url.Values{}
	if itemType == "vod" {
		q.Set("vod_id", origID)
	} else {
		action = "get_series_info"
		q.Set("series_id", origID)
	}

	subResp, _, errAction := client.Action(c.ProxyConfig, action, q)
	if errAction != nil {
		ctx.JSON(http.StatusBadGateway, gin.H{"error": errAction.Error()})
		return
	}

	b, _ := json.Marshal(subResp)
	var rawMap map[string]interface{}
	if errU := unmarshalJSONUseNumber(b, &rawMap); errU != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "failed to parse item details"})
		return
	}

	infoMap, _ := rawMap["info"].(map[string]interface{})
	if infoMap == nil {
		infoMap = map[string]interface{}{}
	}
	movieData, _ := rawMap["movie_data"].(map[string]interface{})

	strVal := func(m map[string]interface{}, keys ...string) string {
		for _, k := range keys {
			if v, ok := m[k]; ok && v != nil {
				s := strings.TrimSpace(fmt.Sprint(v))
				if s != "" && s != "<nil>" {
					return s
				}
			}
		}
		return ""
	}

	backdrop := ""
	if bp, ok := infoMap["backdrop_path"].([]interface{}); ok && len(bp) > 0 {
		backdrop = strings.TrimSpace(fmt.Sprint(bp[0]))
	} else if bpStr, ok := infoMap["backdrop_path"].(string); ok {
		backdrop = strings.TrimSpace(bpStr)
	}
	poster := strVal(infoMap, "movie_image", "cover_big", "cover", "stream_icon")
	if backdrop == "" {
		backdrop = poster
	}

	year := strVal(infoMap, "releasedate", "releaseDate", "year")
	if len(year) >= 4 {
		year = year[:4]
	}

	ext := "mp4"
	if movieData != nil {
		if ce := strVal(movieData, "container_extension"); ce != "" {
			ext = ce
		}
	}

	type epItem struct {
		ID      string `json:"id"`
		Season  string `json:"season"`
		Episode string `json:"episode"`
		Title   string `json:"title"`
		Ext     string `json:"ext"`
	}
	var episodes []epItem
	if itemType == "series" {
		if epsMap, ok := rawMap["episodes"].(map[string]interface{}); ok {
			var seasons []string
			for sKey := range epsMap {
				seasons = append(seasons, sKey)
			}
			sort.Slice(seasons, func(i, j int) bool {
				ni, ei := strconv.Atoi(seasons[i])
				nj, ej := strconv.Atoi(seasons[j])
				if ei == nil && ej == nil {
					return ni < nj
				}
				return seasons[i] < seasons[j]
			})
			for _, sKey := range seasons {
				arr, _ := epsMap[sKey].([]interface{})
				for _, rawEp := range arr {
					em, _ := rawEp.(map[string]interface{})
					if em == nil {
						continue
					}
					epExt := strVal(em, "container_extension")
					if epExt == "" {
						epExt = "mp4"
					}
					episodes = append(episodes, epItem{
						ID:      strVal(em, "id"),
						Season:  sKey,
						Episode: strVal(em, "episode_num"),
						Title:   strVal(em, "title"),
						Ext:     epExt,
					})
				}
			}
		}
	}

	inWatchlist := false
	if c.ProxyConfig != nil && c.ProxyConfig.Filters != nil {
		inWatchlist = c.ProxyConfig.Filters.IsInWatchlist(itemType, rawID)
	}

	ctx.JSON(http.StatusOK, gin.H{
		"id":                  rawID,
		"type":                itemType,
		"title":               strVal(infoMap, "name", "o_name"),
		"poster":              poster,
		"backdrop":            backdrop,
		"plot":                strVal(infoMap, "plot", "description"),
		"genre":               strVal(infoMap, "genre"),
		"year":                year,
		"rating":              strVal(infoMap, "rating", "rating_5based"),
		"duration":            strVal(infoMap, "duration"),
		"cast":                strVal(infoMap, "cast", "actors"),
		"director":            strVal(infoMap, "director"),
		"youtube_trailer":     strVal(infoMap, "youtube_trailer"),
		"container_extension": ext,
		"in_watchlist":        inWatchlist,
		"episodes":            episodes,
	})
}

func (c *Config) adminGetWatchlist(ctx *gin.Context) {
	itemType := strings.ToLower(strings.TrimSpace(ctx.Query("type")))
	if c.ProxyConfig == nil || c.ProxyConfig.Filters == nil {
		ctx.JSON(http.StatusOK, gin.H{"items": []interface{}{}})
		return
	}
	items := c.ProxyConfig.Filters.GetWatchlist(itemType)
	if items == nil {
		items = []config.WatchlistItem{}
	}
	ctx.JSON(http.StatusOK, gin.H{"items": items})
}

func (c *Config) adminToggleWatchlist(ctx *gin.Context) {
	if c.ProxyConfig == nil || c.ProxyConfig.Filters == nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Filters manager not initialized"})
		return
	}
	var item config.WatchlistItem
	if err := ctx.ShouldBindJSON(&item); err != nil || item.ID == "" || (item.Type != "vod" && item.Type != "series") {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid watchlist payload"})
		return
	}
	added, err := c.ProxyConfig.Filters.ToggleWatchlist(item)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if c.metadataCache != nil {
		c.metadataCache.Clear()
	}
	ctx.JSON(http.StatusOK, gin.H{
		"added":   added,
		"items":   c.ProxyConfig.Filters.GetWatchlist(""),
		"message": fmt.Sprintf("%s", map[bool]string{true: `Added to "★ WATCHLIST" (TiviMate)`, false: `Removed from "★ WATCHLIST"`}[added]),
	})
}

type adminCatItem struct {
	ID   string `json:"category_id"`
	Name string `json:"category_name"`
}

type adminCategoriesCacheEntry struct {
	live                  []adminCatItem
	vod                   []adminCatItem
	series                []adminCatItem
	hasMusicCategory      bool
	hasExactMusicCategory bool
	warnings              []string
	fetchedAt             time.Time
}

var (
	adminCategoriesCacheMu sync.RWMutex
	adminCategoriesCache   *adminCategoriesCacheEntry
)

const adminCategoriesCacheTTL = 10 * time.Minute

func invalidateAdminCategoriesCache() {
	adminCategoriesCacheMu.Lock()
	adminCategoriesCache = nil
	adminCategoriesCacheMu.Unlock()
}

func encodeAdminCatID(provIdx int, rawID interface{}) string {
	catID := fmt.Sprint(rawID)
	if provIdx > 0 {
		if num, err := strconv.Atoi(catID); err == nil {
			return strconv.Itoa(EncodeVirtualCategoryID(provIdx, num))
		}
		return fmt.Sprintf("p%d_%s", provIdx, catID)
	}
	return catID
}

func (c *Config) adminGetCategories(ctx *gin.Context) {
	c.ProxyConfig.Filters.RLock()
	filtersData := c.ProxyConfig.Filters.Data
	c.ProxyConfig.Filters.RUnlock()

	forceRefresh := ctx.Query("refresh") == "1" || ctx.Query("refresh") == "true"

	if !forceRefresh {
		adminCategoriesCacheMu.RLock()
		cached := adminCategoriesCache
		adminCategoriesCacheMu.RUnlock()
		if cached != nil && time.Since(cached.fetchedAt) < adminCategoriesCacheTTL {
			allLive := make([]adminCatItem, len(cached.live))
			copy(allLive, cached.live)
			if cached.hasMusicCategory && !cached.hasExactMusicCategory {
				allLive = append(allLive, adminCatItem{
					ID:   VirtualMusicCategoryID,
					Name: VirtualMusicCategoryName,
				})
			}
			if c.ProxyConfig != nil && c.ProxyConfig.Filters != nil && len(c.ProxyConfig.Filters.GetCustomMusicChannels()) > 0 {
				allLive = append(allLive, adminCatItem{
					ID:   VirtualInternetMusicCategoryID,
					Name: VirtualInternetMusicCategoryName,
				})
			}
			res := gin.H{
				"live":       allLive,
				"vod":        cached.vod,
				"series":     cached.series,
				"filters":    filtersData,
				"active_url": c.XtreamBaseURL,
				"cached":     true,
			}
			if len(cached.warnings) > 0 {
				res["warnings"] = cached.warnings
			}
			ctx.JSON(http.StatusOK, res)
			return
		}
	}

	enabled := c.GetEnabledProvidersOrFallback()
	if len(enabled) == 0 {
		ctx.JSON(http.StatusOK, gin.H{
			"live":    []interface{}{},
			"vod":     []interface{}{},
			"series":  []interface{}{},
			"filters": filtersData,
			"warning": "No IPTV providers configured.",
		})
		return
	}

	type provResult struct {
		live                  []adminCatItem
		vod                   []adminCatItem
		series                []adminCatItem
		hasMusicCategory      bool
		hasExactMusicCategory bool
		warning               string
	}

	results := make([]provResult, len(enabled))
	var provWG sync.WaitGroup
	for provIdx, prov := range enabled {
		provWG.Add(1)
		go func(idx int, p config.ProviderItem) {
			defer provWG.Done()
			client, err := getClientForProvider(p)
			if err != nil {
				results[idx].warning = fmt.Sprintf("%s: %v", p.Name, err)
				return
			}

			prefix := ""
			if len(enabled) > 1 {
				prefix = fmt.Sprintf("[%s] ", p.Name)
			}

			var catWG sync.WaitGroup
			catWG.Add(3)

			go func() {
				defer catWG.Done()
				live, err := client.GetLiveCategories()
				if err != nil {
					return
				}
				items := make([]adminCatItem, 0, len(live))
				for _, cat := range live {
					if IsMusicCategoryName(cat.Name) {
						results[idx].hasMusicCategory = true
					}
					if strings.EqualFold(strings.TrimSpace(cat.Name), VirtualMusicCategoryName) {
						results[idx].hasExactMusicCategory = true
					}
					items = append(items, adminCatItem{
						ID:   encodeAdminCatID(idx, cat.ID),
						Name: prefix + cat.Name,
					})
				}
				results[idx].live = items
			}()

			go func() {
				defer catWG.Done()
				vod, err := client.GetVideoOnDemandCategories()
				if err != nil {
					return
				}
				items := make([]adminCatItem, 0, len(vod))
				for _, cat := range vod {
					items = append(items, adminCatItem{
						ID:   encodeAdminCatID(idx, cat.ID),
						Name: prefix + cat.Name,
					})
				}
				results[idx].vod = items
			}()

			go func() {
				defer catWG.Done()
				series, err := client.GetSeriesCategories()
				if err != nil {
					return
				}
				items := make([]adminCatItem, 0, len(series))
				for _, cat := range series {
					items = append(items, adminCatItem{
						ID:   encodeAdminCatID(idx, cat.ID),
						Name: prefix + cat.Name,
					})
				}
				results[idx].series = items
			}()

			catWG.Wait()
		}(provIdx, prov)
	}
	provWG.Wait()

	var baseLive []adminCatItem
	var allVod []adminCatItem
	var allSeries []adminCatItem
	var warnings []string
	hasMusicCategory := false
	hasExactMusicCategory := false

	for _, r := range results {
		if r.warning != "" {
			warnings = append(warnings, r.warning)
		}
		baseLive = append(baseLive, r.live...)
		allVod = append(allVod, r.vod...)
		allSeries = append(allSeries, r.series...)
		if r.hasMusicCategory {
			hasMusicCategory = true
		}
		if r.hasExactMusicCategory {
			hasExactMusicCategory = true
		}
	}

	if len(warnings) == 0 {
		adminCategoriesCacheMu.Lock()
		adminCategoriesCache = &adminCategoriesCacheEntry{
			live:                  baseLive,
			vod:                   allVod,
			series:                allSeries,
			hasMusicCategory:      hasMusicCategory,
			hasExactMusicCategory: hasExactMusicCategory,
			fetchedAt:             time.Now(),
		}
		adminCategoriesCacheMu.Unlock()
	}

	allLive := make([]adminCatItem, len(baseLive))
	copy(allLive, baseLive)
	if hasMusicCategory && !hasExactMusicCategory {
		allLive = append(allLive, adminCatItem{
			ID:   VirtualMusicCategoryID,
			Name: VirtualMusicCategoryName,
		})
	}

	if c.ProxyConfig != nil && c.ProxyConfig.Filters != nil && len(c.ProxyConfig.Filters.GetCustomMusicChannels()) > 0 {
		allLive = append(allLive, adminCatItem{
			ID:   VirtualInternetMusicCategoryID,
			Name: VirtualInternetMusicCategoryName,
		})
	}

	res := gin.H{
		"live":       allLive,
		"vod":        allVod,
		"series":     allSeries,
		"filters":    filtersData,
		"active_url": c.XtreamBaseURL,
	}
	if len(warnings) > 0 {
		res["warnings"] = warnings
	}

	ctx.JSON(http.StatusOK, res)
}

func (c *Config) adminGetProviders(ctx *gin.Context) {
	provs := c.ProxyConfig.Provider.GetProviders()
	if len(provs) == 0 {
		provs = c.GetEnabledProvidersOrFallback()
	}
	if provs == nil {
		provs = []config.ProviderItem{}
	}
	ctx.JSON(http.StatusOK, gin.H{
		"providers": provs,
	})
}

func (c *Config) adminSaveProviders(ctx *gin.Context) {
	var payload struct {
		Providers []config.ProviderItem `json:"providers"`
	}
	if err := ctx.BindJSON(&payload); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid json payload: " + err.Error()})
		return
	}

	data := c.ProxyConfig.Provider.GetData()
	data.Providers = payload.Providers
	if err := c.ProxyConfig.Provider.Save(data); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Sync top-level active provider settings
	data = c.ProxyConfig.Provider.GetData()
	c.ProxyConfig.XtreamBaseURL = data.XtreamBaseURL
	c.ProxyConfig.BackupURLs = data.BackupURLs
	c.ProxyConfig.XtreamUser = config.CredentialString(data.XtreamUser)
	c.ProxyConfig.XtreamPassword = config.CredentialString(data.XtreamPassword)
	c.ProxyConfig.Referer = data.Referer
	c.ProxyConfig.UserAgent = data.UserAgent

	if data.XtreamBaseURL != "" {
		if u, err := url.Parse(data.XtreamBaseURL); err == nil {
			c.baseStreamURL = u
		}
	}

	// Clear caches
	invalidateAdminCategoriesCache()
	if c.metadataCache != nil {
		c.metadataCache.Clear()
	}
	if c.xmltvCache != nil {
		c.xmltvCache.Clear()
	}
	xtreamM3uCacheLock.Lock()
	xtreamM3uCache = make(map[string]cacheMeta)
	xtreamM3uCacheLock.Unlock()

	ctx.JSON(http.StatusOK, gin.H{
		"status":    "success",
		"message":   "Providers saved and synced successfully",
		"providers": data.Providers,
	})
}

type providerSummaryResult struct {
	ID      string          `json:"id"`
	Name    string          `json:"name"`
	Online  bool            `json:"online"`
	Results []urlTestResult `json:"results"`
}

func (c *Config) adminTestProviders(ctx *gin.Context) {
	var payload struct {
		Providers []config.ProviderItem `json:"providers"`
	}
	_ = ctx.BindJSON(&payload)

	providersToTest := payload.Providers
	if len(providersToTest) == 0 {
		providersToTest = c.ProxyConfig.Provider.GetProviders()
	}
	if len(providersToTest) == 0 {
		providersToTest = c.GetEnabledProvidersOrFallback()
	}

	type urlTestTask struct {
		providerIndex int
		resultIndex   int
		provider      config.ProviderItem
		targetURL     string
	}

	summaries := make([]providerSummaryResult, len(providersToTest))
	tasks := make([]urlTestTask, 0)
	for providerIndex, provider := range providersToTest {
		var urlsToTest []string
		seen := make(map[string]bool)
		primaryClean := config.CleanURL(provider.XtreamBaseURL)
		if primaryClean != "" {
			urlsToTest = append(urlsToTest, primaryClean)
			seen[primaryClean] = true
		}
		for _, backupURL := range provider.BackupURLs {
			cleanURL := config.CleanURL(backupURL)
			if cleanURL != "" && !seen[cleanURL] {
				urlsToTest = append(urlsToTest, cleanURL)
				seen[cleanURL] = true
			}
		}

		summaries[providerIndex] = providerSummaryResult{
			ID:      provider.ID,
			Name:    provider.Name,
			Results: make([]urlTestResult, len(urlsToTest)),
		}
		for resultIndex, targetURL := range urlsToTest {
			tasks = append(tasks, urlTestTask{
				providerIndex: providerIndex,
				resultIndex:   resultIndex,
				provider:      provider,
				targetURL:     targetURL,
			})
		}
	}

	const testStartInterval = 200 * time.Millisecond
	var lastStartedAt time.Time
	for _, task := range tasks {
		if ctx.Request.Context().Err() != nil {
			break
		}
		if !lastStartedAt.IsZero() {
			if wait := testStartInterval - time.Since(lastStartedAt); wait > 0 {
				time.Sleep(wait)
			}
		}
		lastStartedAt = time.Now()

		provider := task.provider
		start := time.Now()
		userAgent := provider.UserAgent
		if userAgent == "" {
			userAgent = c.GetUpstreamUserAgent()
		}

		client, err := xtreamapi.New(provider.XtreamUser, provider.XtreamPassword, task.targetURL, userAgent, provider.Referer)
		latency := time.Since(start).Milliseconds()
		if err != nil {
			summaries[task.providerIndex].Results[task.resultIndex] = urlTestResult{
				URL: task.targetURL, Online: false, LatencyMs: latency,
				Message: fmt.Sprintf("Failed: %v", err),
			}
			continue
		}

		liveCats, err := client.GetLiveCategories()
		if err != nil {
			summaries[task.providerIndex].Results[task.resultIndex] = urlTestResult{
				URL: task.targetURL, Online: false, LatencyMs: latency,
				Message: fmt.Sprintf("Auth ok, category fetch error: %v", err),
			}
			continue
		}

		expDateStr := ""
		if client.UserInfo.ExpDate != nil && !client.UserInfo.ExpDate.IsZero() {
			expDateStr = client.UserInfo.ExpDate.Time.Format("2006-01-02")
		}
		maxConnStr := fmt.Sprintf("%d", client.UserInfo.MaxConnections)

		summaries[task.providerIndex].Results[task.resultIndex] = urlTestResult{
			URL: task.targetURL, Online: true, LatencyMs: latency,
			CategoriesCount: len(liveCats),
			Message:         fmt.Sprintf("Online! %d live categories", len(liveCats)),
			Status:          client.UserInfo.Status,
			ExpDate:         expDateStr,
			MaxConnections:  maxConnStr,
			ServerURL:       client.ServerInfo.URL,
		}
	}

	for providerIndex := range summaries {
		for _, result := range summaries[providerIndex].Results {
			if result.Online {
				summaries[providerIndex].Online = true
				break
			}
		}
	}

	ctx.JSON(http.StatusOK, gin.H{
		"providers": summaries,
	})
}

func (c *Config) adminSaveFilters(ctx *gin.Context) {
	var payload config.FilterData
	if err := ctx.BindJSON(&payload); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid json payload"})
		return
	}

	if err := c.ProxyConfig.Filters.Save(payload); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Invalidate category caches and metadata caches so new filters apply immediately
	clearAllClientCaches()
	if c.metadataCache != nil {
		c.metadataCache.Clear()
	}
	if c.xmltvCache != nil {
		c.xmltvCache.Clear()
	}
	xtreamM3uCacheLock.Lock()
	xtreamM3uCache = make(map[string]cacheMeta)
	xtreamM3uCacheLock.Unlock()

	ctx.JSON(http.StatusOK, gin.H{"status": "success"})
}

func (c *Config) invalidatePlaylistCaches() {
	clearAllClientCaches()
	if c.metadataCache != nil {
		c.metadataCache.Clear()
	}
	if c.xmltvCache != nil {
		c.xmltvCache.Clear()
	}
	xtreamM3uCacheLock.Lock()
	xtreamM3uCache = make(map[string]cacheMeta)
	xtreamM3uCacheLock.Unlock()
}

var m3uAttrRe = regexp.MustCompile(`([a-zA-Z0-9_-]+)="([^"]*)"`)

func parseM3UMusicChannels(content string) []config.CustomMusicChannel {
	lines := strings.Split(strings.ReplaceAll(content, "\r\n", "\n"), "\n")
	var channels []config.CustomMusicChannel
	var pending *config.CustomMusicChannel
	hasExtInf := false

	for _, rawLine := range lines {
		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "#EXTINF:") {
			hasExtInf = true
			ch := &config.CustomMusicChannel{}
			metaPart := strings.TrimPrefix(line, "#EXTINF:")
			// Title is after the last comma outside quotes, or simplest: after comma following attributes
			if idx := strings.LastIndex(metaPart, ","); idx >= 0 {
				ch.Name = config.CleanCustomMusicChannelName(metaPart[idx+1:])
				metaPart = metaPart[:idx]
			}
			for _, m := range m3uAttrRe.FindAllStringSubmatch(metaPart, -1) {
				key := strings.ToLower(strings.TrimSpace(m[1]))
				val := strings.TrimSpace(m[2])
				switch key {
				case "tvg-id":
					ch.EPGID = val
				case "tvg-logo":
					ch.Logo = val
				case "tvg-name":
					if ch.Name == "" {
						ch.Name = config.CleanCustomMusicChannelName(val)
					}
				}
			}
			pending = ch
			continue
		}
		if strings.HasPrefix(line, "#") {
			continue
		}

		lower := strings.ToLower(line)
		if !strings.HasPrefix(lower, "http://") && !strings.HasPrefix(lower, "https://") {
			pending = nil
			continue
		}

		if pending != nil {
			pending.URL = line
			if pending.Name == "" {
				pending.Name = deriveNameFromStreamURL(line)
			}
			channels = append(channels, *pending)
			pending = nil
		} else if !hasExtInf {
			channels = append(channels, config.CustomMusicChannel{
				Name: deriveNameFromStreamURL(line),
				URL:  line,
			})
		}
	}
	return channels
}

func deriveNameFromStreamURL(rawURL string) string {
	u, err := url.Parse(rawURL)
	if err != nil {
		return "Music Stream"
	}
	base := path.Base(strings.TrimSuffix(u.Path, "/"))
	if base == "" || base == "." || base == "/" {
		return u.Host
	}
	ext := path.Ext(base)
	name := strings.TrimSuffix(base, ext)
	name = strings.ReplaceAll(name, "_", " ")
	name = strings.ReplaceAll(name, "-", " ")
	name = strings.TrimSpace(name)
	if name == "" {
		return u.Host
	}
	return name
}

func (c *Config) adminGetCustomMusicChannels(ctx *gin.Context) {
	if c.ProxyConfig == nil || c.ProxyConfig.Filters == nil {
		ctx.JSON(http.StatusOK, gin.H{"channels": []config.CustomMusicChannel{}})
		return
	}
	list := c.ProxyConfig.Filters.GetCustomMusicChannels()
	if list == nil {
		list = []config.CustomMusicChannel{}
	}
	ctx.JSON(http.StatusOK, gin.H{"channels": list})
}

func (c *Config) adminImportMusicM3U(ctx *gin.Context) {
	if c.ProxyConfig == nil || c.ProxyConfig.Filters == nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "filters store not initialized"})
		return
	}

	var content string
	if fh, err := ctx.FormFile("file"); err == nil && fh != nil {
		if fh.Size > 10*1024*1024 {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "file too large (max 10 MB)"})
			return
		}
		f, errOpen := fh.Open()
		if errOpen != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "failed to read uploaded file: " + errOpen.Error()})
			return
		}
		defer f.Close()
		b, errRead := ioutil.ReadAll(io.LimitReader(f, 10*1024*1024))
		if errRead != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "failed to read uploaded file: " + errRead.Error()})
			return
		}
		content = string(b)
	} else {
		var payload struct {
			Content string `json:"content"`
		}
		if errBind := ctx.ShouldBindJSON(&payload); errBind == nil {
			content = payload.Content
		}
	}

	if strings.TrimSpace(content) == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "empty playlist file"})
		return
	}

	parsed := parseM3UMusicChannels(content)
	if len(parsed) == 0 {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "no valid http/https stream entries found in file"})
		return
	}

	added, total, err := c.ProxyConfig.Filters.AddCustomMusicChannels(parsed)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "failed to save custom music channels: " + err.Error()})
		return
	}

	c.invalidatePlaylistCaches()

	ctx.JSON(http.StatusOK, gin.H{
		"status": "ok",
		"parsed": len(parsed),
		"added":  added,
		"total":  total,
	})
}

func (c *Config) adminClearCustomMusicChannels(ctx *gin.Context) {
	if c.ProxyConfig == nil || c.ProxyConfig.Filters == nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "filters store not initialized"})
		return
	}
	if err := c.ProxyConfig.Filters.ClearCustomMusicChannels(); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.invalidatePlaylistCaches()
	ctx.JSON(http.StatusOK, gin.H{"status": "ok"})
}

func (c *Config) adminDeleteMusicChannel(ctx *gin.Context) {
	id := strings.TrimSpace(ctx.Param("id"))
	if id == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "missing channel id"})
		return
	}
	if c.ProxyConfig == nil || c.ProxyConfig.Filters == nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "filters store not initialized"})
		return
	}
	if removed, err := c.ProxyConfig.Filters.RemoveCustomMusicChannel(id); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	} else if removed {
		c.invalidatePlaylistCaches()
		ctx.JSON(http.StatusOK, gin.H{"status": "ok", "removed_custom_id": id})
		return
	}
	if err := c.ProxyConfig.Filters.ExcludeMusicChannel(id); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.invalidatePlaylistCaches()

	ctx.JSON(http.StatusOK, gin.H{"status": "ok", "excluded_id": id})
}

func (c *Config) adminGetProvider(ctx *gin.Context) {
	data := c.ProxyConfig.Provider.GetData()
	ctx.JSON(http.StatusOK, gin.H{
		"xtream_base_url": data.XtreamBaseURL,
		"backup_urls":     data.BackupURLs,
		"xtream_user":     data.XtreamUser,
		"xtream_password": data.XtreamPassword,
		"referer":         data.Referer,
		"user_agent":      data.UserAgent,
	})
}

func (c *Config) adminSaveProvider(ctx *gin.Context) {
	var payload config.ProviderData
	if err := ctx.BindJSON(&payload); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid json payload"})
		return
	}

	payload.XtreamBaseURL = strings.TrimRight(strings.TrimSpace(payload.XtreamBaseURL), "/")
	payload.XtreamUser = strings.TrimSpace(payload.XtreamUser)
	payload.XtreamPassword = strings.TrimSpace(payload.XtreamPassword)

	// Clean backup URLs
	var cleanedBackups []string
	seen := make(map[string]bool)
	seen[payload.XtreamBaseURL] = true

	for _, u := range payload.BackupURLs {
		cu := strings.TrimRight(strings.TrimSpace(u), "/")
		if cu != "" && !seen[cu] {
			seen[cu] = true
			cleanedBackups = append(cleanedBackups, cu)
		}
	}
	payload.BackupURLs = cleanedBackups

	// Automatically use provider URL as referer if referer is empty
	payload.Referer = strings.TrimRight(strings.TrimSpace(payload.Referer), "/")
	if payload.Referer == "" && payload.XtreamBaseURL != "" {
		payload.Referer = payload.XtreamBaseURL
	}

	payload.UserAgent = strings.TrimSpace(payload.UserAgent)
	if payload.UserAgent == "" {
		payload.UserAgent = config.DefaultUserAgent
	}

	if len(payload.Providers) == 0 {
		existing := c.ProxyConfig.Provider.GetProviders()
		if len(existing) > 0 {
			existing[0].XtreamBaseURL = payload.XtreamBaseURL
			existing[0].BackupURLs = payload.BackupURLs
			existing[0].XtreamUser = payload.XtreamUser
			existing[0].XtreamPassword = payload.XtreamPassword
			existing[0].Referer = payload.Referer
			existing[0].UserAgent = payload.UserAgent
			payload.Providers = existing
		}
	}

	if err := c.ProxyConfig.Provider.Save(payload); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.ProxyConfig.XtreamBaseURL = payload.XtreamBaseURL
	c.ProxyConfig.BackupURLs = payload.BackupURLs
	c.ProxyConfig.XtreamUser = config.CredentialString(payload.XtreamUser)
	c.ProxyConfig.XtreamPassword = config.CredentialString(payload.XtreamPassword)
	c.ProxyConfig.Referer = payload.Referer
	c.ProxyConfig.UserAgent = payload.UserAgent

	if payload.XtreamBaseURL != "" {
		if u, err := url.Parse(payload.XtreamBaseURL); err == nil {
			c.baseStreamURL = u
		}
	}

	// Clear metadata and xmltv caches
	if c.metadataCache != nil {
		c.metadataCache.Clear()
	}
	if c.xmltvCache != nil {
		c.xmltvCache.Clear()
	}

	ctx.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "Provider settings and backup URLs saved successfully",
	})
}

type urlTestResult struct {
	URL             string `json:"url"`
	Online          bool   `json:"online"`
	LatencyMs       int64  `json:"latency_ms"`
	Message         string `json:"message"`
	CategoriesCount int    `json:"categories_count,omitempty"`
	Status          string `json:"status,omitempty"`
	ExpDate         string `json:"exp_date,omitempty"`
	MaxConnections  string `json:"max_connections,omitempty"`
	ServerURL       string `json:"server_url,omitempty"`
}

func (c *Config) adminTestProvider(ctx *gin.Context) {
	var payload config.ProviderData
	if err := ctx.BindJSON(&payload); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid json payload"})
		return
	}

	primaryURL := config.CleanURL(payload.XtreamBaseURL)
	user := strings.TrimSpace(payload.XtreamUser)
	pass := strings.TrimSpace(payload.XtreamPassword)

	if primaryURL == "" || user == "" || pass == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Provider URL, username, and password are required"})
		return
	}

	// Gather unique list of all URLs to test (Primary + Backups)
	var urlsToTest []string
	seen := make(map[string]bool)

	if primaryURL != "" {
		urlsToTest = append(urlsToTest, primaryURL)
		seen[primaryURL] = true
	}
	for _, b := range payload.BackupURLs {
		cb := config.CleanURL(b)
		if cb != "" && !seen[cb] {
			urlsToTest = append(urlsToTest, cb)
			seen[cb] = true
		}
	}

	results := make([]urlTestResult, len(urlsToTest))

	for idx, targetURL := range urlsToTest {
		if ctx.Request.Context().Err() != nil {
			break
		}

		start := time.Now()
		ref := targetURL
		if payload.Referer != "" && payload.Referer != payload.XtreamBaseURL {
			ref = payload.Referer
		}

		testUA := strings.TrimSpace(payload.UserAgent)
		if testUA == "" {
			testUA = c.GetUpstreamUserAgent()
		}

		client, err := xtreamapi.New(user, pass, targetURL, testUA, ref)
		latency := time.Since(start).Milliseconds()

		if err != nil {
			results[idx] = urlTestResult{
				URL:       targetURL,
				Online:    false,
				LatencyMs: latency,
				Message:   fmt.Sprintf("Connection failed: %v", err),
			}
			continue
		}

		liveCats, err := client.GetLiveCategories()
		if err != nil {
			results[idx] = urlTestResult{
				URL:       targetURL,
				Online:    false,
				LatencyMs: latency,
				Message:   fmt.Sprintf("Auth ok, but category fetch failed: %v", err),
			}
			continue
		}

		expDateStr := ""
		if client.UserInfo.ExpDate != nil && !client.UserInfo.ExpDate.IsZero() {
			expDateStr = client.UserInfo.ExpDate.Time.Format("2006-01-02")
		}
		maxConnStr := fmt.Sprintf("%d", client.UserInfo.MaxConnections)

		results[idx] = urlTestResult{
			URL:             targetURL,
			Online:          true,
			LatencyMs:       latency,
			CategoriesCount: len(liveCats),
			Message:         fmt.Sprintf("Online! Found %d live categories.", len(liveCats)),
			Status:          client.UserInfo.Status,
			ExpDate:         expDateStr,
			MaxConnections:  maxConnStr,
			ServerURL:       client.ServerInfo.URL,
		}
	}

	// Overall success if at least primary or one URL works
	anyOnline := false
	for _, r := range results {
		if r.Online {
			anyOnline = true
			break
		}
	}

	ctx.JSON(http.StatusOK, gin.H{
		"success":    anyOnline,
		"active_url": primaryURL,
		"results":    results,
	})
}

func (c *Config) adminRotateProvider(ctx *gin.Context) {
	var body struct {
		ProviderID string `json:"provider_id"`
		URL        string `json:"url"`
	}
	ctx.BindJSON(&body)

	target := config.CleanURL(body.URL)
	if target != "" {
		c.RotateProviderToURL(body.ProviderID, target)
		ctx.JSON(http.StatusOK, gin.H{
			"status":     "success",
			"active_url": c.XtreamBaseURL,
			"message":    fmt.Sprintf("Switched active server to %s", target),
		})
		return
	}

	// If no specific URL requested, rotate to next
	nextURL, rotated := c.ProxyConfig.Provider.RotateToNext()
	if !rotated {
		ctx.JSON(http.StatusOK, gin.H{
			"status":     "warning",
			"active_url": c.XtreamBaseURL,
			"message":    "No other backup URLs configured in pool",
		})
		return
	}

	c.RotateToURL(nextURL)
	ctx.JSON(http.StatusOK, gin.H{
		"status":     "success",
		"active_url": c.XtreamBaseURL,
		"message":    fmt.Sprintf("Rotated active provider to %s", c.XtreamBaseURL),
	})
}

// AdminUserView provides user info along with live active connection stats.
type AdminUserView struct {
	config.UserItem
	ActiveConnections int               `json:"active_connections"`
	ActiveSlots       []config.UserSlot `json:"active_slots"`
}

func (c *Config) adminGetUsers(ctx *gin.Context) {
	if c.userManager == nil {
		ctx.JSON(http.StatusOK, gin.H{"users": []AdminUserView{}})
		return
	}

	users := c.userManager.GetUsers()
	allSlots := c.userManager.GetAllActiveSlots()
	result := make([]AdminUserView, len(users))

	for i, u := range users {
		slots := allSlots[u.Username]
		if slots == nil {
			slots = []config.UserSlot{}
		}
		result[i] = AdminUserView{
			UserItem:          u,
			ActiveConnections: len(slots),
			ActiveSlots:       slots,
		}
	}

	ctx.JSON(http.StatusOK, gin.H{
		"users":        result,
		"default_user": c.User.String(),
	})
}

func (c *Config) adminSaveUsers(ctx *gin.Context) {
	if c.userManager == nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "user manager not initialized"})
		return
	}

	bodyBytes, err := ioutil.ReadAll(ctx.Request.Body)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	// Try single user
	var single config.UserItem
	if err := json.Unmarshal(bodyBytes, &single); err == nil && single.Username != "" {
		users := c.userManager.GetUsers()
		updated := false

		if single.ID != "" {
			for i, u := range users {
				if u.ID == single.ID {
					users[i].Username = single.Username
					if single.Password != "" {
						users[i].Password = single.Password
					}
					users[i].MaxConnections = single.MaxConnections
					users[i].Enabled = single.Enabled
					updated = true
					break
				}
			}
		}

		if !updated {
			for _, u := range users {
				if u.Username == single.Username {
					ctx.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("Username '%s' already exists", single.Username)})
					return
				}
			}
			if single.ID == "" {
				single.ID = fmt.Sprintf("user_%d", time.Now().UnixNano())
			}
			if single.CreatedAt.IsZero() {
				single.CreatedAt = time.Now()
			}
			users = append(users, single)
		}

		if err := c.userManager.Save(users); err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		ctx.JSON(http.StatusOK, gin.H{"status": "success", "message": "User saved successfully"})
		return
	}

	// Try list of users
	var list []config.UserItem
	if err := json.Unmarshal(bodyBytes, &list); err == nil {
		if err := c.userManager.Save(list); err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		ctx.JSON(http.StatusOK, gin.H{"status": "success", "message": "Users saved successfully"})
		return
	}

	ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid JSON format"})
}

func (c *Config) adminDeleteUser(ctx *gin.Context) {
	if c.userManager == nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "user manager not initialized"})
		return
	}
	id := ctx.Param("id")
	if id == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "user id required"})
		return
	}

	users := c.userManager.GetUsers()
	filtered := make([]config.UserItem, 0, len(users))
	found := false
	for _, u := range users {
		if u.ID == id {
			found = true
			continue
		}
		filtered = append(filtered, u)
	}

	if !found {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
		return
	}

	if err := c.userManager.Save(filtered); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"status": "success", "message": "User deleted successfully"})
}

type ActiveStreamSession struct {
	Username     string    `json:"username"`
	IP           string    `json:"ip"`
	StreamID     string    `json:"stream_id"`
	StreamURL    string    `json:"stream_url"`
	StreamType   string    `json:"stream_type,omitempty"`
	ChannelName  string    `json:"channel_name,omitempty"`
	ProgramTitle string    `json:"program_title,omitempty"`
	Icon         string    `json:"icon,omitempty"`
	StartedAt    time.Time `json:"started_at"`
	Duration     string    `json:"duration"`
}

func inferActiveStreamType(streamURL, metaType string) string {
	lower := strings.ToLower(strings.TrimSpace(streamURL))
	switch {
	case strings.HasPrefix(lower, "/movie/"):
		return "movie"
	case strings.HasPrefix(lower, "/series/"):
		return "series"
	case strings.HasPrefix(lower, "/live/"), strings.HasPrefix(lower, "/timeshift/"):
		return "live"
	}
	if metaType == "series_episode" {
		return "series"
	}
	if metaType != "" {
		return metaType
	}
	return "live"
}

func cleanActiveStreamID(rawID string) string {
	base := path.Base(strings.TrimSpace(rawID))
	ext := path.Ext(base)
	return strings.TrimSuffix(base, ext)
}

func (c *Config) resolveLiveSessionEPG(streamID string, meta StreamRoutingTarget) (string, string) {
	if c == nil || c.epgEnricher == nil {
		return "", ""
	}
	cleanID := cleanActiveStreamID(streamID)
	origID := meta.OriginalID
	if origID == "" {
		origID = cleanID
	}
	virtualID := meta.VirtualID
	if virtualID == "" {
		virtualID = cleanID
	}
	epgID := c.epgEnricher.ResolveChannelEPGIDForIDs(origID, virtualID, meta.Name, meta.EPGChannelID, meta.CategoryGroup)
	sourceID := c.epgEnricher.GetCustomMappingSourceForIDs(origID, virtualID, meta.Name)
	progs := c.epgEnricher.LookupProgrammesFromSource(meta.Name, epgID, sourceID)
	if len(progs) == 0 && sourceID != "" {
		progs = c.epgEnricher.LookupProgrammes(meta.Name, epgID)
	}
	now := time.Now()
	title := ""
	for i := range progs {
		p := progs[i]
		if !now.Before(p.Start) && now.Before(p.End) && !IsPlaceholderEPGTitle(p.Title) {
			title = strings.TrimSpace(p.Title)
			break
		}
	}
	icon := ""
	if meta.Icon == "" && epgID != "" {
		icon = c.epgEnricher.GetChannelIcon(epgID)
	}
	return title, icon
}

func (c *Config) resolveMovieSessionMetadataFallback(streamID string, meta StreamRoutingTarget) StreamRoutingTarget {
	cleanID := cleanActiveStreamID(streamID)
	if cleanID == "" {
		return meta
	}
	if _, alreadyTried := c.vodMetadataTried.LoadOrStore(cleanID, true); alreadyTried {
		return meta
	}
	targetProv, origID := c.ResolveTargetStream("movie", cleanID)
	origClean := cleanActiveStreamID(origID)
	if origClean == "" {
		return meta
	}
	client, err := getClientForProvider(targetProv)
	if err != nil {
		return meta
	}
	q := url.Values{}
	q.Set("vod_id", origClean)
	resp, _, err := client.Action(c.ProxyConfig, "get_vod_info", q)
	if err != nil {
		return meta
	}
	movieName, movieIcon := extractVODInfoMetadata(resp)
	if movieName != "" || movieIcon != "" {
		meta.ProviderIndex = c.FindProviderIndex(targetProv)
		meta.VirtualID = cleanID
		meta.OriginalID = origClean
		meta.StreamType = "movie"
		if movieName != "" {
			meta.Name = movieName
		}
		if movieIcon != "" {
			meta.Icon = movieIcon
		}
		c.RegisterStreamTarget(cleanID, meta)
	}
	return meta
}

func (c *Config) adminGetStreams(ctx *gin.Context) {
	var sessions []ActiveStreamSession
	if c.userManager != nil {
		allSlots := c.userManager.GetAllActiveSlots()
		for user, slots := range allSlots {
			for _, sl := range slots {
				dur := time.Since(sl.StartedAt).Truncate(time.Second).String()
				urlType := inferActiveStreamType(sl.StreamURL, "")
				var meta StreamRoutingTarget
				var found bool
				if urlType == "series" {
					meta, found = c.LookupStreamMetadataByType("series_episode", sl.StreamID)
					if !found {
						meta, found = c.LookupStreamMetadataByType("series", sl.StreamID)
					}
				} else {
					meta, found = c.LookupStreamMetadataByType(urlType, sl.StreamID)
				}
				if !found {
					meta, _ = c.LookupStreamMetadata(sl.StreamID)
				}
				streamType := inferActiveStreamType(sl.StreamURL, meta.StreamType)
				if streamType == "live" && meta.Name == "" {
					c.EnsureLiveStreamMetadataLoaded()
					if refreshed, ok := c.LookupStreamMetadataByType("live", sl.StreamID); ok {
						meta = refreshed
					}
				} else if streamType == "movie" && (meta.Name == "" || meta.Icon == "") {
					meta = c.resolveMovieSessionMetadataFallback(sl.StreamID, meta)
				}

				channelName := meta.Name
				programTitle := ""
				icon := meta.Icon

				switch streamType {
				case "live":
					epgTitle, epgIcon := c.resolveLiveSessionEPG(sl.StreamID, meta)
					programTitle = epgTitle
					if icon == "" {
						icon = epgIcon
					}
				case "series":
					if meta.SeriesName != "" {
						channelName = meta.SeriesName
					}
					programTitle = meta.EpisodeTitle
					if channelName == "" && programTitle != "" {
						channelName = programTitle
						programTitle = ""
					}
				}

				sessions = append(sessions, ActiveStreamSession{
					Username:     user,
					IP:           sl.IP,
					StreamID:     sl.StreamID,
					StreamURL:    sl.StreamURL,
					StreamType:   streamType,
					ChannelName:  channelName,
					ProgramTitle: programTitle,
					Icon:         icon,
					StartedAt:    sl.StartedAt,
					Duration:     dur,
				})
			}
		}
	}
	if sessions == nil {
		sessions = []ActiveStreamSession{}
	} else {
		sort.Slice(sessions, func(i, j int) bool {
			if !sessions[i].StartedAt.Equal(sessions[j].StartedAt) {
				return sessions[i].StartedAt.Before(sessions[j].StartedAt)
			}
			if sessions[i].Username != sessions[j].Username {
				return sessions[i].Username < sessions[j].Username
			}
			if sessions[i].IP != sessions[j].IP {
				return sessions[i].IP < sessions[j].IP
			}
			return sessions[i].StreamID < sessions[j].StreamID
		})
	}

	var relays []ActiveStreamInfo
	if c.streamHub != nil {
		relays = c.streamHub.GetActiveStreamsInfo()
	}
	if relays == nil {
		relays = []ActiveStreamInfo{}
	}

	totalRelayViewers := 0
	for _, r := range relays {
		totalRelayViewers += r.Viewers
	}

	ctx.JSON(http.StatusOK, gin.H{
		"streams":             sessions,
		"total_streams":       len(sessions),
		"relays":              relays,
		"total_relays":        len(relays),
		"total_relay_viewers": totalRelayViewers,
		"relay_enabled":       c.IsSharedStreamEnabled(),
		"pass_original_ua":    c.IsPassOriginalUserAgent(),
	})
}

func isPrivateIP(ip net.IP) bool {
	return ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsUnspecified()
}

func isPrivateOrLocalHost(host string) bool {
	h := strings.TrimSpace(strings.ToLower(host))
	if h == "" || h == "localhost" || strings.HasSuffix(h, ".localhost") || strings.HasSuffix(h, ".local") {
		return true
	}
	if ip := net.ParseIP(h); ip != nil {
		return isPrivateIP(ip)
	}
	ips, err := net.LookupIP(h)
	if err != nil {
		return true
	}
	for _, ip := range ips {
		if isPrivateIP(ip) {
			return true
		}
	}
	return false
}

func (c *Config) adminMediaProxy(ctx *gin.Context) {
	rawURL := strings.TrimSpace(ctx.Query("url"))
	if rawURL == "" {
		ctx.Status(http.StatusBadRequest)
		return
	}
	parsed, err := url.Parse(rawURL)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Hostname() == "" {
		ctx.Status(http.StatusBadRequest)
		return
	}
	if isPrivateOrLocalHost(parsed.Hostname()) {
		ctx.Status(http.StatusForbidden)
		return
	}

	reqCtx, cancel := context.WithTimeout(ctx.Request.Context(), 8*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, parsed.String(), nil)
	if err != nil {
		ctx.Status(http.StatusBadRequest)
		return
	}
	ua := c.GetUpstreamUserAgent()
	if ua == "" {
		ua = "Mozilla/5.0"
	}
	req.Header.Set("User-Agent", ua)
	req.Header.Set("Accept", "image/avif,image/webp,image/apng,image/*,*/*;q=0.8")

	client := &http.Client{
		Timeout: 8 * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 5 {
				return fmt.Errorf("stopped after 5 redirects")
			}
			if isPrivateOrLocalHost(req.URL.Hostname()) {
				return fmt.Errorf("redirect to private host blocked")
			}
			return nil
		},
	}
	if c.httpClient != nil && c.httpClient.Transport != nil {
		client.Transport = c.httpClient.Transport
	}
	resp, err := client.Do(req)
	if err != nil {
		ctx.Status(http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		ctx.Status(http.StatusBadGateway)
		return
	}

	const maxMediaBytes = 5 * 1024 * 1024
	data, err := ioutil.ReadAll(io.LimitReader(resp.Body, maxMediaBytes+1))
	if err != nil || len(data) == 0 || len(data) > maxMediaBytes {
		ctx.Status(http.StatusBadGateway)
		return
	}

	contentType := strings.TrimSpace(resp.Header.Get("Content-Type"))
	if !strings.HasPrefix(strings.ToLower(contentType), "image/") {
		detected := http.DetectContentType(data)
		if !strings.HasPrefix(strings.ToLower(detected), "image/") {
			ctx.Status(http.StatusUnsupportedMediaType)
			return
		}
		contentType = detected
	}

	ctx.Header("Cache-Control", "public, max-age=3600")
	ctx.Header("X-Content-Type-Options", "nosniff")
	ctx.Data(http.StatusOK, contentType, data)
}

func (c *Config) adminGetStreamRelay(ctx *gin.Context) {
	enabled := c.IsSharedStreamEnabled()
	mode := "direct"
	if enabled {
		mode = "shared"
	}
	ctx.JSON(http.StatusOK, gin.H{
		"enabled": enabled,
		"mode":    mode,
	})
}

func (c *Config) adminSaveStreamRelay(ctx *gin.Context) {
	var req struct {
		Enabled bool `json:"enabled"`
	}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request payload: " + err.Error()})
		return
	}

	if c.ProxyConfig != nil && c.ProxyConfig.Provider != nil {
		if err := c.ProxyConfig.Provider.SetStreamRelayEnabled(req.Enabled); err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save stream relay setting: " + err.Error()})
			return
		}
	}

	modeStr := "Direct 1:1 Streaming"
	if req.Enabled {
		modeStr = "Smart Shared Stream Relay (Multiplexing)"
	}
	log.Printf("[iptv-proxy] Streaming mode updated: %s", modeStr)

	ctx.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"enabled": req.Enabled,
		"message": fmt.Sprintf("Streaming mode switched to: %s", modeStr),
	})
}

func (c *Config) adminInspectStream(ctx *gin.Context) {
	streamType := ctx.Param("type")
	if streamType == "" {
		streamType = ctx.DefaultQuery("stream_type", "live")
	}
	streamID := ctx.Param("id")
	if streamID == "" {
		streamID = ctx.Query("stream_id")
	}
	rawURL := ctx.Query("url")
	if rawURL != "" {
		checkPath := rawURL
		if parsedP, errP := url.Parse(rawURL); errP == nil && parsedP.Path != "" {
			checkPath = parsedP.Path
		}
		trimmed := strings.Trim(checkPath, "/")
		parts := strings.Split(trimmed, "/")
		if len(parts) >= 2 {
			if parts[0] == "live" || parts[0] == "movie" || parts[0] == "series" {
				streamType = parts[0]
				if streamID == "" {
					streamID = parts[len(parts)-1]
				}
			}
		} else if len(parts) == 1 && streamID == "" {
			streamID = parts[0]
		}
	}

	rawID := streamID
	for _, sfx := range []string{".ts", ".m3u8", ".mp4", ".mkv", ".avi", ".webm"} {
		rawID = strings.TrimSuffix(rawID, sfx)
	}

	if rawID == "" && rawURL == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Missing stream_id or url parameter"})
		return
	}

	if streamType == "live" {
		if customCh, found := c.getCustomMusicChannel(rawID); found {
			c.streamCustomMusicChannel(ctx, customCh)
			return
		}
	}

	// 1. Live TV streams: try tapping shared relay or direct 1:1 stream in RAM (0 extra provider connections!)
	if streamType == "live" && c.streamHub != nil {
		if c.streamHub.TryAttachExistingRelay(ctx, rawID, streamID, rawURL) {
			return
		}
		if c.streamHub.TryAttachDirectTap(ctx, rawID, streamID, rawURL) {
			return
		}
	}

	// 2. Direct streaming for Movies & Series (VOD with Range support) or fallback for Live TV
	lookupID := streamID
	if lookupID == "" {
		lookupID = rawID
	}
	targetProv, origID := c.ResolveTargetStream(streamType, lookupID)
	base := strings.TrimRight(targetProv.XtreamBaseURL, "/")
	ext := ""
	if !strings.Contains(origID, ".") {
		if streamType == "live" {
			ext = ".ts"
		} else if streamType == "movie" || streamType == "series" {
			ext = ".mp4"
		}
	}
	reqPath := fmt.Sprintf("%s/%s/%s/%s/%s%s", base, streamType, targetProv.XtreamUser, targetProv.XtreamPassword, origID, ext)

	// 3. For MKV movies & series: remux to fragmented MP4 on the fly if ffmpeg is available
	// Matroska (.mkv) is not supported natively by HTML5 <video> in browsers.
	// Remuxing with -c:v copy -c:a aac produces a fragmented MP4 that all browsers play with 0% CPU!
	isMKV := strings.HasSuffix(strings.ToLower(reqPath), ".mkv") || strings.HasSuffix(strings.ToLower(lookupID), ".mkv")
	redactedPath := fmt.Sprintf("%s/%s/***/***/%s%s", base, streamType, origID, ext)
	if (streamType == "movie" || streamType == "series") && isMKV {
		if ffmpegPath, errLook := exec.LookPath("ffmpeg"); errLook == nil {
			log.Printf("[iptv-proxy] Admin Inspector: remuxing MKV to MP4 container via ffmpeg: %s", redactedPath)
			ctx.Header("Content-Type", "video/mp4")
			ctx.Header("Access-Control-Allow-Origin", "*")
			ctx.Header("Cache-Control", "no-cache, no-store")
			ctx.Status(http.StatusOK)

			cmd := exec.CommandContext(ctx.Request.Context(), ffmpegPath,
				"-hide_banner",
				"-loglevel", "error",
				"-i", reqPath,
				"-c:v", "copy",
				"-c:a", "aac",
				"-f", "mp4",
				"-movflags", "frag_keyframe+empty_moov+default_base_moof",
				"pipe:1",
			)
			cmd.Stdout = ctx.Writer
			cmd.Stderr = os.Stderr
			errRun := cmd.Run()
			if errRun == nil {
				return
			}
			log.Printf("[iptv-proxy] ffmpeg remux ended or exited: %v", errRun)
			return
		}
	}

	parsedURL, err := url.Parse(reqPath)
	if err != nil {
		ctx.AbortWithError(http.StatusInternalServerError, err)
		return
	}
	log.Printf("[iptv-proxy] Admin Inspector: streaming %s (%s) -> %s", streamType, lookupID, redactedPath)
	c.xtreamStream(ctx, parsedURL)
}

func (c *Config) adminGetEPGSources(ctx *gin.Context) {
	if c.epgEnricher == nil {
		ctx.JSON(http.StatusOK, gin.H{
			"sources":       []EPGSourceItem{},
			"presets":       BuiltInEPGPresets,
			"is_refreshing": false,
			"progress":      map[string]EPGSourceProgress{},
		})
		return
	}
	c.epgEnricher.CheckWebUpdatesIfStale()
	ctx.JSON(http.StatusOK, gin.H{
		"sources":       c.epgEnricher.GetSourcesWithStats(),
		"presets":       BuiltInEPGPresets,
		"is_refreshing": c.epgEnricher.IsRefreshing(),
		"progress":      c.epgEnricher.GetSourceProgress(),
	})
}

func (c *Config) adminSaveEPGSources(ctx *gin.Context) {
	if c.epgEnricher == nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "EPG enricher not initialized"})
		return
	}

	var payload struct {
		Sources []EPGSourceItem `json:"sources"`
		Name    string          `json:"name"`
		URL     string          `json:"url"`
	}

	if err := ctx.ShouldBindJSON(&payload); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request payload: " + err.Error()})
		return
	}

	if len(payload.Sources) > 0 {
		c.epgEnricher.SaveSources(payload.Sources)
	} else if payload.URL != "" {
		name := payload.Name
		if name == "" {
			name = "Custom EPG"
		}
		c.epgEnricher.AddSource(name, payload.URL)
	}

	ctx.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"sources": c.epgEnricher.GetSources(),
	})
}

func (c *Config) adminDeleteEPGSource(ctx *gin.Context) {
	if c.epgEnricher == nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "EPG enricher not initialized"})
		return
	}
	id := ctx.Param("id")
	deleted := c.epgEnricher.DeleteSource(id)
	ctx.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"deleted": deleted,
		"sources": c.epgEnricher.GetSources(),
	})
}

func (c *Config) adminRefreshEPGSources(ctx *gin.Context) {
	if c.epgEnricher == nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "EPG enricher not initialized"})
		return
	}
	if c.epgEnricher.IsRefreshing() {
		ctx.JSON(http.StatusConflict, gin.H{"error": "An EPG refresh is already in progress, please wait for it to finish."})
		return
	}
	force := ctx.Query("force") == "true" || ctx.Query("force") == "1"
	go c.epgEnricher.RefreshAll(force)
	ctx.JSON(http.StatusOK, gin.H{
		"status":  "refreshing",
		"message": "EPG sources refresh started in background",
	})
}

func (c *Config) adminRefreshEPGSource(ctx *gin.Context) {
	if c.epgEnricher == nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "EPG enricher not initialized"})
		return
	}
	if c.epgEnricher.IsRefreshing() {
		ctx.JSON(http.StatusConflict, gin.H{"error": "An EPG refresh is already in progress, please wait for it to finish."})
		return
	}
	go c.epgEnricher.RefreshSource(ctx.Param("id"))
	ctx.JSON(http.StatusOK, gin.H{"status": "refreshing"})
}

func (c *Config) adminGetEPGChannels(ctx *gin.Context) {
	if c.epgEnricher == nil {
		ctx.JSON(http.StatusOK, gin.H{"channels": []EPGChannel{}})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{
		"channels": c.epgEnricher.GetEPGChannels(),
	})
}

func (c *Config) adminGetEPGChannelOptions(ctx *gin.Context) {
	if c.epgEnricher == nil {
		ctx.JSON(http.StatusOK, gin.H{"channels": []EPGChannelOption{}})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"channels": c.epgEnricher.GetEPGChannelOptions(time.Now())})
}

type adminEPGLiveStream struct {
	Num          interface{} `json:"num,omitempty"`
	Name         string      `json:"name"`
	StreamID     interface{} `json:"stream_id"`
	StreamIcon   string      `json:"stream_icon,omitempty"`
	EPGChannelID string      `json:"epg_channel_id,omitempty"`
	CategoryID   string      `json:"category_id,omitempty"`
}

func slimLiveStreamsFromPayload(raw []byte) ([]byte, bool) {
	var list []map[string]interface{}
	if err := unmarshalJSONUseNumber(raw, &list); err != nil {
		return nil, false
	}
	slim := make([]adminEPGLiveStream, 0, len(list))
	for _, item := range list {
		name := ""
		if n, ok := item["name"]; ok && n != nil {
			name = fmt.Sprint(n)
		}
		epgID := ""
		if ep, ok := item["epg_channel_id"]; ok && ep != nil {
			epgID = fmt.Sprint(ep)
		}
		slim = append(slim, adminEPGLiveStream{
			Num:          item["num"],
			Name:         name,
			StreamID:     item["stream_id"],
			StreamIcon:   extractItemIcon(item),
			EPGChannelID: epgID,
			CategoryID:   jsonScalarToString(item["category_id"]),
		})
	}
	out, err := json.Marshal(slim)
	if err != nil {
		return nil, false
	}
	return out, true
}

func (c *Config) adminGetEPGLiveStreams(ctx *gin.Context) {
	if !c.IsFullLiveCatalogLoaded() {
		c.EnsureLiveStreamMetadataLoaded()
	}
	const slimCacheKey = "admin_epg_live_streams"
	q := url.Values{}
	fullCacheKey, cacheable := c.metadataCacheKey("get_live_streams", q)

	if cacheable {
		if entry, ok, isExpired := c.metadataCache.Get(slimCacheKey); ok && len(entry.payload) > 0 {
			ctx.Data(http.StatusOK, "application/json", entry.payload)
			if isExpired && fullCacheKey != "" {
				go c.revalidatePlayerAPI("get_live_streams", q, fullCacheKey)
			}
			return
		}
		if entry, ok, isExpired := c.metadataCache.Get(fullCacheKey); ok && len(entry.payload) > 0 {
			if slimBytes, okSlim := slimLiveStreamsFromPayload(entry.payload); okSlim {
				c.metadataCache.Set(slimCacheKey, slimBytes, "application/json")
				ctx.Data(http.StatusOK, "application/json", slimBytes)
			} else {
				ctx.Data(http.StatusOK, entry.contentType, entry.payload)
			}
			if isExpired {
				go c.revalidatePlayerAPI("get_live_streams", q, fullCacheKey)
			}
			return
		}
		if c.metadataInFlight != nil {
			waited, done := c.metadataInFlight.Start(fullCacheKey)
			if waited {
				if entry, ok, _ := c.metadataCache.Get(fullCacheKey); ok && len(entry.payload) > 0 {
					if slimBytes, okSlim := slimLiveStreamsFromPayload(entry.payload); okSlim {
						c.metadataCache.Set(slimCacheKey, slimBytes, "application/json")
						ctx.Data(http.StatusOK, "application/json", slimBytes)
						return
					}
					ctx.Data(http.StatusOK, entry.contentType, entry.payload)
					return
				}
			} else {
				defer done()
			}
		}
	}

	resp, httpcode, err := c.executePlayerAPI("get_live_streams", q)
	if err != nil {
		if httpcode < 400 {
			httpcode = http.StatusBadGateway
		}
		ctx.JSON(httpcode, gin.H{"error": err.Error()})
		return
	}
	fullBytes, err := json.Marshal(resp)
	if err != nil {
		ctx.AbortWithError(http.StatusInternalServerError, err)
		return
	}
	if cacheable {
		c.metadataCache.Set(fullCacheKey, fullBytes, "application/json")
	}
	if slimBytes, okSlim := slimLiveStreamsFromPayload(fullBytes); okSlim {
		if cacheable {
			c.metadataCache.Set(slimCacheKey, slimBytes, "application/json")
		}
		ctx.Data(http.StatusOK, "application/json", slimBytes)
		return
	}
	ctx.Data(http.StatusOK, "application/json", fullBytes)
}

func (c *Config) adminGetEPGProgramme(ctx *gin.Context) {
	if c.epgEnricher == nil {
		ctx.JSON(http.StatusOK, gin.H{"current": nil, "next": nil})
		return
	}
	epgID := strings.TrimSpace(ctx.Query("epg_id"))
	channelName := strings.TrimSpace(ctx.Query("channel_name"))
	streamID := strings.TrimSpace(ctx.Query("stream_id"))
	if epgID == "" && channelName == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "epg_id or channel_name is required"})
		return
	}
	sourceID := strings.TrimSpace(ctx.Query("source_id"))
	windowHours := 6
	if parsed, err := strconv.Atoi(ctx.Query("hours")); err == nil && parsed > 0 && parsed <= 12 {
		windowHours = parsed
	}
	windowStart := time.Now().Truncate(time.Hour)
	if parsed, err := strconv.ParseInt(ctx.Query("from"), 10, 64); err == nil && parsed > 0 {
		windowStart = time.Unix(parsed, 0)
	}
	windowEnd := windowStart.Add(time.Duration(windowHours) * time.Hour)
	c.epgEnricher.EnsureWindowLoaded(windowStart, time.Duration(windowHours)*time.Hour)
	programmes := c.epgEnricher.LookupProgrammesFromSource(channelName, epgID, sourceID)
	if len(programmes) == 0 && sourceID != "" {
		programmes = c.epgEnricher.LookupProgrammes(channelName, epgID)
	}
	offsetMin := c.epgEnricher.GetChannelOffsetForIDs(streamID, streamID, channelName)
	if offsetMin != 0 {
		programmes = ApplyOffsetToPrograms(programmes, offsetMin)
	}
	now := time.Now()
	upcoming := make([]EPGProgram, 0, len(programmes))
	var current, next *EPGProgram
	for i := range programmes {
		programme := programmes[i]
		if !now.Before(programme.Start) && now.Before(programme.End) {
			pCopy := programme
			current = &pCopy
		}
		if programme.Start.After(now) {
			if next == nil || programme.Start.Before(next.Start) {
				pCopy := programme
				next = &pCopy
			}
			upcoming = append(upcoming, programme)
		}
	}
	if next == nil && current == nil && len(programmes) > 0 {
		pCopy := programmes[len(programmes)-1]
		next = &pCopy
	}
	ctx.JSON(http.StatusOK, gin.H{"current": current, "next": next, "upcoming": upcoming, "programmes": programmes, "from": windowStart, "to": windowEnd, "hours": windowHours, "offset_minutes": offsetMin})
}

func (c *Config) adminSearchEPGProgrammes(ctx *gin.Context) {
	if c.epgEnricher == nil {
		ctx.JSON(http.StatusOK, gin.H{"results": []EPGSearchResult{}})
		return
	}
	query := strings.TrimSpace(ctx.Query("q"))
	if query == "" {
		ctx.JSON(http.StatusOK, gin.H{"results": []EPGSearchResult{}})
		return
	}
	windowHours := 3
	if parsed, err := strconv.Atoi(ctx.Query("hours")); err == nil && parsed > 0 && parsed <= 12 {
		windowHours = parsed
	}
	windowStart := time.Now().Truncate(time.Hour)
	if parsed, err := strconv.ParseInt(ctx.Query("from"), 10, 64); err == nil && parsed > 0 {
		windowStart = time.Unix(parsed, 0)
	}
	windowEnd := windowStart.Add(time.Duration(windowHours) * time.Hour)
	results := c.epgEnricher.SearchProgrammes(query, windowStart, windowEnd)
	if results == nil {
		results = []EPGSearchResult{}
	}
	ctx.JSON(http.StatusOK, gin.H{
		"results": results,
		"from":    windowStart,
		"to":      windowEnd,
		"hours":   windowHours,
	})
}

func (c *Config) adminGetEPGMappings(ctx *gin.Context) {
	if c.epgEnricher == nil {
		ctx.JSON(http.StatusOK, gin.H{"mappings": map[string]string{}, "sources": map[string]string{}, "updated": map[string]time.Time{}, "offsets": map[string]int{}})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{
		"mappings": c.epgEnricher.GetCustomMappings(),
		"sources":  c.epgEnricher.GetCustomMappingSources(),
		"updated":  c.epgEnricher.GetCustomMappingUpdated(),
		"offsets":  c.epgEnricher.GetCustomOffsets(),
	})
}

func (c *Config) adminSaveEPGMappings(ctx *gin.Context) {
	if c.epgEnricher == nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "EPG enricher not initialized"})
		return
	}
	var payload struct {
		Mappings map[string]string `json:"mappings"`
		Sources  map[string]string `json:"sources"`
	}
	if err := ctx.ShouldBindJSON(&payload); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid payload: " + err.Error()})
		return
	}
	c.epgEnricher.SaveCustomMappings(payload.Mappings)
	if payload.Sources != nil {
		c.epgEnricher.SaveCustomMappingSources(payload.Sources)
	}
	c.epgEnricher.PromoteMappedPreviewPrograms()
	go c.epgEnricher.EnsureMappedProgramsLoaded()
	c.InvalidateEPGCachesForMapping()
	ctx.JSON(http.StatusOK, gin.H{
		"status":   "success",
		"mappings": c.epgEnricher.GetCustomMappings(),
		"sources":  c.epgEnricher.GetCustomMappingSources(),
		"updated":  c.epgEnricher.GetCustomMappingUpdated(),
		"offsets":  c.epgEnricher.GetCustomOffsets(),
	})
}

func (c *Config) adminSetEPGOffset(ctx *gin.Context) {
	if c.epgEnricher == nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "EPG enricher not initialized"})
		return
	}
	var payload struct {
		ChannelID     string `json:"channel_id"`
		OffsetMinutes int    `json:"offset_minutes"`
	}
	if err := ctx.ShouldBindJSON(&payload); err != nil || strings.TrimSpace(payload.ChannelID) == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "channel_id is required"})
		return
	}
	c.epgEnricher.SetChannelOffset(payload.ChannelID, payload.OffsetMinutes)
	c.InvalidateEPGCachesForMapping()
	ctx.JSON(http.StatusOK, gin.H{
		"status":         "success",
		"channel_id":     strings.TrimSpace(payload.ChannelID),
		"offset_minutes": payload.OffsetMinutes,
		"offsets":        c.epgEnricher.GetCustomOffsets(),
	})
}

type missingEPGChannelExport struct {
	StreamID      string `json:"stream_id"`
	VirtualID     string `json:"virtual_id,omitempty"`
	Name          string `json:"name"`
	CategoryGroup string `json:"category_group,omitempty"`
	OrigEPGID     string `json:"orig_epg_id,omitempty"`
	ResolvedEPGID string `json:"resolved_epg_id,omitempty"`
}

func (c *Config) adminExportMissingEPG(ctx *gin.Context) {
	if c.epgEnricher != nil && (c.epgEnricher.IsRefreshing() || len(c.epgEnricher.GetEPGChannels()) == 0) {
		ctx.JSON(http.StatusConflict, gin.H{
			"error": "EPG index is still loading in the background. Please wait a few seconds until EPG refresh finishes, then click EXPORT again.",
		})
		return
	}

	c.EnsureLiveStreamMetadataLoaded()
	liveTargets := c.GetLiveStreamMetadataList()

	missing := make([]missingEPGChannelExport, 0)
	matchedCount := 0

	for _, target := range liveTargets {
		if target.StreamType != "" && target.StreamType != "live" {
			continue
		}
		origID := target.OriginalID
		if origID == "" {
			origID = target.VirtualID
		}

		resolvedEPG := target.EPGChannelID
		hasPrograms := false
		if c.epgEnricher != nil {
			resolvedEPG = c.epgEnricher.ResolveChannelEPGIDForIDs(origID, target.VirtualID, target.Name, target.EPGChannelID, target.CategoryGroup)
			sourceID := c.epgEnricher.GetCustomMappingSourceForIDs(origID, target.VirtualID, target.Name)
			progs := c.epgEnricher.LookupProgrammesFromSource(target.Name, resolvedEPG, sourceID)
			if len(progs) == 0 {
				progs = c.epgEnricher.LookupProgrammes(target.Name, resolvedEPG)
			}
			hasPrograms = len(progs) > 0
		}

		if hasPrograms {
			matchedCount++
			continue
		}

		missing = append(missing, missingEPGChannelExport{
			StreamID:      origID,
			VirtualID:     target.VirtualID,
			Name:          target.Name,
			CategoryGroup: target.CategoryGroup,
			OrigEPGID:     target.EPGChannelID,
			ResolvedEPGID: resolvedEPG,
		})
	}

	sort.Slice(missing, func(i, j int) bool {
		if missing[i].CategoryGroup != missing[j].CategoryGroup {
			return missing[i].CategoryGroup < missing[j].CategoryGroup
		}
		return missing[i].Name < missing[j].Name
	})

	var sources []EPGSourceItem
	if c.epgEnricher != nil {
		sources = c.epgEnricher.GetSources()
	}

	payload := gin.H{
		"generated_at":        time.Now().UTC().Format(time.RFC3339),
		"total_live_channels": matchedCount + len(missing),
		"matched_count":       matchedCount,
		"missing_count":       len(missing),
		"epg_sources":         sources,
		"missing_channels":    missing,
	}

	ctx.Header("Content-Disposition", `attachment; filename="epg_missing_channels.json"`)
	ctx.IndentedJSON(http.StatusOK, payload)
}

func (c *Config) adminGetUserAgentSettings(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{
		"pass_original_ua": c.IsPassOriginalUserAgent(),
		"default_ua":       c.GetUpstreamUserAgent(),
	})
}

func (c *Config) adminSaveUserAgentSettings(ctx *gin.Context) {
	var req struct {
		PassOriginalUA bool `json:"pass_original_ua"`
	}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request payload: " + err.Error()})
		return
	}

	if c.ProxyConfig != nil && c.ProxyConfig.Provider != nil {
		if err := c.ProxyConfig.Provider.SetPassOriginalUserAgent(req.PassOriginalUA); err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save User-Agent setting: " + err.Error()})
			return
		}
	}

	desc := "Default Masquerade User-Agent (IPTVSmartersPro)"
	if req.PassOriginalUA {
		desc = "Pass Client's Original User-Agent (TiviMate, VLC, etc.)"
	}
	log.Printf("[iptv-proxy] Upstream User-Agent mode switched to: %s", desc)

	ctx.JSON(http.StatusOK, gin.H{
		"status":           "success",
		"pass_original_ua": req.PassOriginalUA,
		"message":          fmt.Sprintf("User-Agent mode set to: %s", desc),
	})
}

func (c *Config) adminGetVpnProxy(ctx *gin.Context) {
	socks := c.ProxyConfig.Provider.GetSocksProxy()
	activeURL := socks.ProxyURL()
	ctx.JSON(http.StatusOK, gin.H{
		"settings":   socks,
		"active_url": activeURL,
		"active":     socks.Enabled && activeURL != "",
	})
}

func (c *Config) adminSaveVpnProxy(ctx *gin.Context) {
	var payload config.UpstreamProxySettings
	if err := ctx.BindJSON(&payload); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid json payload: " + err.Error()})
		return
	}

	if err := c.ProxyConfig.Provider.SetSocksProxy(payload); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.ApplyProxySettings(payload)

	ctx.JSON(http.StatusOK, gin.H{
		"status":     "success",
		"message":    "VPN / SOCKS5 proxy settings saved and applied successfully",
		"settings":   payload,
		"active_url": payload.ProxyURL(),
		"active":     payload.Enabled && payload.ProxyURL() != "",
	})
}

func (c *Config) adminTestVpnProxy(ctx *gin.Context) {
	var payload config.UpstreamProxySettings
	if err := ctx.BindJSON(&payload); err != nil {
		payload = c.ProxyConfig.Provider.GetSocksProxy()
	}

	testURLStr := payload.ProxyURL()
	if !payload.Enabled || testURLStr == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"online":  false,
			"error":   "Proxy is disabled or missing host/URL",
			"latency": 0,
		})
		return
	}

	testURL, err := url.Parse(testURLStr)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"online":  false,
			"error":   "Invalid proxy URL: " + err.Error(),
			"latency": 0,
		})
		return
	}

	testClient := &http.Client{
		Transport: &http.Transport{
			Proxy: http.ProxyURL(testURL),
			DialContext: (&net.Dialer{
				Timeout:   8 * time.Second,
				KeepAlive: 15 * time.Second,
			}).DialContext,
			TLSHandshakeTimeout: 8 * time.Second,
		},
		Timeout: 10 * time.Second,
	}

	start := time.Now()
	resp, err := testClient.Get("https://api.ipify.org?format=json")
	if err != nil {
		ctx.JSON(http.StatusOK, gin.H{
			"online":  false,
			"error":   "Connection failed: " + err.Error(),
			"latency": 0,
		})
		return
	}
	defer resp.Body.Close()
	latencyMs := time.Since(start).Milliseconds()

	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		ctx.JSON(http.StatusOK, gin.H{
			"online":  false,
			"error":   "Failed reading response: " + err.Error(),
			"latency": latencyMs,
		})
		return
	}

	var ipInfo struct {
		IP string `json:"ip"`
	}
	if err := json.Unmarshal(body, &ipInfo); err != nil || ipInfo.IP == "" {
		ipInfo.IP = strings.TrimSpace(string(body))
	}

	ctx.JSON(http.StatusOK, gin.H{
		"online":  true,
		"ip":      ipInfo.IP,
		"latency": latencyMs,
		"message": fmt.Sprintf("Proxy connected successfully! Outbound IP: %s (%dms)", ipInfo.IP, latencyMs),
	})
}

type GluetunDeployReq struct {
	Provider            string `json:"provider"`
	VpnType             string `json:"vpn_type"`
	Username            string `json:"username"`
	Password            string `json:"password"`
	Country             string `json:"country"`
	City                string `json:"city"`
	WireguardPrivateKey string `json:"wireguard_private_key"`
	WireguardAddresses  string `json:"wireguard_addresses"`
}

func getGluetunHTTPBase() string {
	candidates := []string{"http://gluetun:8000", "http://127.0.0.1:8000", "http://localhost:8000"}
	client := &http.Client{Timeout: 1200 * time.Millisecond}
	for _, ep := range candidates {
		resp, err := client.Get(ep + "/v1/publicip/ip")
		if err == nil && resp.StatusCode == http.StatusOK {
			resp.Body.Close()
			return ep
		}
		if resp != nil {
			resp.Body.Close()
		}
	}
	return ""
}

func (c *Config) adminGetGluetunStatus(ctx *gin.Context) {
	client, apiBase, err := getDockerClient()
	if err != nil {
		// Check native HTTP control API fallback (:8000)
		if httpBase := getGluetunHTTPBase(); httpBase != "" {
			var ipInfo struct {
				PublicIP string `json:"public_ip"`
				Country  string `json:"country"`
				City     string `json:"city"`
			}
			hClient := &http.Client{Timeout: 2 * time.Second}
			if resp, errHTTP := hClient.Get(httpBase + "/v1/publicip/ip"); errHTTP == nil && resp.StatusCode == http.StatusOK {
				_ = json.NewDecoder(resp.Body).Decode(&ipInfo)
				resp.Body.Close()
				ctx.JSON(http.StatusOK, gin.H{
					"supported": true,
					"installed": true,
					"running":   true,
					"status":    "running",
					"name":      "gluetun",
					"public_ip": ipInfo.PublicIP,
					"country":   ipInfo.Country,
					"city":      ipInfo.City,
					"api_mode":  true,
				})
				return
			}
		}

		ctx.JSON(http.StatusOK, gin.H{
			"supported": false,
			"installed": false,
			"running":   false,
			"error":     err.Error(),
		})
		return
	}

	candidates := []string{"iptv-proxy-gluetun", "gluetun"}
	var containerInfo struct {
		ID    string `json:"Id"`
		Name  string `json:"Name"`
		State struct {
			Status    string `json:"Status"`
			Running   bool   `json:"Running"`
			StartedAt string `json:"StartedAt"`
			Error     string `json:"Error"`
		} `json:"State"`
		Config struct {
			Env []string `json:"Env"`
		} `json:"Config"`
		NetworkSettings struct {
			Networks map[string]struct {
				IPAddress string `json:"IPAddress"`
			} `json:"Networks"`
		} `json:"NetworkSettings"`
	}

	found := false
	targetName := ""
	for _, name := range candidates {
		resp, err := client.Get(fmt.Sprintf("%s/containers/%s/json", apiBase, name))
		if err == nil && resp.StatusCode == http.StatusOK {
			if json.NewDecoder(resp.Body).Decode(&containerInfo) == nil && containerInfo.ID != "" {
				resp.Body.Close()
				found = true
				targetName = name
				break
			}
		}
		if resp != nil {
			resp.Body.Close()
		}
	}

	gluetunConfPath := filepath.Join(c.dataDir, "gluetun.json")
	var saved GluetunDeployReq
	hasSaved := false
	if data, err := ioutil.ReadFile(gluetunConfPath); err == nil {
		if json.Unmarshal(data, &saved) == nil {
			hasSaved = true
		}
	}

	if !found {
		ctx.JSON(http.StatusOK, gin.H{
			"supported": true,
			"installed": false,
			"running":   false,
			"status":    "not_installed",
			"username":  saved.Username,
			"password":  saved.Password,
			"provider":  saved.Provider,
			"country":   saved.Country,
			"vpn_type":  saved.VpnType,
		})
		return
	}

	provider := ""
	country := ""
	vpnType := ""
	user := ""
	pass := ""
	for _, e := range containerInfo.Config.Env {
		if strings.HasPrefix(e, "VPN_SERVICE_PROVIDER=") {
			provider = strings.TrimPrefix(e, "VPN_SERVICE_PROVIDER=")
		} else if strings.HasPrefix(e, "SERVER_COUNTRIES=") {
			country = strings.TrimPrefix(e, "SERVER_COUNTRIES=")
		} else if strings.HasPrefix(e, "VPN_TYPE=") {
			vpnType = strings.TrimPrefix(e, "VPN_TYPE=")
		} else if strings.HasPrefix(e, "OPENVPN_USER=") {
			user = strings.TrimPrefix(e, "OPENVPN_USER=")
		} else if strings.HasPrefix(e, "OPENVPN_PASSWORD=") {
			pass = strings.TrimPrefix(e, "OPENVPN_PASSWORD=")
		}
	}

	if hasSaved {
		if user == "" {
			user = saved.Username
		}
		if pass == "" {
			pass = saved.Password
		}
		if provider == "" {
			provider = saved.Provider
		}
		if country == "" {
			country = saved.Country
		}
		if vpnType == "" {
			vpnType = saved.VpnType
		}
	} else if user != "" || pass != "" {
		toSave := GluetunDeployReq{
			Provider: provider,
			Country:  country,
			VpnType:  vpnType,
			Username: user,
			Password: pass,
		}
		if confData, err := json.MarshalIndent(toSave, "", "  "); err == nil {
			_ = ioutil.WriteFile(gluetunConfPath, confData, 0600)
		}
	}

	ipAddr := ""
	for _, netInfo := range containerInfo.NetworkSettings.Networks {
		if netInfo.IPAddress != "" {
			ipAddr = netInfo.IPAddress
			break
		}
	}

	activeProxy := c.ProxyConfig.Provider.GetSocksProxy()
	routingThroughGluetun := activeProxy.Enabled && (strings.Contains(strings.ToLower(activeProxy.Host), "gluetun") || activeProxy.Port == 8888)

	ctx.JSON(http.StatusOK, gin.H{
		"supported":               true,
		"installed":               true,
		"name":                    targetName,
		"id":                      containerInfo.ID,
		"running":                 containerInfo.State.Running,
		"status":                  containerInfo.State.Status,
		"started_at":              containerInfo.State.StartedAt,
		"error":                   containerInfo.State.Error,
		"provider":                provider,
		"country":                 country,
		"vpn_type":                vpnType,
		"username":                user,
		"password":                pass,
		"container_ip":            ipAddr,
		"routing_through_gluetun": routingThroughGluetun,
	})
}

func (c *Config) adminDeployGluetun(ctx *gin.Context) {
	var req GluetunDeployReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request payload: " + err.Error()})
		return
	}

	gluetunConfPath := filepath.Join(c.dataDir, "gluetun.json")
	// If credentials were left blank on redeploy, fall back to existing saved credentials
	if strings.TrimSpace(req.Username) == "" || strings.TrimSpace(req.Password) == "" {
		if data, err := ioutil.ReadFile(gluetunConfPath); err == nil {
			var saved GluetunDeployReq
			if json.Unmarshal(data, &saved) == nil {
				if strings.TrimSpace(req.Username) == "" {
					req.Username = saved.Username
				}
				if strings.TrimSpace(req.Password) == "" {
					req.Password = saved.Password
				}
				if strings.TrimSpace(req.WireguardPrivateKey) == "" {
					req.WireguardPrivateKey = saved.WireguardPrivateKey
				}
			}
		}
	}

	if req.Provider == "" {
		req.Provider = "nordvpn"
	}
	if req.VpnType == "" {
		req.VpnType = "openvpn"
	}
	if req.Country == "" {
		req.Country = "Sweden"
	}
	if strings.ToLower(req.VpnType) == "openvpn" && (strings.TrimSpace(req.Username) == "" || strings.TrimSpace(req.Password) == "") {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Username and password are required for OpenVPN"})
		return
	}

	client, apiBase, err := getDockerClient()
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	netName := getMyDockerNetwork(client, apiBase)

	// 1. Pull qmcgaw/gluetun:latest image
	pullURL := fmt.Sprintf("%s/images/create?fromImage=%s&tag=%s", apiBase, url.QueryEscape("qmcgaw/gluetun"), "latest")
	if pullResp, pErr := client.Post(pullURL, "application/json", nil); pErr == nil {
		io.Copy(ioutil.Discard, pullResp.Body)
		pullResp.Body.Close()
	}

	// 2. Stop & Remove any existing gluetun container
	delReq, _ := http.NewRequest("DELETE", fmt.Sprintf("%s/containers/iptv-proxy-gluetun?force=true", apiBase), nil)
	if delResp, err := client.Do(delReq); err == nil {
		delResp.Body.Close()
	}

	// 3. Build environment variables
	envs := []string{
		"VPN_SERVICE_PROVIDER=" + strings.ToLower(req.Provider),
		"VPN_TYPE=" + strings.ToLower(req.VpnType),
		"SERVER_COUNTRIES=" + req.Country,
		"HTTPPROXY=on",
		"HTTPPROXY_PORT=8888",
		"SHADOWSOCKS=off",
		"UPDATER_PERIOD=0",
	}
	if strings.ToLower(req.Provider) == "nordvpn" {
		// Strictly use high-speed Standard & P2P datacenter servers; exclude slow Tor/Onion servers
		envs = append(envs, "SERVER_CATEGORIES=Standard VPN servers,P2P")
	}
	if req.Username != "" {
		envs = append(envs, "OPENVPN_USER="+strings.TrimSpace(req.Username))
	}
	if req.Password != "" {
		envs = append(envs, "OPENVPN_PASSWORD="+strings.TrimSpace(req.Password))
	}
	if req.City != "" {
		envs = append(envs, "SERVER_CITIES="+strings.TrimSpace(req.City))
	}
	if req.WireguardPrivateKey != "" {
		envs = append(envs, "WIREGUARD_PRIVATE_KEY="+strings.TrimSpace(req.WireguardPrivateKey))
	}
	if req.WireguardAddresses != "" {
		envs = append(envs, "WIREGUARD_ADDRESSES="+strings.TrimSpace(req.WireguardAddresses))
	}

	// 4. Create container
	hostConfig := map[string]interface{}{
		"CapAdd": []string{"NET_ADMIN"},
		"RestartPolicy": map[string]interface{}{
			"Name": "unless-stopped",
		},
		"NetworkMode": netName,
	}

	createReq := map[string]interface{}{
		"Image":      "qmcgaw/gluetun:latest",
		"Env":        envs,
		"HostConfig": hostConfig,
		"NetworkingConfig": map[string]interface{}{
			"EndpointsConfig": map[string]interface{}{
				netName: map[string]interface{}{
					"Aliases": []string{"gluetun", "iptv-proxy-gluetun"},
				},
			},
		},
	}

	bodyBytes, _ := json.Marshal(createReq)
	resp, err := client.Post(fmt.Sprintf("%s/containers/create?name=iptv-proxy-gluetun", apiBase), "application/json", bytes.NewReader(bodyBytes))
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed contacting Docker: " + err.Error()})
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		respBody, _ := ioutil.ReadAll(resp.Body)
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Docker returned HTTP %d: %s", resp.StatusCode, string(respBody))})
		return
	}

	var createResp struct {
		ID string `json:"Id"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&createResp); err != nil || createResp.ID == "" {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed parsing container ID from Docker response"})
		return
	}

	// 5. Start container
	startResp, err := client.Post(fmt.Sprintf("%s/containers/%s/start", apiBase, createResp.ID), "application/json", nil)
	if err != nil || (startResp.StatusCode != http.StatusOK && startResp.StatusCode != http.StatusNoContent) {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Created Gluetun container but failed to start it"})
		return
	}
	defer startResp.Body.Close()

	// 6. Automatically point iptv-proxy to Gluetun HTTP proxy
	proxySettings := config.UpstreamProxySettings{
		Enabled:  true,
		Type:     "http",
		Host:     "iptv-proxy-gluetun",
		Port:     8888,
		Username: "",
		Password: "",
	}
	if err := c.ProxyConfig.Provider.SetSocksProxy(proxySettings); err != nil {
		log.Printf("[iptv-proxy] Warning: failed saving proxy settings to provider.json: %v", err)
	}
	c.ApplyProxySettings(proxySettings)

	// Persist Gluetun config in dataDir across restarts and updates
	if confData, err := json.MarshalIndent(req, "", "  "); err == nil {
		ioutil.WriteFile(gluetunConfPath, confData, 0600)
	}

	ctx.JSON(http.StatusOK, gin.H{
		"success":  true,
		"id":       createResp.ID,
		"name":     "iptv-proxy-gluetun",
		"message":  "Gluetun deployed and started successfully! All streams are now securely routed through Gluetun.",
		"settings": proxySettings,
	})
}

func (c *Config) adminStopGluetun(ctx *gin.Context) {
	client, apiBase, err := getDockerClient()
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	candidates := []string{"iptv-proxy-gluetun", "gluetun"}
	for _, name := range candidates {
		delReq, _ := http.NewRequest("DELETE", fmt.Sprintf("%s/containers/%s?force=true", apiBase, name), nil)
		if delResp, err := client.Do(delReq); err == nil {
			delResp.Body.Close()
		}
	}

	// Disable proxy in iptv-proxy
	proxySettings := c.ProxyConfig.Provider.GetSocksProxy()
	proxySettings.Enabled = false
	c.ProxyConfig.Provider.SetSocksProxy(proxySettings)
	c.ApplyProxySettings(proxySettings)

	ctx.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Gluetun container stopped and removed. Upstream proxy disabled (direct connection).",
	})
}

func (c *Config) adminGetGluetunLogs(ctx *gin.Context) {
	client, apiBase, err := getDockerClient()
	if err != nil {
		ctx.JSON(http.StatusOK, gin.H{"error": err.Error(), "lines": []string{}})
		return
	}

	tailStr := ctx.DefaultQuery("tail", "100")
	tail, err := strconv.Atoi(tailStr)
	if err != nil || tail <= 0 {
		tail = 100
	}
	if tail > 500 {
		tail = 500
	}

	candidates := []string{"iptv-proxy-gluetun", "gluetun"}
	for _, name := range candidates {
		u := fmt.Sprintf("%s/containers/%s/logs?stdout=true&stderr=true&tail=%d&timestamps=false", apiBase, name, tail)
		resp, err := client.Get(u)
		if err == nil && resp.StatusCode == http.StatusOK {
			body, _ := ioutil.ReadAll(resp.Body)
			resp.Body.Close()
			parsed := parseDockerLogs(body)
			lines := strings.Split(strings.TrimSpace(parsed), "\n")
			ctx.JSON(http.StatusOK, gin.H{
				"found": true,
				"name":  name,
				"tail":  tail,
				"lines": lines,
				"raw":   parsed,
			})
			return
		}
		if resp != nil {
			resp.Body.Close()
		}
	}

	ctx.JSON(http.StatusOK, gin.H{
		"found": false,
		"error": "Gluetun container not found or not running",
		"lines": []string{},
	})
}

const (
	githubRepoOwner  = "RussA10"
	githubRepoName   = "IPTV-PROXY"
	githubRepoSlug   = githubRepoOwner + "/" + githubRepoName
	githubRepoBranch = "main"
	defaultUpdateCmd = "cd ~/iptv-proxy && git pull origin main && docker compose up -d --build"
)

type CommitSummary struct {
	SHA     string `json:"sha"`
	Message string `json:"message"`
	Date    string `json:"date"`
}

func readGitCommitFromDir(p string) string {
	headBytes, err := ioutil.ReadFile(filepath.Join(p, ".git", "HEAD"))
	if err == nil {
		head := strings.TrimSpace(string(headBytes))
		if strings.HasPrefix(head, "ref:") {
			refPath := strings.TrimSpace(strings.TrimPrefix(head, "ref:"))
			if data, errR := ioutil.ReadFile(filepath.Join(p, ".git", filepath.FromSlash(refPath))); errR == nil {
				s := strings.TrimSpace(string(data))
				if len(s) >= 7 {
					return s[:7]
				}
			}
			if packed, errP := ioutil.ReadFile(filepath.Join(p, ".git", "packed-refs")); errP == nil {
				for _, line := range strings.Split(string(packed), "\n") {
					line = strings.TrimSpace(line)
					if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, "^") {
						continue
					}
					fields := strings.Fields(line)
					if len(fields) >= 2 && fields[1] == refPath && len(fields[0]) >= 7 {
						return fields[0][:7]
					}
				}
			}
		} else if len(head) >= 7 && !strings.Contains(head, " ") {
			return head[:7]
		}
	}
	for _, branch := range []string{githubRepoBranch, "master"} {
		gitRef := filepath.Join(p, ".git", "refs", "heads", branch)
		if data, err := ioutil.ReadFile(gitRef); err == nil {
			s := strings.TrimSpace(string(data))
			if len(s) >= 7 {
				return s[:7]
			}
		}
	}
	return ""
}

func getCurrentCommit() string {
	// 1. Check local and host-mounted repo paths (always reflects live git pull)
	for _, p := range []string{".", "/host/root/iptv-proxy", "/host/root/IPTV-PROXY", "/host/home/iptv-proxy", "/host/home/IPTV-PROXY"} {
		if sha := readGitCommitFromDir(p); sha != "" {
			return sha
		}
	}
	// 2. Check /data/commit.txt (synced runtime data)
	if data, err := ioutil.ReadFile("/data/commit.txt"); err == nil {
		s := strings.TrimSpace(string(data))
		if len(s) >= 7 && !strings.Contains(s, " ") && !strings.Contains(s, "ref:") {
			return s[:7]
		}
	}
	// 3. Check container root /app_commit.txt
	if data, err := ioutil.ReadFile("/app_commit.txt"); err == nil {
		s := strings.TrimSpace(string(data))
		if len(s) >= 7 && !strings.Contains(s, " ") && !strings.Contains(s, "ref:") {
			return s[:7]
		}
	}
	return "unknown"
}

var (
	ghCacheLock  sync.Mutex
	ghCacheTime  time.Time
	ghCachedList []ghCommitItem
)

type ghCommitItem struct {
	SHA    string `json:"sha"`
	Commit struct {
		Message string `json:"message"`
		Author  struct {
			Date string `json:"date"`
		} `json:"author"`
	} `json:"commit"`
}

type atomFeed struct {
	XMLName xml.Name `xml:"feed"`
	Entries []struct {
		ID      string `xml:"id"`
		Title   string `xml:"title"`
		Updated string `xml:"updated"`
	} `xml:"entry"`
}

func fetchLatestGitHubCommits(forceRefresh bool) []ghCommitItem {
	ghCacheLock.Lock()
	defer ghCacheLock.Unlock()

	if !forceRefresh && time.Since(ghCacheTime) < 90*time.Second && len(ghCachedList) > 0 {
		return ghCachedList
	}

	client := &http.Client{Timeout: 6 * time.Second}

	// 1. Try GitHub REST API on main branch
	apiURL := fmt.Sprintf("https://api.github.com/repos/%s/commits?sha=%s&per_page=15", githubRepoSlug, githubRepoBranch)
	req, _ := http.NewRequest("GET", apiURL, nil)
	req.Header.Set("User-Agent", "iptv-proxy")
	req.Header.Set("Accept", "application/vnd.github.v3+json")

	var ghList []ghCommitItem
	if resp, err := client.Do(req); err == nil {
		if resp.StatusCode == http.StatusOK {
			if json.NewDecoder(resp.Body).Decode(&ghList) == nil && len(ghList) > 0 {
				resp.Body.Close()
				ghCachedList = ghList
				ghCacheTime = time.Now()
				return ghList
			}
		}
		resp.Body.Close()
	}

	// 2. If REST API fails (e.g. Rate Limited HTTP 403 or network issue), fallback to GitHub Atom feed (rate-limit free!)
	atomURL := fmt.Sprintf("https://github.com/%s/commits/%s.atom", githubRepoSlug, githubRepoBranch)
	atomReq, _ := http.NewRequest("GET", atomURL, nil)
	atomReq.Header.Set("User-Agent", "iptv-proxy")
	if atomResp, err := client.Do(atomReq); err == nil {
		defer atomResp.Body.Close()
		if atomResp.StatusCode == http.StatusOK {
			var feed atomFeed
			if xml.NewDecoder(atomResp.Body).Decode(&feed) == nil && len(feed.Entries) > 0 {
				var parsed []ghCommitItem
				for _, entry := range feed.Entries {
					sha := ""
					if strings.Contains(entry.ID, "Grit::Commit/") {
						parts := strings.Split(entry.ID, "Grit::Commit/")
						if len(parts) > 1 {
							sha = strings.TrimSpace(parts[1])
						}
					}
					if sha == "" {
						continue
					}
					cleanTitle := strings.TrimSpace(entry.Title)
					cleanTitle = strings.ReplaceAll(cleanTitle, "\n", " ")
					cleanTitle = html.UnescapeString(cleanTitle)

					var item ghCommitItem
					item.SHA = sha
					item.Commit.Message = cleanTitle
					item.Commit.Author.Date = entry.Updated
					parsed = append(parsed, item)
					if len(parsed) >= 15 {
						break
					}
				}
				if len(parsed) > 0 {
					ghCachedList = parsed
					ghCacheTime = time.Now()
					return parsed
				}
			}
		}
	}

	return ghCachedList
}

func (c *Config) adminGetVersion(ctx *gin.Context) {
	forceRefresh := ctx.Query("refresh") == "1" || ctx.Query("refresh") == "true"
	ghList := fetchLatestGitHubCommits(forceRefresh)
	currentCommit := getCurrentCommit()

	if len(ghList) == 0 {
		ctx.JSON(http.StatusOK, gin.H{
			"boot_time":       serverStartTime,
			"repo":            githubRepoSlug,
			"branch":          githubRepoBranch,
			"current_commit":  currentCommit,
			"latest_commit":   "",
			"latest_message":  "",
			"latest_date":     "",
			"pending_commits": []CommitSummary{},
			"behind_count":    0,
			"is_up_to_date":   false,
			"check_failed":    true,
			"error":           "Unable to reach GitHub. Please check server internet connectivity or retry shortly.",
			"update_command":  defaultUpdateCmd,
			"docker_socket":   dockerSocketExists(),
		})
		return
	}

	latestCommit := currentCommit
	latestMessage := ""
	latestDate := ""
	var pendingCommits []CommitSummary

	if len(ghList) > 0 {
		latestSHA := ghList[0].SHA
		if len(latestSHA) >= 7 {
			latestCommit = latestSHA[:7]
		}
		latestMessage = strings.Split(ghList[0].Commit.Message, "\n")[0]
		latestDate = ghList[0].Commit.Author.Date

		// Check if currentCommit matches any commit in the list
		foundIdx := -1
		for idx, item := range ghList {
			short := item.SHA
			if len(short) >= 7 {
				short = short[:7]
			}
			if strings.HasPrefix(item.SHA, currentCommit) || strings.HasPrefix(currentCommit, short) {
				foundIdx = idx
				break
			}
		}

		if foundIdx == 0 {
			// Already on latest commit
			pendingCommits = []CommitSummary{}
		} else if foundIdx > 0 {
			// Found currentCommit; collect all pending commits ahead of it
			for i := 0; i < foundIdx; i++ {
				cSHA := ghList[i].SHA
				if len(cSHA) >= 7 {
					cSHA = cSHA[:7]
				}
				msg := strings.Split(ghList[i].Commit.Message, "\n")[0]
				pendingCommits = append(pendingCommits, CommitSummary{
					SHA:     cSHA,
					Message: msg,
					Date:    ghList[i].Commit.Author.Date,
				})
			}
		} else {
			// Current commit is older than last 15 commits; list all of them
			for _, item := range ghList {
				cSHA := item.SHA
				if len(cSHA) >= 7 {
					cSHA = cSHA[:7]
				}
				msg := strings.Split(item.Commit.Message, "\n")[0]
				pendingCommits = append(pendingCommits, CommitSummary{
					SHA:     cSHA,
					Message: msg,
					Date:    item.Commit.Author.Date,
				})
			}
		}
	}

	isUpToDate := currentCommit != "" && latestCommit != "" && currentCommit == latestCommit

	ctx.JSON(http.StatusOK, gin.H{
		"boot_time":       serverStartTime,
		"repo":            githubRepoSlug,
		"branch":          githubRepoBranch,
		"current_commit":  currentCommit,
		"latest_commit":   latestCommit,
		"latest_message":  latestMessage,
		"latest_date":     latestDate,
		"pending_commits": pendingCommits,
		"behind_count":    len(pendingCommits),
		"is_up_to_date":   isUpToDate,
		"check_failed":    false,
		"update_command":  defaultUpdateCmd,
		"docker_socket":   dockerSocketExists(),
	})
}

func dockerSocketExists() bool {
	_, err := os.Stat("/var/run/docker.sock")
	return err == nil
}

// getDockerAPIBase dynamically negotiates the Docker API version via /version (defaulting to v1.44+)
func getDockerAPIBase(client *http.Client) string {
	resp, err := client.Get("http://localhost/version")
	if err == nil {
		defer resp.Body.Close()
		if resp.StatusCode == http.StatusOK {
			var ver struct {
				ApiVersion string `json:"ApiVersion"`
			}
			if json.NewDecoder(resp.Body).Decode(&ver) == nil && ver.ApiVersion != "" {
				return "http://localhost/v" + ver.ApiVersion
			}
		}
	}
	return "http://localhost/v1.44"
}

func getDockerClient() (*http.Client, string, error) {
	if !dockerSocketExists() {
		return nil, "", fmt.Errorf("Docker socket (/var/run/docker.sock) is not mounted into container")
	}
	tr := &http.Transport{
		DialContext: func(ctx context.Context, proto, addr string) (net.Conn, error) {
			return net.Dial("unix", "/var/run/docker.sock")
		},
	}
	client := &http.Client{Transport: tr, Timeout: 60 * time.Second}
	apiBase := getDockerAPIBase(client)
	return client, apiBase, nil
}

func getMyDockerNetwork(client *http.Client, apiBase string) string {
	candidates := []string{"iptv-proxy"}
	if h, err := os.Hostname(); err == nil && h != "" {
		candidates = append(candidates, h)
	}
	for _, name := range candidates {
		resp, err := client.Get(fmt.Sprintf("%s/containers/%s/json", apiBase, name))
		if err == nil && resp.StatusCode == http.StatusOK {
			var details struct {
				NetworkSettings struct {
					Networks map[string]interface{} `json:"Networks"`
				} `json:"NetworkSettings"`
			}
			if json.NewDecoder(resp.Body).Decode(&details) == nil {
				resp.Body.Close()
				for netName := range details.NetworkSettings.Networks {
					if netName != "" && netName != "none" && netName != "host" {
						return netName
					}
				}
			} else {
				resp.Body.Close()
			}
		} else if resp != nil {
			resp.Body.Close()
		}
	}
	return "bridge"
}

func (c *Config) adminTriggerUpdate(ctx *gin.Context) {
	if !dockerSocketExists() {
		ctx.JSON(http.StatusOK, gin.H{
			"supported": false,
			"error":     "Docker socket (/var/run/docker.sock) is not mounted into container. Add '/var/run/docker.sock:/var/run/docker.sock' to volumes in docker-compose.yml to enable 1-click update.",
			"command":   defaultUpdateCmd,
		})
		return
	}

	tr := &http.Transport{
		DialContext: func(ctx context.Context, proto, addr string) (net.Conn, error) {
			return net.Dial("unix", "/var/run/docker.sock")
		},
	}
	client := &http.Client{Transport: tr, Timeout: 30 * time.Second}
	apiBase := getDockerAPIBase(client)

	// Clean up any stale updater container from earlier runs
	delReq, _ := http.NewRequest("DELETE", fmt.Sprintf("%s/containers/iptv_proxy_updater?force=true", apiBase), nil)
	if delResp, err := client.Do(delReq); err == nil {
		delResp.Body.Close()
	}

	// Discover host repo path and current container image by inspecting running container
	var repoCandidates []string
	var imageToUse string

	containerCandidates := []string{"iptv-proxy"}
	if h, err := os.Hostname(); err == nil && h != "" {
		containerCandidates = append([]string{h}, containerCandidates...)
	}

	for _, name := range containerCandidates {
		inspResp, err := client.Get(fmt.Sprintf("%s/containers/%s/json", apiBase, name))
		if err == nil && inspResp.StatusCode == http.StatusOK {
			var insp struct {
				Image  string `json:"Image"`
				Config struct {
					Image string `json:"Image"`
				} `json:"Config"`
				Mounts []struct {
					Source      string `json:"Source"`
					Destination string `json:"Destination"`
				} `json:"Mounts"`
			}
			if json.NewDecoder(inspResp.Body).Decode(&insp) == nil {
				if insp.Config.Image != "" {
					imageToUse = insp.Config.Image
				} else if insp.Image != "" {
					imageToUse = insp.Image
				}
				for _, m := range insp.Mounts {
					if m.Destination == "/data" && m.Source != "" {
						dir := filepath.Dir(m.Source)
						if dir != "" && dir != "/" {
							repoCandidates = append(repoCandidates, dir)
						}
						break
					}
				}
			}
			inspResp.Body.Close()
			if imageToUse != "" {
				break
			}
		}
		if inspResp != nil {
			inspResp.Body.Close()
		}
	}

	if imageToUse == "" {
		imageToUse = "alpine:latest"
	}

	repoCandidates = append(repoCandidates,
		"/root/iptv-proxy",
		"/root/IPTV-PROXY",
		"~/iptv-proxy",
		"~/IPTV-PROXY",
		"/home/*/iptv-proxy",
		"/home/*/IPTV-PROXY",
		"/var/www/iptv-proxy",
		"/opt/iptv-proxy",
	)

	searchPaths := strings.Join(repoCandidates, " ")

	script := fmt.Sprintf(`export PATH=/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin:/snap/bin:$PATH
for p in %s; do
  if [ -d "$p/.git" ]; then
    cd "$p" || continue
    LOG="$p/data/update.log"
    [ ! -d "$p/data" ] && LOG="/tmp/iptv_update.log"
    exec > "$LOG" 2>&1
    echo "[updater] Found repository at $p"
    git config --global --add safe.directory "$p" 2>/dev/null || true
    echo "[updater] Fetching latest changes from origin..."
    git fetch origin main 2>&1 || git fetch origin 2>&1 || true
    echo "[updater] Updating repository to latest commit..."
    git checkout main 2>&1 || true
    git reset --hard origin/main 2>&1 || git pull origin main 2>&1 || true
    if [ -d "$p/data" ]; then
      git rev-parse HEAD > "$p/data/commit.txt" 2>/dev/null || true
    fi
    echo "[updater] Building and restarting Docker containers..."
    if command -v docker >/dev/null 2>&1; then
      docker compose up -d --build 2>&1 || docker-compose up -d --build 2>&1
    elif command -v docker-compose >/dev/null 2>&1; then
      docker-compose up -d --build 2>&1
    else
      echo "[updater] ERROR: Neither docker nor docker-compose found in PATH"
      exit 1
    fi
    echo "[updater] Update completed successfully!"
    exit 0
  fi
done
echo "[updater] ERROR: No valid git repository found in candidate paths"
exit 1`, searchPaths)

	createReq := map[string]interface{}{
		"Image":      imageToUse,
		"Entrypoint": []string{"sh", "-c"},
		"Cmd": []string{
			fmt.Sprintf(`if nsenter -V >/dev/null 2>&1; then
  nsenter -t 1 -m -u -n -i -p -- sh -c %s
elif [ -x /host/usr/bin/nsenter ]; then
  chroot /host /usr/bin/nsenter -t 1 -m -u -n -i -p -- sh -c %s
elif [ -x /host/bin/nsenter ]; then
  chroot /host /bin/nsenter -t 1 -m -u -n -i -p -- sh -c %s
else
  chroot /host sh -c %s
fi`, strconv.Quote(script), strconv.Quote(script), strconv.Quote(script), strconv.Quote("mount -t proc proc /proc 2>/dev/null || true; "+script)),
		},
		"HostConfig": map[string]interface{}{
			"PidMode": "host",
			"Binds": []string{
				"/:/host:rw,rslave",
				"/var/run/docker.sock:/var/run/docker.sock",
				"/var/run/docker.sock:/host/var/run/docker.sock",
				"/run/docker.sock:/host/run/docker.sock",
			},
			"Privileged": true,
			"AutoRemove": false,
		},
	}

	bodyBytes, _ := json.Marshal(createReq)
	resp, err := client.Post(fmt.Sprintf("%s/containers/create?name=iptv_proxy_updater", apiBase), "application/json", bytes.NewReader(bodyBytes))
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"supported": false,
			"error":     "Failed to contact Docker socket: " + err.Error(),
			"command":   defaultUpdateCmd,
		})
		return
	}
	defer resp.Body.Close()

	// If image is not present in local cache, pull it and retry
	if resp.StatusCode == http.StatusNotFound {
		pullURL := fmt.Sprintf("%s/images/create?fromImage=alpine&tag=latest", apiBase)
		if strings.Contains(imageToUse, ":") {
			parts := strings.SplitN(imageToUse, ":", 2)
			pullURL = fmt.Sprintf("%s/images/create?fromImage=%s&tag=%s", apiBase, url.QueryEscape(parts[0]), url.QueryEscape(parts[1]))
		}
		pullResp, pErr := client.Post(pullURL, "application/json", nil)
		if pErr == nil {
			io.Copy(ioutil.Discard, pullResp.Body)
			pullResp.Body.Close()
			resp2, err2 := client.Post(fmt.Sprintf("%s/containers/create?name=iptv_proxy_updater", apiBase), "application/json", bytes.NewReader(bodyBytes))
			if err2 == nil {
				resp = resp2
				defer resp.Body.Close()
			}
		}
	}

	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		respBody, _ := ioutil.ReadAll(resp.Body)
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"supported": false,
			"error":     fmt.Sprintf("Docker returned HTTP %d: %s", resp.StatusCode, string(respBody)),
			"command":   defaultUpdateCmd,
		})
		return
	}

	var createResp struct {
		ID string `json:"Id"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&createResp); err != nil || createResp.ID == "" {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"supported": false,
			"error":     "Failed parsing container ID from Docker response",
			"command":   defaultUpdateCmd,
		})
		return
	}

	// Start the updater container
	startResp, err := client.Post(fmt.Sprintf("%s/containers/%s/start", apiBase, createResp.ID), "application/json", nil)
	if err != nil || (startResp.StatusCode != http.StatusOK && startResp.StatusCode != http.StatusNoContent) {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"supported": false,
			"error":     "Created updater container but failed to start it",
			"command":   defaultUpdateCmd,
		})
		return
	}
	defer startResp.Body.Close()

	ctx.JSON(http.StatusOK, gin.H{
		"supported": true,
		"status":    "started",
		"message":   "1-Click update started successfully! Pulling latest code and rebuilding container...",
	})
}

func (c *Config) adminGetUpdateLogs(ctx *gin.Context) {
	dataDir := "/data"
	if c != nil && c.dataDir != "" {
		dataDir = c.dataDir
	} else if env := os.Getenv("DATA_DIR"); env != "" {
		dataDir = env
	}
	candidates := []string{
		filepath.Join(dataDir, "update.log"),
		"/data/update.log",
		"/tmp/iptv_update.log",
		"/host/tmp/iptv_update.log",
	}
	for _, p := range candidates {
		if data, err := ioutil.ReadFile(p); err == nil && len(data) > 0 {
			ctx.JSON(http.StatusOK, gin.H{
				"found": true,
				"logs":  string(data),
			})
			return
		}
	}
	ctx.JSON(http.StatusOK, gin.H{
		"found": false,
		"logs":  "",
	})
}

func (c *Config) adminGetAdminAuth(ctx *gin.Context) {
	creds := c.getAdminCredentials()
	ctx.JSON(http.StatusOK, gin.H{
		"username": creds.Username,
	})
}

func (c *Config) adminSaveAdminAuth(ctx *gin.Context) {
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := ctx.ShouldBindJSON(&req); err != nil || strings.TrimSpace(req.Username) == "" || strings.TrimSpace(req.Password) == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Username and password cannot be empty"})
		return
	}

	creds := AdminCredentials{
		Username: strings.TrimSpace(req.Username),
		Password: strings.TrimSpace(req.Password),
	}

	data, err := json.MarshalIndent(creds, "", "  ")
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed encoding admin credentials"})
		return
	}

	if err := ioutil.WriteFile(c.adminAuthPath, data, 0600); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed writing admin credentials: " + err.Error()})
		return
	}

	c.adminAuthMu.Lock()
	cached := creds
	c.adminAuthCached = &cached
	c.adminAuthLoaded = true
	c.adminAuthMu.Unlock()

	ctx.JSON(http.StatusOK, gin.H{
		"success":  true,
		"username": creds.Username,
		"message":  "Admin credentials updated successfully! Use your new username and password next time you log in.",
	})
}

func (c *Config) adminGetLogs(ctx *gin.Context) {
	tailStr := ctx.DefaultQuery("tail", "100")
	tail, err := strconv.Atoi(tailStr)
	if err != nil || tail <= 0 {
		tail = 100
	}
	if tail > 1000 {
		tail = 1000
	}

	if dockerSocketExists() {
		tr := &http.Transport{
			DialContext: func(ctx context.Context, proto, addr string) (net.Conn, error) {
				return net.Dial("unix", "/var/run/docker.sock")
			},
		}
		client := &http.Client{Transport: tr, Timeout: 5 * time.Second}
		apiBase := getDockerAPIBase(client)

		candidates := []string{"iptv-proxy"}
		if h, err := os.Hostname(); err == nil && h != "" {
			candidates = append([]string{h}, candidates...)
		}

		for _, name := range candidates {
			u := fmt.Sprintf("%s/containers/%s/logs?stdout=true&stderr=true&tail=%d&timestamps=false", apiBase, name, tail)
			resp, err := client.Get(u)
			if err == nil && resp.StatusCode == http.StatusOK {
				body, _ := ioutil.ReadAll(resp.Body)
				resp.Body.Close()
				parsed := parseDockerLogs(body)
				lines := strings.Split(strings.TrimSpace(parsed), "\n")
				ctx.JSON(http.StatusOK, gin.H{
					"source": "docker",
					"tail":   tail,
					"lines":  lines,
					"raw":    parsed,
				})
				return
			}
			if resp != nil {
				resp.Body.Close()
			}
		}
	}

	// Fallback to internal in-memory ring buffer
	lines := c.sysLogBuffer.TailLines(tail)
	if lines == nil {
		lines = []string{}
	}
	ctx.JSON(http.StatusOK, gin.H{
		"source": "memory",
		"tail":   tail,
		"lines":  lines,
		"raw":    strings.Join(lines, "\n"),
	})
}

func parseDockerLogs(body []byte) string {
	if len(body) == 0 {
		return ""
	}
	var out bytes.Buffer
	r := bytes.NewReader(body)
	hdr := make([]byte, 8)
	demuxed := false

	for {
		if r.Len() < 8 {
			break
		}
		_, err := io.ReadFull(r, hdr)
		if err != nil {
			break
		}
		// Docker stream multiplex header byte 0: 1=stdout, 2=stderr
		if (hdr[0] == 1 || hdr[0] == 2) && hdr[1] == 0 && hdr[2] == 0 && hdr[3] == 0 {
			demuxed = true
			size := binary.BigEndian.Uint32(hdr[4:8])
			if int(size) > r.Len() {
				io.Copy(&out, r)
				break
			}
			chunk := make([]byte, size)
			r.Read(chunk)
			out.Write(chunk)
		} else {
			break
		}
	}

	if demuxed && out.Len() > 0 {
		return out.String()
	}

	var clean bytes.Buffer
	for _, b := range body {
		if b >= 32 || b == '\n' || b == '\t' || b == '\r' || b == 27 {
			clean.WriteByte(b)
		}
	}
	return clean.String()
}
