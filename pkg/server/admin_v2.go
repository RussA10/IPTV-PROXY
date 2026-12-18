package server

import (
	"crypto/tls"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/pierre-emmanuelJ/iptv-proxy/pkg/config"
)

func (c *Config) registerAdminV2Routes(admin *gin.RouterGroup) {
	admin.GET("/api/v2/settings", c.adminV2GetSettings)
	admin.POST("/api/v2/settings", c.adminV2SaveSettings)
	admin.POST("/api/v2/api-keys", c.adminV2CreateAPIKey)
	admin.DELETE("/api/v2/api-keys/:id", c.adminV2DeleteAPIKey)
	admin.POST("/api/v2/notifications/test", c.adminV2TestNotification)

	admin.GET("/api/v2/stats", c.adminV2GetStats)
	admin.POST("/api/v2/stats/probe", c.adminV2ProbeProviders)

	admin.GET("/api/v2/system/health", c.adminV2GetSystemHealth)
	admin.GET("/api/v2/system/logs", c.adminV2GetSystemLogs)
	admin.GET("/api/v2/system/logs/download", c.adminV2DownloadSystemLogs)

	admin.GET("/api/v2/backup/export", c.adminV2ExportBackup)
	admin.POST("/api/v2/backup/import", c.adminV2ImportBackup)

	admin.GET("/api/v2/custom/overview", c.adminV2GetCustomOverview)
	admin.POST("/api/v2/custom/import", c.adminV2ImportCustom)
	admin.DELETE("/api/v2/custom/section", c.adminV2DeleteCustomSection)
	admin.DELETE("/api/v2/custom/batch/:id", c.adminV2DeleteCustomBatch)
	admin.POST("/api/v2/custom/check", c.adminV2CheckCustomLinks)
	admin.POST("/api/v2/custom/check-one", c.adminV2CheckSingleCustomLink)
}

func (c *Config) adminV2GetSettings(ctx *gin.Context) {
	if c.ProxyConfig == nil || c.ProxyConfig.Settings == nil {
		ctx.JSON(http.StatusOK, config.DefaultAppSettings())
		return
	}
	ctx.JSON(http.StatusOK, c.ProxyConfig.Settings.Get())
}

func (c *Config) adminV2SaveSettings(ctx *gin.Context) {
	if c.ProxyConfig == nil || c.ProxyConfig.Settings == nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Settings manager not initialized"})
		return
	}
	var next config.AppSettings
	if err := ctx.ShouldBindJSON(&next); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid settings payload: " + err.Error()})
		return
	}
	// Preserve existing API keys unless explicitly managed via /api/v2/api-keys
	existing := c.ProxyConfig.Settings.Get()
	if len(next.Notifications.APIKeys) == 0 && len(existing.Notifications.APIKeys) > 0 {
		next.Notifications.APIKeys = existing.Notifications.APIKeys
	}
	if err := c.ProxyConfig.Settings.Update(next); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save settings: " + err.Error()})
		return
	}
	if c.statsCollector != nil {
		c.statsCollector.AddHealthLog("info", "system", "Settings", "Global v2.0 settings updated")
	}
	ctx.JSON(http.StatusOK, gin.H{
		"status":   "saved",
		"settings": c.ProxyConfig.Settings.Get(),
	})
}

func (c *Config) adminV2CreateAPIKey(ctx *gin.Context) {
	if c.ProxyConfig == nil || c.ProxyConfig.Settings == nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Settings manager not initialized"})
		return
	}
	var req struct {
		Name string `json:"name"`
	}
	if err := ctx.ShouldBindJSON(&req); err != nil || strings.TrimSpace(req.Name) == "" {
		req.Name = "API Token"
	}
	item, err := c.ProxyConfig.Settings.CreateAPIKey(strings.TrimSpace(req.Name))
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, item)
}

func (c *Config) adminV2DeleteAPIKey(ctx *gin.Context) {
	if c.ProxyConfig == nil || c.ProxyConfig.Settings == nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Settings manager not initialized"})
		return
	}
	id := ctx.Param("id")
	if err := c.ProxyConfig.Settings.DeleteAPIKey(id); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"status": "deleted"})
}

func (c *Config) adminV2TestNotification(ctx *gin.Context) {
	if c.statsCollector == nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Stats collector not initialized"})
		return
	}
	c.statsCollector.dispatchWebhook(HealthLogEntry{
		ID:        "test",
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Level:     "info",
		Category:  "system",
		Source:    "Notification Test",
		Message:   "Test alert from IPTV Provider Manager v2.0",
	})
	ctx.JSON(http.StatusOK, gin.H{"status": "dispatched"})
}

func (c *Config) adminV2GetStats(ctx *gin.Context) {
	if c.statsCollector == nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Stats collector not initialized"})
		return
	}
	rangeKey := ctx.DefaultQuery("range", "24h")
	ctx.JSON(http.StatusOK, c.statsCollector.GetOverview(rangeKey))
}

func (c *Config) adminV2ProbeProviders(ctx *gin.Context) {
	if c.statsCollector == nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Stats collector not initialized"})
		return
	}
	c.statsCollector.ProbeProviders()
	rangeKey := ctx.DefaultQuery("range", "24h")
	ctx.JSON(http.StatusOK, c.statsCollector.GetOverview(rangeKey))
}

func (c *Config) adminV2GetSystemHealth(ctx *gin.Context) {
	if c.statsCollector == nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Stats collector not initialized"})
		return
	}
	ctx.JSON(http.StatusOK, c.statsCollector.GetSystemHealth())
}

func (c *Config) adminV2GetSystemLogs(ctx *gin.Context) {
	level := ctx.DefaultQuery("level", "ALL")
	tail, err := strconv.Atoi(ctx.DefaultQuery("tail", "200"))
	if err != nil || tail <= 0 {
		tail = 200
	}
	if c.sysLogBuffer == nil {
		ctx.JSON(http.StatusOK, gin.H{"entries": []SystemLogEntry{}})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{
		"entries": c.sysLogBuffer.Tail(tail, level),
	})
}

func (c *Config) adminV2DownloadSystemLogs(ctx *gin.Context) {
	level := ctx.DefaultQuery("level", "ALL")
	var entries []SystemLogEntry
	if c.sysLogBuffer != nil {
		entries = c.sysLogBuffer.Tail(maxSystemLogs, level)
	}
	var sb strings.Builder
	for _, e := range entries {
		sb.WriteString(fmt.Sprintf("%s [%s] %s\n", e.Timestamp, e.Level, e.Message))
	}
	ctx.Header("Content-Disposition", fmt.Sprintf("attachment; filename=iptv-proxy-logs-%s.log", time.Now().Format("20060102-150405")))
	ctx.Data(http.StatusOK, "text/plain; charset=utf-8", []byte(sb.String()))
}

type configBackupBundle struct {
	Version    string               `json:"version"`
	ExportedAt string               `json:"exported_at"`
	Settings   config.AppSettings   `json:"settings"`
	Providers  config.ProviderData  `json:"providers"`
	Users      []config.UserItem    `json:"users"`
}

func (c *Config) adminV2ExportBackup(ctx *gin.Context) {
	bundle := configBackupBundle{
		Version:    "2.0",
		ExportedAt: time.Now().UTC().Format(time.RFC3339),
	}
	if c.ProxyConfig != nil && c.ProxyConfig.Settings != nil {
		bundle.Settings = c.ProxyConfig.Settings.Get()
	}
	if c.ProxyConfig != nil && c.ProxyConfig.Provider != nil {
		c.ProxyConfig.Provider.RLock()
		bundle.Providers = c.ProxyConfig.Provider.Data
		c.ProxyConfig.Provider.RUnlock()
	}
	if c.userManager != nil {
		bundle.Users = c.userManager.GetUsers()
	}
	ctx.Header("Content-Disposition", fmt.Sprintf("attachment; filename=iptv-proxy-v2-backup-%s.json", time.Now().Format("20060102-150405")))
	ctx.JSON(http.StatusOK, bundle)
}

func (c *Config) adminV2ImportBackup(ctx *gin.Context) {
	var bundle configBackupBundle
	if err := ctx.ShouldBindJSON(&bundle); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid backup JSON: " + err.Error()})
		return
	}
	if c.ProxyConfig != nil && c.ProxyConfig.Settings != nil {
		if err := c.ProxyConfig.Settings.Update(bundle.Settings); err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to restore settings: " + err.Error()})
			return
		}
	}
	if c.ProxyConfig != nil && c.ProxyConfig.Provider != nil && (bundle.Providers.XtreamBaseURL != "" || len(bundle.Providers.Providers) > 0) {
		_ = c.ProxyConfig.Provider.Save(bundle.Providers)
	}
	if c.userManager != nil && len(bundle.Users) > 0 {
		_ = c.userManager.Save(bundle.Users)
	}
	if c.statsCollector != nil {
		c.statsCollector.AddHealthLog("info", "system", "Backup", "Configuration backup imported")
	}
	ctx.JSON(http.StatusOK, gin.H{"status": "restored"})
}

func (c *Config) adminV2GetCustomOverview(ctx *gin.Context) {
	if c.ProxyConfig == nil || c.ProxyConfig.Filters == nil {
		ctx.JSON(http.StatusOK, gin.H{
			"sections": []string{},
			"batches":  []config.CustomImportBatch{},
			"channels": []config.CustomMusicChannel{},
		})
		return
	}
	sections, batches, channels := c.ProxyConfig.Filters.GetCustomOverview()
	if sections == nil {
		sections = []string{}
	}
	ctx.JSON(http.StatusOK, gin.H{
		"sections": sections,
		"batches":  batches,
		"channels": channels,
	})
}

func (c *Config) adminV2ImportCustom(ctx *gin.Context) {
	if c.ProxyConfig == nil || c.ProxyConfig.Filters == nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "filters store not initialized"})
		return
	}
	section := strings.TrimSpace(ctx.PostForm("section"))
	if section == "" {
		section = "MUSIC | INTERNET"
	}

	fh, err := ctx.FormFile("file")
	if err != nil || fh == nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "missing playlist file"})
		return
	}
	if fh.Size > 10*1024*1024 {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "file too large (max 10 MB)"})
		return
	}
	f, errOpen := fh.Open()
	if errOpen != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "failed to read file: " + errOpen.Error()})
		return
	}
	defer f.Close()
	b, errRead := io.ReadAll(io.LimitReader(f, 10*1024*1024))
	if errRead != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "failed to read file: " + errRead.Error()})
		return
	}
	content := string(b)
	parsed := parseM3UMusicChannels(content)
	if len(parsed) == 0 {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "no valid http/https stream entries found in file"})
		return
	}

	batch, added, total, err := c.ProxyConfig.Filters.AddCustomChannelsToSection(parsed, section, fh.Filename)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "failed to save custom channels: " + err.Error()})
		return
	}
	c.invalidatePlaylistCaches()
	ctx.JSON(http.StatusOK, gin.H{
		"status": "ok",
		"batch":  batch,
		"parsed": len(parsed),
		"added":  added,
		"total":  total,
	})
}

func (c *Config) adminV2DeleteCustomSection(ctx *gin.Context) {
	if c.ProxyConfig == nil || c.ProxyConfig.Filters == nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "filters store not initialized"})
		return
	}
	name := strings.TrimSpace(ctx.Query("name"))
	if name == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "missing section name"})
		return
	}
	removed, err := c.ProxyConfig.Filters.DeleteCustomSection(name)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.invalidatePlaylistCaches()
	ctx.JSON(http.StatusOK, gin.H{"status": "deleted", "removed": removed})
}

func (c *Config) adminV2DeleteCustomBatch(ctx *gin.Context) {
	if c.ProxyConfig == nil || c.ProxyConfig.Filters == nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "filters store not initialized"})
		return
	}
	id := strings.TrimSpace(ctx.Param("id"))
	if id == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "missing batch id"})
		return
	}
	removed, err := c.ProxyConfig.Filters.DeleteCustomBatch(id)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.invalidatePlaylistCaches()
	ctx.JSON(http.StatusOK, gin.H{"status": "deleted", "removed": removed})
}

func (c *Config) adminV2CheckCustomLinks(ctx *gin.Context) {
	if c.ProxyConfig == nil || c.ProxyConfig.Filters == nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "filters store not initialized"})
		return
	}
	var req struct {
		Section string `json:"section"`
		BatchID string `json:"batch_id"`
	}
	_ = ctx.ShouldBindJSON(&req)

	_, _, channels := c.ProxyConfig.Filters.GetCustomOverview()
	var targets []config.CustomMusicChannel
	for _, ch := range channels {
		if req.BatchID != "" && ch.ImportID != req.BatchID {
			continue
		}
		if req.Section != "" && !strings.EqualFold(ch.Category, req.Section) {
			continue
		}
		targets = append(targets, ch)
	}

	client := &http.Client{Timeout: 5 * time.Second}
	results := make(map[string]string, len(targets))
	var mu sync.Mutex
	sem := make(chan struct{}, 12)
	var wg sync.WaitGroup

	for _, ch := range targets {
		wg.Add(1)
		go func(item config.CustomMusicChannel) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			status := "offline"
			httpReq, err := http.NewRequest(http.MethodGet, item.URL, nil)
			if err == nil {
				httpReq.Header.Set("User-Agent", config.DefaultUserAgent)
				resp, errDo := client.Do(httpReq)
				if errDo == nil {
					resp.Body.Close()
					if resp.StatusCode >= 200 && resp.StatusCode < 400 {
						status = "online"
					}
				}
			}
			mu.Lock()
			results[item.ID] = status
			mu.Unlock()
		}(ch)
	}
	wg.Wait()

	checkedAt := time.Now().UTC().Format(time.RFC3339)
	if err := c.ProxyConfig.Filters.UpdateCustomChannelStatuses(results, checkedAt); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	var online, offline int
	for _, st := range results {
		if st == "online" {
			online++
		} else {
			offline++
		}
	}
	ctx.JSON(http.StatusOK, gin.H{
		"checked": len(results),
		"online":  online,
		"offline": offline,
	})
}

func (c *Config) adminV2CheckSingleCustomLink(ctx *gin.Context) {
	if c.ProxyConfig == nil || c.ProxyConfig.Filters == nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "filters store not initialized"})
		return
	}
	var req struct {
		ID string `json:"id"`
	}
	if err := ctx.ShouldBindJSON(&req); err != nil || strings.TrimSpace(req.ID) == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "missing channel id"})
		return
	}
	ch, ok := c.ProxyConfig.Filters.GetCustomMusicChannelByID(req.ID)
	if !ok {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "channel not found"})
		return
	}

	tr := &http.Transport{
		TLSClientConfig:     &tls.Config{InsecureSkipVerify: true},
		MaxIdleConns:        10,
		IdleConnTimeout:     10 * time.Second,
		TLSHandshakeTimeout: 5 * time.Second,
	}
	if c.httpClient != nil && c.httpClient.Transport != nil {
		if baseTr, ok := c.httpClient.Transport.(*http.Transport); ok && baseTr.Proxy != nil {
			tr.Proxy = baseTr.Proxy
		}
	}
	client := &http.Client{Transport: tr, Timeout: 7 * time.Second}

	probeWithUA := func(ua string) (string, int, string) {
		httpReq, err := http.NewRequest(http.MethodGet, ch.URL, nil)
		if err != nil {
			return "offline", 0, err.Error()
		}
		httpReq.Header.Set("User-Agent", ua)
		httpReq.Header.Set("Accept", "*/*")
		resp, errDo := client.Do(httpReq)
		if errDo != nil {
			return "offline", 0, errDo.Error()
		}
		defer resp.Body.Close()
		if resp.StatusCode >= 200 && resp.StatusCode < 400 {
			buf := make([]byte, 512)
			_, _ = io.ReadAtLeast(io.LimitReader(resp.Body, 512), buf, 1)
			return "online", resp.StatusCode, ""
		}
		return "offline", resp.StatusCode, fmt.Sprintf("HTTP %d", resp.StatusCode)
	}

	start := time.Now()
	status, httpCode, errMsg := probeWithUA("VLC/3.0.20 LibVLC/3.0.20")
	if status != "online" && (httpCode == 403 || httpCode == 406 || httpCode == 400) {
		status, httpCode, errMsg = probeWithUA("Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/124.0.0.0 Safari/537.36")
	}
	latencyMs := time.Since(start).Milliseconds()

	checkedAt := time.Now().UTC().Format(time.RFC3339)
	_ = c.ProxyConfig.Filters.UpdateCustomChannelStatuses(map[string]string{ch.ID: status}, checkedAt)

	ctx.JSON(http.StatusOK, gin.H{
		"id":         ch.ID,
		"status":     status,
		"http_code":  httpCode,
		"latency_ms": latencyMs,
		"error":      errMsg,
	})
}
