/*
 * Iptv-Proxy is a project to proxyfie an m3u file and to proxyfie an Xtream iptv service (client API).
 * Copyright (C) 2020  Pierre-Emmanuel Jacquier
 *
 * This program is free software: you can redistribute it and/or modify
 * it under the terms of the GNU General Public License as published by
 * the Free Software Foundation, either version 3 of the License, or
 * (at your option) any later version.
 *
 * This program is distributed in the hope that it will be useful,
 * but WITHOUT ANY WARRANTY; without even the implied warranty of
 * MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
 * GNU General Public License for more details.
 *
 * You should have received a copy of the GNU General Public License
 * along with this program.  If not, see <https://www.gnu.org/licenses/>.
 */

package server

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"io/ioutil"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"path"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/jamesnetherton/m3u"
	"github.com/pierre-emmanuelJ/iptv-proxy/pkg/config"
	xtreamapi "github.com/pierre-emmanuelJ/iptv-proxy/pkg/xtream-proxy"
	uuid "github.com/satori/go.uuid"

	"github.com/gin-gonic/gin"
)

var defaultProxyfiedM3UPath = filepath.Join(os.TempDir(), uuid.NewV4().String()+".iptv-proxy.m3u")
var endpointAntiColision = strings.Split(uuid.NewV4().String(), "-")[0]

// StreamRoutingTarget maps a virtual stream ID to its upstream provider and original ID.
type StreamRoutingTarget struct {
	ProviderIndex int
	VirtualID     string
	OriginalID    string
	StreamType    string // "live", "movie", "series"
	Name          string
	Icon          string // channel logo (live), movie poster (movie), or series cover (series)
	SeriesName    string // series title for series/episode entries
	EpisodeTitle  string // formatted episode label (e.g. "S01E04 · Pilot") for series episodes
	EPGChannelID  string
	CategoryGroup string
}

// Config represent the server configuration
type Config struct {
	*config.ProxyConfig

	// M3U service part
	playlist *m3u.Playlist
	// this variable is set only for m3u proxy endpoints
	track *m3u.Track
	// path to the proxyfied m3u file
	proxyfiedM3UPath string

	endpointAntiColision string

	metadataCache    *responseCache
	metadataInFlight *inFlightGroup
	xmltvCache       *responseCache
	chunkCache       *chunkCache
	logoCache        *LogoCache
	streamHub        *StreamHub
	epgEnricher      *EPGEnricher
	userManager      *config.UserManager
	httpClient       *http.Client
	baseStreamURL    *url.URL

	streamRoutingMap      map[string]StreamRoutingTarget
	streamTypedRoutingMap map[string]StreamRoutingTarget
	fullLiveCatalogLoaded bool
	streamRoutingLock     sync.RWMutex
	vodMetadataTried      sync.Map
	seriesCacheSaveMu     sync.Mutex

	dataDir          string
	adminAuthPath    string
	adminAuthMu      sync.RWMutex
	adminAuthCached  *AdminCredentials
	adminAuthLoaded  bool
	startedAt        time.Time
	sysLogBuffer     *SystemLogBuffer

	refreshing      map[string]bool
	refreshingMutex sync.Mutex

	rotateMu       sync.Mutex
	lastRotatedAt  time.Time
	failoverEvents map[string][]time.Time
}

// NewServer initialize a new server configuration
func NewServer(cfgData *config.ProxyConfig) (*Config, error) {
	var p m3u.Playlist
	if cfgData.RemoteURL.String() != "" {
		var err error
		p, err = m3u.Parse(cfgData.RemoteURL.String())
		if err != nil {
			return nil, err
		}
	}

	if trimmedCustomId := strings.Trim(cfgData.CustomId, "/"); trimmedCustomId != "" {
		endpointAntiColision = trimmedCustomId
	}

	var baseURL *url.URL
	if cfgData.XtreamBaseURL != "" {
		var err error
		baseURL, err = url.Parse(cfgData.XtreamBaseURL)
		if err != nil {
			return nil, err
		}
	}

	cfg := &Config{
		ProxyConfig:          cfgData,
		playlist:             &p,
		track:                nil,
		proxyfiedM3UPath:     defaultProxyfiedM3UPath,
		endpointAntiColision: endpointAntiColision,
		baseStreamURL:        baseURL,
		refreshing:           make(map[string]bool),
		startedAt:            time.Now(),
	}
	cfg.metadataCache = newResponseCache(cfgData.MetadataCacheTTL)
	cfg.metadataInFlight = newInFlightGroup()
	cfg.xmltvCache = newResponseCache(cfgData.XMLTVCacheTTL)
	cfg.chunkCache = newChunkCache(15 * time.Second)
	cfg.streamHub = newStreamHub()
	cfg.streamRoutingMap = make(map[string]StreamRoutingTarget)
	cfg.streamTypedRoutingMap = make(map[string]StreamRoutingTarget)
	StartTempFileJanitor(context.Background(), 1*time.Hour)
	cfg.StartDailyMaintenanceScheduler(context.Background(), 3, 0)
	dataDir := os.Getenv("DATA_DIR")
	if dataDir == "" {
		if fi, err := os.Stat("/data"); err == nil && fi.IsDir() {
			dataDir = "/data"
		} else if fi, err := os.Stat("data"); err == nil && fi.IsDir() {
			dataDir = "data"
		} else {
			dataDir = "."
		}
	}
	if err := os.MkdirAll(dataDir, 0755); err != nil {
		log.Printf("[iptv-proxy] Warning: failed to ensure dataDir %s: %v", dataDir, err)
	}
	filtersPath := filepath.Join(dataDir, "filters.json")
	providerPath := filepath.Join(dataDir, "provider.json")
	usersPath := filepath.Join(dataDir, "users.json")
	adminAuthPath := filepath.Join(dataDir, "admin.json")
	cfg.dataDir = dataDir
	cfg.logoCache = NewLogoCache(filepath.Join(dataDir, "logo_cache"))
	cfg.adminAuthPath = adminAuthPath
	cfg.sysLogBuffer = NewSystemLogBuffer()
	cfg.ProxyConfig.Settings = config.NewSettingsManager(filepath.Join(dataDir, "settings.json"))
	cfg.loadSeriesMetadataCache()
	log.Printf("[iptv-proxy] Storage directory configured: %s (filters: %s, provider: %s, users: %s, admin: %s)", dataDir, filtersPath, providerPath, usersPath, adminAuthPath)
	cfg.ProxyConfig.Filters = config.NewFilters(filtersPath)
	cfg.ProxyConfig.Provider = config.NewProvider(providerPath, config.ProviderData{
		XtreamBaseURL:  cfgData.XtreamBaseURL,
		XtreamUser:     string(cfgData.XtreamUser),
		XtreamPassword: string(cfgData.XtreamPassword),
		Referer:        cfgData.Referer,
	})
	cfg.userManager = config.NewUserManager(usersPath, cfgData.User.String(), cfgData.Password.String())
	cfg.epgEnricher = NewEPGEnricher(filepath.Join(dataDir, "epg_sources.json"), filepath.Join(dataDir, "epg_mappings.json"))
	cfg.epgEnricher.SetActiveTargetsProvider(func() []StreamRoutingTarget {
		if !cfg.IsFullLiveCatalogLoaded() {
			return nil
		}
		return cfg.GetLiveStreamMetadataList()
	})
	cfg.epgEnricher.SetMusicInternetMatcher(func(channelName, epgID string) bool {
		if cfg.ProxyConfig == nil || cfg.ProxyConfig.Filters == nil {
			return false
		}
		nameKey := NormalizeEPGChannelKey(channelName)
		epgKey := strings.ToLower(strings.TrimSpace(epgID))
		for _, ch := range cfg.ProxyConfig.Filters.GetCustomMusicChannels() {
			if nameKey != "" && NormalizeEPGChannelKey(ch.Name) == nameKey {
				return true
			}
			if epgKey != "" && strings.ToLower(strings.TrimSpace(ch.EPGID)) == epgKey {
				return true
			}
		}
		return false
	})
	cfg.epgEnricher.SetOnUpdate(func() {
		cfg.InvalidateEPGCaches()
	})

	// Apply SOCKS / VPN proxy if configured in provider.json
	socks := cfg.ProxyConfig.Provider.GetSocksProxy()
	if socks.Enabled && socks.ProxyURL() != "" {
		pURL := socks.ProxyURL()
		os.Setenv("ALL_PROXY", pURL)
		os.Setenv("HTTP_PROXY", pURL)
		os.Setenv("HTTPS_PROXY", pURL)
		log.Printf("[iptv-proxy] Upstream VPN/SOCKS5 proxy active: %s://%s:%d", socks.Type, socks.Host, socks.Port)
	}
	cfg.httpClient = newUpstreamHTTPClient(cfg)

	provData := cfg.ProxyConfig.Provider.GetData()
	cfg.ProxyConfig.XtreamBaseURL = provData.XtreamBaseURL
	cfg.ProxyConfig.BackupURLs = provData.BackupURLs
	cfg.ProxyConfig.XtreamUser = config.CredentialString(provData.XtreamUser)

	// Auto-detect public IP if Hostname is not explicitly set
	if cfgData.HostConfig != nil && (cfgData.HostConfig.Hostname == "" || cfgData.HostConfig.Hostname == "0.0.0.0") {
		go func() {
			client := &http.Client{Timeout: 3 * time.Second}
			resp, err := client.Get("https://api.ipify.org")
			if err == nil && resp.StatusCode == http.StatusOK {
				body, _ := ioutil.ReadAll(resp.Body)
				resp.Body.Close()
				ip := strings.TrimSpace(string(body))
				if ip != "" && net.ParseIP(ip) != nil {
					cfgData.HostConfig.Hostname = ip
					log.Printf("[iptv-proxy] Auto-detected public VPS IP: %s", ip)
				}
			}
		}()
	}
	cfg.ProxyConfig.XtreamPassword = config.CredentialString(provData.XtreamPassword)
	cfg.ProxyConfig.Referer = provData.Referer
	cfg.ProxyConfig.UserAgent = provData.UserAgent
	if provData.XtreamBaseURL != "" {
		if u, err := url.Parse(provData.XtreamBaseURL); err == nil {
			cfg.baseStreamURL = u
		}
	}

	return cfg, nil
}

// ApplyProxySettings updates the active outbound SOCKS5/VPN proxy transport in real time.
func (c *Config) ApplyProxySettings(socks config.UpstreamProxySettings) {
	if socks.Enabled && socks.ProxyURL() != "" {
		pURL := socks.ProxyURL()
		os.Setenv("ALL_PROXY", pURL)
		os.Setenv("HTTP_PROXY", pURL)
		os.Setenv("HTTPS_PROXY", pURL)
		log.Printf("[iptv-proxy] Upstream VPN/SOCKS5 proxy active: %s://%s:%d", socks.Type, socks.Host, socks.Port)
	} else {
		os.Unsetenv("ALL_PROXY")
		os.Unsetenv("HTTP_PROXY")
		os.Unsetenv("HTTPS_PROXY")
		log.Println("[iptv-proxy] Upstream VPN/SOCKS5 proxy disabled (direct connection)")
	}
	oldClient := c.httpClient
	c.httpClient = newUpstreamHTTPClient(c)
	if oldClient != nil {
		if t, ok := oldClient.Transport.(*http.Transport); ok {
			t.CloseIdleConnections()
		}
	}
	provClientCacheLock.Lock()
	provClientCache = make(map[string]*xtreamapi.Client)
	provClientCacheLock.Unlock()
}

// Serve the iptv-proxy api
func (c *Config) Serve() error {
	if err := c.playlistInitialization(); err != nil {
		return err
	}

	var ginLogWriter io.Writer = os.Stdout
	if c.sysLogBuffer != nil {
		ginLogWriter = io.MultiWriter(os.Stdout, c.sysLogBuffer)
	}
	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(gin.LoggerWithConfig(gin.LoggerConfig{
		Output: ginLogWriter,
		Formatter: func(param gin.LogFormatterParams) string {
			return fmt.Sprintf("%s [GIN] %d | %10s | %15s | %-5s %s\n",
				param.TimeStamp.Format("2006/01/02 15:04:05"),
				param.StatusCode,
				param.Latency.Round(time.Millisecond),
				param.ClientIP,
				param.Method,
				param.Path,
			)
		},
		SkipPaths: []string{
			"/admin/api/logs",
			"/admin/api/streams",
			"/admin/api/vpn-proxy",
			"/admin/api/gluetun/status",
			"/admin/api/users",
			"/admin/api/admin-auth",
			"/admin/api/version",
			"/admin/api/v2/system/logs",
			"/admin/api/v2/system/health",
		},
	}))
	router.Use(cors.Default())
	group := router.Group("/")
	c.routes(group)
	c.adminRoutes(group)

	// Add a message to indicate the server is ready
	addr := fmt.Sprintf(":%d", c.HostConfig.Port)
	srv := &http.Server{
		Addr:              addr,
		Handler:           router,
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	quit, stopSignals := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stopSignals()

	errCh := make(chan error, 1)
	go func() {
		log.Printf("[iptv-proxy] Server is ready and listening on %s", addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			errCh <- err
		}
		close(errCh)
	}()

	select {
	case err := <-errCh:
		return err
	case <-quit.Done():
		log.Println("[iptv-proxy] Shutdown signal received, draining connections...")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			log.Printf("[iptv-proxy] Graceful shutdown error: %v", err)
		}
		return nil
	}
}

func (c *Config) playlistInitialization() error {
	if len(c.playlist.Tracks) == 0 {
		return nil
	}

	f, err := os.Create(c.proxyfiedM3UPath)
	if err != nil {
		return err
	}
	defer f.Close()

	return c.marshallInto(f, false)
}

// MarshallInto a *bufio.Writer a Playlist.
func (c *Config) marshallInto(into *os.File, xtream bool) error {
	return c.marshallIntoForUser(into, xtream, c.User.String(), c.Password.String())
}

// MarshallIntoForUser marshalls a Playlist into a file replacing stream URLs with user-specific credentials.
func (c *Config) marshallIntoForUser(into *os.File, xtream bool, user, password string) error {
	return c.marshallPlaylistIntoForUser(into, c.playlist, xtream, user, password)
}

type urlRewriteContext struct {
	protocol    string
	hostPort    string
	customEnd   string
	escapedUser string
	escapedPass string
	replacer    *strings.Replacer
}

func (c *Config) buildURLRewriteContext(xtream bool, user, password string) urlRewriteContext {
	protocol := "http"
	if c.HTTPS {
		protocol = "https"
	}
	customEnd := strings.Trim(c.CustomEndpoint, "/")
	if customEnd != "" {
		customEnd = "/" + customEnd
	}
	escapedUser := url.PathEscape(user)
	escapedPass := url.PathEscape(password)
	if escapedUser == "" {
		escapedUser = c.User.PathEscape()
	}
	if escapedPass == "" {
		escapedPass = c.Password.PathEscape()
	}

	var replacer *strings.Replacer
	if xtream {
		var pairs []string
		seen := make(map[string]bool)
		addPair := func(oldToken, newToken string) {
			if oldToken == "" || oldToken == newToken || seen[oldToken] {
				return
			}
			seen[oldToken] = true
			pairs = append(pairs, oldToken, newToken)
		}
		if c.XtreamUser.String() != "" && c.XtreamPassword.String() != "" {
			addPair(c.XtreamUser.PathEscape(), escapedUser)
			addPair(c.XtreamPassword.PathEscape(), escapedPass)
		}
		if c.ProxyConfig != nil && c.ProxyConfig.Provider != nil {
			for _, prov := range c.ProxyConfig.Provider.GetProviders() {
				if prov.XtreamUser != "" {
					addPair(url.PathEscape(prov.XtreamUser), escapedUser)
				}
				if prov.XtreamPassword != "" {
					addPair(url.PathEscape(prov.XtreamPassword), escapedPass)
				}
			}
		}
		if len(pairs) > 0 {
			replacer = strings.NewReplacer(pairs...)
		}
	}

	return urlRewriteContext{
		protocol:    protocol,
		hostPort:    fmt.Sprintf("%s:%d", c.HostConfig.Hostname, c.AdvertisedPort),
		customEnd:   customEnd,
		escapedUser: escapedUser,
		escapedPass: escapedPass,
		replacer:    replacer,
	}
}

func (c *Config) replaceURLWithCtx(rc urlRewriteContext, uri string, trackIndex int, xtream bool) (string, error) {
	oriURL, err := url.Parse(uri)
	if err != nil {
		return "", err
	}

	uriPath := oriURL.EscapedPath()
	if xtream {
		if rc.replacer != nil {
			uriPath = rc.replacer.Replace(uriPath)
		}
	} else {
		uriPath = path.Join("/", c.endpointAntiColision, rc.escapedUser, rc.escapedPass, strconv.Itoa(trackIndex), path.Base(uriPath))
	}

	basicAuth := oriURL.User.String()
	if basicAuth != "" {
		basicAuth += "@"
	}

	var b strings.Builder
	b.Grow(len(rc.protocol) + 3 + len(basicAuth) + len(rc.hostPort) + len(rc.customEnd) + len(uriPath))
	b.WriteString(rc.protocol)
	b.WriteString("://")
	b.WriteString(basicAuth)
	b.WriteString(rc.hostPort)
	b.WriteString(rc.customEnd)
	b.WriteString(uriPath)
	return b.String(), nil
}

func (c *Config) marshallPlaylistIntoForUser(into *os.File, playlist *m3u.Playlist, xtream bool, user, password string) error {
	filteredTrack := make([]m3u.Track, 0, len(playlist.Tracks))
	bw := bufio.NewWriterSize(into, 128*1024)
	rc := c.buildURLRewriteContext(xtream, user, password)

	ret := 0
	_, _ = bw.WriteString("#EXTM3U\n")
	var tagBuf bytes.Buffer
	var numBuf [24]byte

	for i, track := range playlist.Tracks {
		uri, err := c.replaceURLWithCtx(rc, track.URI, i-ret, xtream)
		if err != nil {
			ret++
			log.Printf("ERROR: track: %s: %s", track.Name, err)
			continue
		}

		tagBuf.Reset()
		tagBuf.WriteString("#EXTINF:")
		tagBuf.Write(strconv.AppendInt(numBuf[:0], int64(track.Length), 10))
		tagBuf.WriteByte(' ')
		for idx := range track.Tags {
			tagBuf.WriteString(track.Tags[idx].Name)
			tagBuf.WriteString(`="`)
			tagBuf.WriteString(strings.ReplaceAll(track.Tags[idx].Value, `"`, `\"`))
			tagBuf.WriteByte('"')
			if idx < len(track.Tags)-1 {
				tagBuf.WriteByte(' ')
			}
		}
		tagBuf.WriteString(", ")
		tagBuf.WriteString(track.Name)
		tagBuf.WriteByte('\n')
		tagBuf.WriteString(uri)
		tagBuf.WriteByte('\n')

		_, _ = bw.Write(tagBuf.Bytes())
		filteredTrack = append(filteredTrack, track)
	}
	playlist.Tracks = filteredTrack

	return bw.Flush()
}

// ReplaceURL replace original playlist url by proxy url
func (c *Config) replaceURL(uri string, trackIndex int, xtream bool) (string, error) {
	return c.replaceURLForUser(uri, trackIndex, xtream, c.User.String(), c.Password.String())
}

// ReplaceURLForUser replaces original playlist url with proxy url pointing to the specific authenticated user
func (c *Config) replaceURLForUser(uri string, trackIndex int, xtream bool, user, password string) (string, error) {
	rc := c.buildURLRewriteContext(xtream, user, password)
	return c.replaceURLWithCtx(rc, uri, trackIndex, xtream)
}

type dnsCacheEntry struct {
	ip        string
	expiresAt time.Time
}

var (
	upstreamDNSCache   = make(map[string]dnsCacheEntry)
	upstreamDNSCacheMu sync.RWMutex
)

const upstreamDNSCacheTTL = 5 * time.Minute

func newCachingDialContext(baseDialer *net.Dialer) func(ctx context.Context, network, addr string) (net.Conn, error) {
	return func(ctx context.Context, network, addr string) (net.Conn, error) {
		host, port, err := net.SplitHostPort(addr)
		if err != nil || host == "" || net.ParseIP(host) != nil {
			return baseDialer.DialContext(ctx, network, addr)
		}

		lowerHost := strings.ToLower(host)
		now := time.Now()
		upstreamDNSCacheMu.RLock()
		cached, ok := upstreamDNSCache[lowerHost]
		upstreamDNSCacheMu.RUnlock()
		if ok && now.Before(cached.expiresAt) && cached.ip != "" {
			conn, dialErr := baseDialer.DialContext(ctx, network, net.JoinHostPort(cached.ip, port))
			if dialErr == nil {
				return conn, nil
			}
			// Cached IP failed to connect; evict and fall back to fresh DNS resolution
			upstreamDNSCacheMu.Lock()
			delete(upstreamDNSCache, lowerHost)
			upstreamDNSCacheMu.Unlock()
		}

		ips, lookupErr := net.DefaultResolver.LookupIPAddr(ctx, host)
		if lookupErr != nil || len(ips) == 0 {
			return baseDialer.DialContext(ctx, network, addr)
		}

		selectedIP := ips[0].IP.String()
		for _, candidate := range ips {
			if ipv4 := candidate.IP.To4(); ipv4 != nil {
				selectedIP = ipv4.String()
				break
			}
		}

		upstreamDNSCacheMu.Lock()
		if len(upstreamDNSCache) > 1024 {
			for k, v := range upstreamDNSCache {
				if now.After(v.expiresAt) {
					delete(upstreamDNSCache, k)
				}
			}
		}
		upstreamDNSCache[lowerHost] = dnsCacheEntry{
			ip:        selectedIP,
			expiresAt: now.Add(upstreamDNSCacheTTL),
		}
		upstreamDNSCacheMu.Unlock()

		return baseDialer.DialContext(ctx, network, net.JoinHostPort(selectedIP, port))
	}
}

func newUpstreamHTTPClient(cfg *Config) *http.Client {
	var proxyURL *url.URL
	proxyFunc := http.ProxyFromEnvironment
	for _, envKey := range []string{"ALL_PROXY", "all_proxy", "HTTPS_PROXY", "https_proxy", "HTTP_PROXY", "http_proxy"} {
		if val := os.Getenv(envKey); val != "" {
			if u, err := url.Parse(val); err == nil {
				proxyURL = u
				proxyFunc = http.ProxyURL(u)
				break
			}
		}
	}

	baseDialer := &net.Dialer{
		Timeout:   10 * time.Second,
		KeepAlive: 30 * time.Second,
	}
	dialCtx := baseDialer.DialContext
	// When connecting directly (or via HTTP proxy where DialContext resolves target/proxy),
	// cache DNS lookups in memory for 5 minutes to avoid recurring 60s TTL DNS penalties.
	// Note: for SOCKS5 proxies, Go's x/net/proxy handles remote SOCKS5 hostname resolution directly.
	if proxyURL == nil || !strings.HasPrefix(strings.ToLower(proxyURL.Scheme), "socks") {
		dialCtx = newCachingDialContext(baseDialer)
	}

	transport := &http.Transport{
		Proxy:                 proxyFunc,
		DialContext:           dialCtx,
		ForceAttemptHTTP2:     false,
		MaxIdleConns:          256,
		MaxIdleConnsPerHost:   64,
		MaxConnsPerHost:       128,
		IdleConnTimeout:       60 * time.Second,
		TLSHandshakeTimeout:   10 * time.Second,
		ResponseHeaderTimeout: 20 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
		WriteBufferSize:       32 * 1024,
		ReadBufferSize:        64 * 1024,
	}

	return &http.Client{
		Transport: transport,
		Timeout:   0,
	}
}

// isProxyError checks if an error originates from the outbound SOCKS/HTTP proxy transport
// rather than the upstream IPTV provider itself.
func isProxyError(err error) bool {
	if err == nil {
		return false
	}
	s := strings.ToLower(err.Error())
	return strings.Contains(s, "socks") ||
		strings.Contains(s, "proxyconnect") ||
		strings.Contains(s, "authentication failed")
}

// isTransientNetworkOrProxyErr checks if an error is likely a brief network or SOCKS proxy glitch
// that should be retried before aborting or triggering provider failover.
func isTransientNetworkOrProxyErr(err error) bool {
	if err == nil {
		return false
	}
	s := strings.ToLower(err.Error())
	return strings.Contains(s, "socks") ||
		strings.Contains(s, "proxyconnect") ||
		strings.Contains(s, "authentication failed") ||
		strings.Contains(s, "connection reset") ||
		strings.Contains(s, "broken pipe") ||
		strings.Contains(s, "connection refused") ||
		strings.Contains(s, "timeout") ||
		strings.Contains(s, "eof")
}

// doRequestWithProxyRetry executes an HTTP request, automatically retrying up to 2 times
// with backoff and idle connection flushing if a transient SOCKS/proxy or network handshake error occurs.
func (c *Config) doRequestWithProxyRetry(client *http.Client, req *http.Request) (*http.Response, error) {
	if client == nil {
		client = http.DefaultClient
	}

	resp, err := client.Do(req)
	if err == nil && resp.StatusCode < 400 {
		return resp, nil
	}

	if err != nil && isTransientNetworkOrProxyErr(err) {
		proxyFailure := isProxyError(err)
		for attempt := 1; attempt <= 2; attempt++ {
			if resp != nil && resp.Body != nil {
				resp.Body.Close()
			}
			// Only flush the global idle pool when the local SOCKS/HTTP proxy itself failed;
			// avoid tearing down healthy Keep-Alive sockets of other active streams on isolated upstream blips.
			if proxyFailure {
				if t, ok := client.Transport.(*http.Transport); ok {
					t.CloseIdleConnections()
				}
			}
			backoff := time.Duration(attempt*300) * time.Millisecond
			log.Printf("[iptv-proxy] Transient proxy/network glitch on %s (attempt %d/2: %v); auto-retrying in %v...", req.URL.Host, attempt, err, backoff)
			time.Sleep(backoff)

			retryReq := req.Clone(req.Context())
			// Force a fresh TCP connection for this specific retry without dropping other streams' idle sockets
			retryReq.Close = !proxyFailure
			if req.GetBody != nil {
				if body, bErr := req.GetBody(); bErr == nil {
					retryReq.Body = body
				}
			}
			resp, err = client.Do(retryReq)
			if err == nil && resp.StatusCode < 400 {
				log.Printf("[iptv-proxy] Auto-recovered from proxy glitch on attempt %d for %s", attempt, req.URL.Host)
				return resp, nil
			}
		}
	}

	return resp, err
}

// GetUpstreamUserAgent returns configured masquerade User-Agent or default Chrome UA.
func (c *Config) GetUpstreamUserAgent() string {
	if c != nil && c.ProxyConfig != nil && c.ProxyConfig.UserAgent != "" {
		return c.ProxyConfig.UserAgent
	}
	return config.DefaultUserAgent
}

// GetAllProviderURLs returns all configured URLs (active URL followed by backup URLs).
func (c *Config) GetAllProviderURLs() []string {
	if c.ProxyConfig != nil && c.ProxyConfig.Provider != nil {
		return c.ProxyConfig.Provider.GetAllURLs()
	}
	if c.XtreamBaseURL != "" {
		return []string{c.XtreamBaseURL}
	}
	return nil
}

// isFailoverEligibleStatus returns true only for server-side outages or rate limiting,
// avoiding unnecessary provider failover/rotation on 400/401/403/404 channel or auth errors.
func isFailoverEligibleStatus(statusCode int) bool {
	return statusCode >= 500 || statusCode == http.StatusTooManyRequests
}

const (
	autoRotateFailureThreshold = 3
	autoRotateFailureWindow    = 30 * time.Second
	autoRotateCooldown         = 2 * time.Minute
)

// TryAutoRotateToURL records a successful stream failover and promotes newURL globally only after
// repeated failures within a short window and outside the rotation cooldown. It clears only chunkCache
// so healthy metadata/EPG caches stay warm for all connected viewers.
func (c *Config) TryAutoRotateToURL(newURL string) bool {
	newClean := strings.TrimRight(strings.TrimSpace(newURL), "/")
	if newClean == "" {
		return false
	}

	now := time.Now()
	c.rotateMu.Lock()
	if c.XtreamBaseURL == newClean {
		c.rotateMu.Unlock()
		return false
	}
	if !c.lastRotatedAt.IsZero() && now.Sub(c.lastRotatedAt) < autoRotateCooldown {
		c.rotateMu.Unlock()
		log.Printf("[iptv-proxy] Skipping global auto-rotation to %q (cooldown active, %v remaining)", newClean, (autoRotateCooldown - now.Sub(c.lastRotatedAt)).Truncate(time.Second))
		return false
	}
	if c.failoverEvents == nil {
		c.failoverEvents = make(map[string][]time.Time)
	}
	cutoff := now.Add(-autoRotateFailureWindow)
	recent := c.failoverEvents[newClean][:0]
	for _, ts := range c.failoverEvents[newClean] {
		if ts.After(cutoff) {
			recent = append(recent, ts)
		}
	}
	recent = append(recent, now)
	c.failoverEvents[newClean] = recent
	if len(recent) < autoRotateFailureThreshold {
		c.rotateMu.Unlock()
		log.Printf("[iptv-proxy] Stream failover succeeded via %q (%d/%d failures in %v before global rotation)", newClean, len(recent), autoRotateFailureThreshold, autoRotateFailureWindow)
		return false
	}
	c.lastRotatedAt = now
	delete(c.failoverEvents, newClean)
	c.rotateMu.Unlock()

	c.rotateProviderToURLInternal("", newClean, false)
	return true
}

// RotateToURL switches the active provider URL to newURL, updates referer, baseStreamURL, and flushes caches.
func (c *Config) RotateToURL(newURL string) {
	c.RotateProviderToURL("", newURL)
}

// RotateProviderToURL switches the active server URL for a specific provider (or global primary), updates referer, baseStreamURL, and flushes caches.
func (c *Config) RotateProviderToURL(providerID string, newURL string) {
	c.rotateProviderToURLInternal(providerID, newURL, true)
}

func (c *Config) rotateProviderToURLInternal(providerID string, newURL string, flushAllCaches bool) {
	newClean := strings.TrimRight(strings.TrimSpace(newURL), "/")
	if newClean == "" {
		return
	}

	c.rotateMu.Lock()
	oldURL := c.XtreamBaseURL
	c.XtreamBaseURL = newClean
	c.Referer = newClean
	c.ProxyConfig.XtreamBaseURL = newClean
	c.ProxyConfig.Referer = newClean

	if u, err := url.Parse(newClean); err == nil {
		c.baseStreamURL = u
	}
	c.lastRotatedAt = time.Now()
	c.rotateMu.Unlock()

	log.Printf("[iptv-proxy] Switching provider %q base URL from %q to %q (flushAllCaches=%t)", providerID, oldURL, newClean, flushAllCaches)

	if c.ProxyConfig.Provider != nil {
		if err := c.ProxyConfig.Provider.SetActiveURLForProvider(providerID, newClean); err != nil {
			log.Printf("[iptv-proxy] Error persisting rotated active URL: %v", err)
		}
		c.ProxyConfig.BackupURLs = c.ProxyConfig.Provider.GetData().BackupURLs
	}

	if flushAllCaches {
		if c.metadataCache != nil {
			c.metadataCache.Clear()
		}
		if c.xmltvCache != nil {
			c.xmltvCache.Clear()
		}
	}
	if c.chunkCache != nil {
		c.chunkCache.Clear()
	}
}

// ReplaceBaseURL replaces scheme and host of a given target URL with the newBaseURL.
func (c *Config) ReplaceBaseURL(targetURL *url.URL, newBaseURL string) (*url.URL, error) {
	parsedBase, err := url.Parse(strings.TrimRight(newBaseURL, "/"))
	if err != nil {
		return nil, err
	}

	res := *targetURL
	res.Scheme = parsedBase.Scheme
	res.Host = parsedBase.Host
	return &res, nil
}

func mergeStreamRoutingTarget(existing, incoming StreamRoutingTarget) StreamRoutingTarget {
	if existing.StreamType != "" && incoming.StreamType != "" && existing.StreamType != incoming.StreamType {
		return incoming
	}
	if incoming.CategoryGroup == "" {
		incoming.CategoryGroup = existing.CategoryGroup
	}
	if incoming.Name == "" {
		incoming.Name = existing.Name
	}
	if incoming.Icon == "" {
		incoming.Icon = existing.Icon
	}
	if incoming.SeriesName == "" {
		incoming.SeriesName = existing.SeriesName
	}
	if incoming.EpisodeTitle == "" {
		incoming.EpisodeTitle = existing.EpisodeTitle
	}
	if incoming.EPGChannelID == "" {
		incoming.EPGChannelID = existing.EPGChannelID
	}
	return incoming
}

// RegisterStreamTarget saves the mapping between a virtual stream ID and its upstream target.
func (c *Config) RegisterStreamTarget(virtualID string, target StreamRoutingTarget) {
	if c == nil {
		return
	}
	c.streamRoutingLock.Lock()
	if c.streamRoutingMap == nil {
		c.streamRoutingMap = make(map[string]StreamRoutingTarget)
	}
	if c.streamTypedRoutingMap == nil {
		c.streamTypedRoutingMap = make(map[string]StreamRoutingTarget)
	}
	typedTarget := target
	if typedTarget.StreamType != "" {
		typedKey := typedTarget.StreamType + ":" + virtualID
		if existing, ok := c.streamTypedRoutingMap[typedKey]; ok {
			typedTarget = mergeStreamRoutingTarget(existing, typedTarget)
		}
		c.streamTypedRoutingMap[typedKey] = typedTarget
	}
	untypedTarget := typedTarget
	if existing, ok := c.streamRoutingMap[virtualID]; ok {
		untypedTarget = mergeStreamRoutingTarget(existing, untypedTarget)
	}
	c.streamRoutingMap[virtualID] = untypedTarget
	c.streamRoutingLock.Unlock()
}

// RegisterStreamTargetsBatch saves multiple mappings between virtual stream IDs and their upstream targets with a single lock.
func (c *Config) RegisterStreamTargetsBatch(targets map[string]StreamRoutingTarget) {
	if c == nil || len(targets) == 0 {
		return
	}
	c.streamRoutingLock.Lock()
	if c.streamRoutingMap == nil {
		c.streamRoutingMap = make(map[string]StreamRoutingTarget, len(targets))
	}
	if c.streamTypedRoutingMap == nil {
		c.streamTypedRoutingMap = make(map[string]StreamRoutingTarget, len(targets))
	}
	for k, v := range targets {
		typedTarget := v
		if typedTarget.StreamType != "" {
			typedKey := typedTarget.StreamType + ":" + k
			if existing, ok := c.streamTypedRoutingMap[typedKey]; ok {
				typedTarget = mergeStreamRoutingTarget(existing, typedTarget)
			}
			c.streamTypedRoutingMap[typedKey] = typedTarget
		}
		untypedTarget := typedTarget
		if existing, ok := c.streamRoutingMap[k]; ok {
			untypedTarget = mergeStreamRoutingTarget(existing, untypedTarget)
		}
		c.streamRoutingMap[k] = untypedTarget
	}
	c.streamRoutingLock.Unlock()
}

// IsFullLiveCatalogLoaded reports whether the complete live stream catalog (across all categories) has been registered.
func (c *Config) IsFullLiveCatalogLoaded() bool {
	if c == nil {
		return false
	}
	c.streamRoutingLock.RLock()
	defer c.streamRoutingLock.RUnlock()
	return c.fullLiveCatalogLoaded
}

// MarkFullLiveCatalogLoaded marks the full live stream catalog as loaded and triggers safe EPG schedule pruning.
func (c *Config) MarkFullLiveCatalogLoaded() {
	if c == nil {
		return
	}
	c.streamRoutingLock.Lock()
	c.fullLiveCatalogLoaded = true
	c.streamRoutingLock.Unlock()
	if c.epgEnricher != nil {
		c.epgEnricher.PruneUnusedPrograms()
	}
}

const maxPersistedSeriesEpisodes = 25000

func (c *Config) seriesMetadataCachePath() string {
	if c == nil || c.dataDir == "" {
		return ""
	}
	return filepath.Join(c.dataDir, "series_metadata_cache.json")
}

func (c *Config) loadSeriesMetadataCache() {
	cachePath := c.seriesMetadataCachePath()
	if cachePath == "" {
		return
	}
	data, err := ioutil.ReadFile(cachePath)
	if err != nil {
		return
	}
	var cached map[string]StreamRoutingTarget
	if err := json.Unmarshal(data, &cached); err != nil || len(cached) == 0 {
		return
	}
	batch := make(map[string]StreamRoutingTarget, len(cached))
	for epID, target := range cached {
		epID = strings.TrimSpace(epID)
		if epID == "" {
			continue
		}
		if target.VirtualID == "" {
			target.VirtualID = epID
		}
		if target.OriginalID == "" {
			target.OriginalID = epID
		}
		if target.StreamType == "" {
			target.StreamType = "series_episode"
		}
		batch[epID] = target
	}
	if len(batch) > 0 {
		c.RegisterStreamTargetsBatch(batch)
		log.Printf("[iptv-proxy] Loaded %d cached series episode metadata entries from %s", len(batch), cachePath)
	}
}

func (c *Config) saveSeriesMetadataCache() error {
	cachePath := c.seriesMetadataCachePath()
	if cachePath == "" {
		return nil
	}
	c.seriesCacheSaveMu.Lock()
	defer c.seriesCacheSaveMu.Unlock()

	c.streamRoutingLock.RLock()
	snapshot := make(map[string]StreamRoutingTarget)
	for typedKey, target := range c.streamTypedRoutingMap {
		if !strings.HasPrefix(typedKey, "series_episode:") {
			continue
		}
		epID := strings.TrimPrefix(typedKey, "series_episode:")
		if epID == "" {
			continue
		}
		if target.SeriesName == "" && target.Name == "" && target.EpisodeTitle == "" && target.Icon == "" {
			continue
		}
		snapshot[epID] = target
		if len(snapshot) >= maxPersistedSeriesEpisodes {
			break
		}
	}
	c.streamRoutingLock.RUnlock()

	if len(snapshot) == 0 {
		return nil
	}
	payload, err := json.Marshal(snapshot)
	if err != nil {
		return err
	}
	tmpPath := cachePath + ".tmp"
	if err := ioutil.WriteFile(tmpPath, payload, 0644); err != nil {
		return err
	}
	if err := os.Rename(tmpPath, cachePath); err != nil {
		_ = os.Remove(tmpPath)
		return err
	}
	return nil
}

func (c *Config) saveSeriesMetadataCacheAsync() {
	if c == nil || c.dataDir == "" {
		return
	}
	go func() {
		if err := c.saveSeriesMetadataCache(); err != nil {
			log.Printf("[iptv-proxy] Warning: failed to persist series metadata cache: %v", err)
		}
	}()
}

// LookupStreamMetadata looks up stored channel metadata (Name, EPGChannelID, etc.) for a stream ID.
func (c *Config) LookupStreamMetadata(rawID string) (StreamRoutingTarget, bool) {
	return c.LookupStreamMetadataByType("", rawID)
}

// SnapshotCategoryGroups returns a point-in-time map of stream ID -> CategoryGroup under a single RLock.
func (c *Config) SnapshotCategoryGroups() map[string]string {
	if c == nil {
		return nil
	}
	c.streamRoutingLock.RLock()
	defer c.streamRoutingLock.RUnlock()
	if len(c.streamRoutingMap) == 0 {
		return nil
	}
	out := make(map[string]string, len(c.streamRoutingMap)/4)
	for k, v := range c.streamRoutingMap {
		if v.CategoryGroup != "" {
			out[k] = v.CategoryGroup
		}
	}
	return out
}

// LookupStreamMetadataByType looks up stored metadata prioritizing a specific stream type ("live", "movie", "series").
func (c *Config) LookupStreamMetadataByType(streamType, rawID string) (StreamRoutingTarget, bool) {
	if c == nil {
		return StreamRoutingTarget{}, false
	}
	rawID = strings.TrimSpace(rawID)
	base := path.Base(rawID)
	ext := path.Ext(base)
	clean := strings.TrimSuffix(base, ext)

	c.streamRoutingLock.RLock()
	defer c.streamRoutingLock.RUnlock()
	if streamType != "" && c.streamTypedRoutingMap != nil {
		if t, ok := c.streamTypedRoutingMap[streamType+":"+clean]; ok {
			return t, true
		}
		if t, ok := c.streamTypedRoutingMap[streamType+":"+base]; ok {
			return t, true
		}
	}
	if c.streamRoutingMap == nil {
		return StreamRoutingTarget{}, false
	}
	if t, ok := c.streamRoutingMap[clean]; ok {
		if streamType == "" || t.StreamType == "" || t.StreamType == streamType {
			return t, true
		}
	}
	if t, ok := c.streamRoutingMap[base]; ok {
		if streamType == "" || t.StreamType == "" || t.StreamType == streamType {
			return t, true
		}
	}
	return StreamRoutingTarget{}, false
}

// StartDailyMaintenanceScheduler runs a daily maintenance window at the given local hour/minute
// (e.g. 03:00). If no viewers are currently connected, it refreshes stale EPG sources, clears
// temporary response/chunk caches, and returns unused memory to the OS.
func (c *Config) StartDailyMaintenanceScheduler(ctx context.Context, hour, minute int) {
	if c == nil {
		return
	}
	go func() {
		for {
			now := time.Now()
			next := time.Date(now.Year(), now.Month(), now.Day(), hour, minute, 0, 0, now.Location())
			if !next.After(now) {
				next = next.Add(24 * time.Hour)
			}
			timer := time.NewTimer(time.Until(next))
			select {
			case <-ctx.Done():
				timer.Stop()
				return
			case <-timer.C:
			}

			// Only run maintenance when no active viewers are watching streams.
			if c.streamHub != nil && c.streamHub.HasActiveViewers() {
				log.Printf("[iptv-proxy] Daily maintenance (%02d:%02d) skipped: active stream viewers detected", hour, minute)
				continue
			}

			log.Printf("[iptv-proxy] Daily maintenance (%02d:%02d) starting: 0 active viewers", hour, minute)
			if c.epgEnricher != nil {
				c.epgEnricher.RefreshAll(false)
			}
			c.InvalidateEPGCaches()
			if c.chunkCache != nil {
				c.chunkCache.Clear()
			}
			runtime.GC()
			debug.FreeOSMemory()
			log.Printf("[iptv-proxy] Daily maintenance (%02d:%02d) completed", hour, minute)
		}
	}()
}

// InvalidateEPGCaches clears all cached XMLTV, Xtream metadata, and M3U responses
// so updated EPG mappings or refreshed sources are served immediately to clients.
func (c *Config) InvalidateEPGCaches() {
	if c == nil {
		return
	}
	if c.xmltvCache != nil {
		c.xmltvCache.Clear()
	}
	if c.metadataCache != nil {
		c.metadataCache.Clear()
	}
	xtreamM3uCacheLock.Lock()
	xtreamM3uCache = map[string]cacheMeta{}
	xtreamM3uCacheLock.Unlock()

	rawPlaylistCacheLock.Lock()
	rawPlaylistCache = map[string]*m3u.Playlist{}
	rawPlaylistCacheTime = map[string]time.Time{}
	rawPlaylistCacheLock.Unlock()
}

// InvalidateEPGCachesForMapping clears XMLTV, M3U, and EPG-carrying metadata caches
// without wiping unrelated VOD/Series/Category caches from the upstream provider.
func (c *Config) InvalidateEPGCachesForMapping() {
	if c == nil {
		return
	}
	if c.xmltvCache != nil {
		c.xmltvCache.Clear()
	}
	if c.metadataCache != nil {
		c.metadataCache.DeletePrefixes(
			"get_live_streams",
			"get_short_epg",
			"get_simple_data_table",
			"get_simple_date_table",
			"admin_epg_live_streams",
		)
	}
	xtreamM3uCacheLock.Lock()
	xtreamM3uCache = map[string]cacheMeta{}
	xtreamM3uCacheLock.Unlock()

	rawPlaylistCacheLock.Lock()
	rawPlaylistCache = map[string]*m3u.Playlist{}
	rawPlaylistCacheTime = map[string]time.Time{}
	rawPlaylistCacheLock.Unlock()
}

// GetLiveStreamMetadataList returns all cached live stream metadata entries.
func (c *Config) GetLiveStreamMetadataList() []StreamRoutingTarget {
	if c == nil {
		return nil
	}
	c.streamRoutingLock.RLock()
	defer c.streamRoutingLock.RUnlock()
	if len(c.streamRoutingMap) == 0 {
		return nil
	}
	out := make([]StreamRoutingTarget, 0, len(c.streamRoutingMap))
	for k, v := range c.streamRoutingMap {
		if v.StreamType == "live" && v.Name != "" {
			if v.VirtualID == "" {
				v.VirtualID = k
			}
			out = append(out, v)
		}
	}
	return out
}

// EnsureLiveStreamMetadataLoaded pre-populates stream targets from the primary provider if the catalog is empty.
func (c *Config) EnsureLiveStreamMetadataLoaded() {
	if c.IsFullLiveCatalogLoaded() {
		return
	}
	enabled := c.GetEnabledProvidersOrFallback()
	if len(enabled) == 0 {
		return
	}
	client, err := getClientForProvider(enabled[0])
	if err != nil {
		return
	}
	categoryGroups := make(map[string]string)
	if categories, err := client.GetLiveCategories(); err == nil {
		for _, category := range categories {
			categoryGroups[fmt.Sprint(category.ID)] = epgGroupFromCategoryName(category.Name)
		}
	}
	live, err := client.GetLiveStreams("")
	if err != nil || len(live) == 0 {
		return
	}
	batch := make(map[string]StreamRoutingTarget, len(live))
	for _, stream := range live {
		rawID := fmt.Sprint(stream.ID)
		categoryGroup := categoryGroups[fmt.Sprint(stream.CategoryID)]
		epgID := stream.EPGChannelID
		if c.epgEnricher != nil {
			epgID = c.epgEnricher.ResolveChannelEPGIDForGroup(rawID, stream.Name, epgID, categoryGroup)
		}
		batch[rawID] = StreamRoutingTarget{
			ProviderIndex: 0,
			VirtualID:     rawID,
			OriginalID:    rawID,
			StreamType:    "live",
			Name:          stream.Name,
			Icon:          stream.Icon,
			EPGChannelID:  epgID,
			CategoryGroup: categoryGroup,
		}
	}
	c.RegisterStreamTargetsBatch(batch)
	c.MarkFullLiveCatalogLoaded()
}

// ResolveTargetStream resolves which upstream provider and original stream ID a client request belongs to.
func (c *Config) ResolveTargetStream(streamType string, rawID string) (config.ProviderItem, string) {
	var enabled []config.ProviderItem
	if c != nil && c.ProxyConfig != nil && c.ProxyConfig.Provider != nil {
		enabled = c.ProxyConfig.Provider.GetEnabledProviders()
	}

	if len(enabled) == 0 {
		return config.ProviderItem{
			XtreamBaseURL:  c.XtreamBaseURL,
			XtreamUser:     string(c.XtreamUser),
			XtreamPassword: string(c.XtreamPassword),
			Referer:        c.Referer,
			UserAgent:      c.GetUpstreamUserAgent(),
		}, rawID
	}

	ext := path.Ext(rawID)
	base := strings.TrimSuffix(rawID, ext)

	// 1. Check in-memory map
	c.streamRoutingLock.RLock()
	if target, found := c.streamRoutingMap[base]; found {
		c.streamRoutingLock.RUnlock()
		if target.ProviderIndex >= 0 && target.ProviderIndex < len(enabled) {
			return enabled[target.ProviderIndex], target.OriginalID + ext
		}
	} else {
		c.streamRoutingLock.RUnlock()
	}

	// 2. Check alphanumeric prefix format: p<index>_<id>
	if strings.HasPrefix(base, "p") && strings.Contains(base, "_") {
		parts := strings.SplitN(base, "_", 2)
		if idx, err := strconv.Atoi(parts[0][1:]); err == nil && idx >= 0 && idx < len(enabled) {
			return enabled[idx], parts[1] + ext
		}
	}

	// 3. Check numeric deterministic offset (bit-shifted or legacy format)
	if num, err := strconv.Atoi(base); err == nil {
		if idx, origNum, ok := DecodeVirtualStreamID(num, len(enabled)); ok {
			return enabled[idx], fmt.Sprintf("%d%s", origNum, ext)
		}
	}

	// Default to first enabled provider
	return enabled[0], rawID
}

// FindProviderIndex returns the index of a given provider in the enabled providers slice.
func (c *Config) FindProviderIndex(prov config.ProviderItem) int {
	if c == nil || c.ProxyConfig == nil || c.ProxyConfig.Provider == nil {
		return 0
	}
	enabled := c.ProxyConfig.Provider.GetEnabledProviders()
	for i, p := range enabled {
		if p.ID == prov.ID || (p.XtreamBaseURL == prov.XtreamBaseURL && p.XtreamUser == prov.XtreamUser) {
			return i
		}
	}
	return 0
}

// GetEnabledProvidersOrFallback returns enabled providers, falling back to legacy single provider fields if empty.
func (c *Config) GetEnabledProvidersOrFallback() []config.ProviderItem {
	var enabled []config.ProviderItem
	if c != nil && c.ProxyConfig != nil && c.ProxyConfig.Provider != nil {
		enabled = c.ProxyConfig.Provider.GetEnabledProviders()
	}
	if len(enabled) == 0 {
		if c == nil || (c.XtreamBaseURL == "" && string(c.XtreamUser) == "") {
			return nil
		}
		return []config.ProviderItem{
			{
				ID:             "provider_1",
				Name:           "Primary Provider",
				Enabled:        true,
				XtreamBaseURL:  c.XtreamBaseURL,
				BackupURLs:     c.BackupURLs,
				XtreamUser:     string(c.XtreamUser),
				XtreamPassword: string(c.XtreamPassword),
				Referer:        c.Referer,
				UserAgent:      c.GetUpstreamUserAgent(),
			},
		}
	}
	return enabled
}

// IsSharedStreamEnabled checks whether shared stream relay multiplexing is enabled in provider settings.
func (c *Config) IsSharedStreamEnabled() bool {
	if c != nil && c.ProxyConfig != nil && c.ProxyConfig.Provider != nil {
		return c.ProxyConfig.Provider.IsStreamRelayEnabled()
	}
	return false
}

// IsPassOriginalUserAgent checks whether client's original User-Agent should be passed to upstream.
func (c *Config) IsPassOriginalUserAgent() bool {
	if c != nil && c.ProxyConfig != nil && c.ProxyConfig.Provider != nil {
		return c.ProxyConfig.Provider.IsPassOriginalUserAgent()
	}
	return false
}
