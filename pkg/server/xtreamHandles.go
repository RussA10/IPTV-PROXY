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
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/ioutil"
	"log"
	"math"
	"net"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	gojson "github.com/goccy/go-json"
	"github.com/jamesnetherton/m3u"
	"github.com/pierre-emmanuelJ/iptv-proxy/pkg/config"
	xtreamapi "github.com/pierre-emmanuelJ/iptv-proxy/pkg/xtream-proxy"
	uuid "github.com/satori/go.uuid"
	xtream "github.com/tellytv/go.xtream-codes"
)

var (
	provClientCache     = map[string]*xtreamapi.Client{}
	provClientCacheLock = sync.RWMutex{}
)

func invalidateClientForProvider(prov config.ProviderItem) {
	cacheKey := prov.XtreamUser + ":" + prov.XtreamPassword + "@" + prov.XtreamBaseURL
	provClientCacheLock.Lock()
	delete(provClientCache, cacheKey)
	provClientCacheLock.Unlock()
}

func clearAllClientCaches() {
	provClientCacheLock.RLock()
	defer provClientCacheLock.RUnlock()
	for _, cli := range provClientCache {
		if cli != nil {
			cli.ClearCategoryCache()
		}
	}
}

func getClientForProvider(prov config.ProviderItem) (*xtreamapi.Client, error) {
	cacheKey := prov.XtreamUser + ":" + prov.XtreamPassword + "@" + prov.XtreamBaseURL
	provClientCacheLock.RLock()
	if cli, ok := provClientCache[cacheKey]; ok && cli != nil {
		provClientCacheLock.RUnlock()
		return cli, nil
	}
	provClientCacheLock.RUnlock()

	urls := []string{prov.XtreamBaseURL}
	urls = append(urls, prov.BackupURLs...)
	var lastErr error
	for _, u := range urls {
		uClean := config.CleanURL(u)
		if uClean == "" {
			continue
		}
		ref := prov.Referer
		ua := prov.UserAgent
		if ua == "" {
			ua = config.DefaultUserAgent
		}
		cli, err := xtreamapi.New(prov.XtreamUser, prov.XtreamPassword, uClean, ua, ref)
		if err == nil {
			provClientCacheLock.Lock()
			provClientCache[cacheKey] = cli
			provClientCacheLock.Unlock()
			return cli, nil
		}
		lastErr = err
	}
	return nil, lastErr
}

type cacheMeta struct {
	string
	time.Time
}

type hlsRedirectEntry struct {
	target    url.URL
	updatedAt time.Time
}

var hlsChannelsRedirectURL = map[string]hlsRedirectEntry{}
var hlsChannelsRedirectURLLock = sync.RWMutex{}

func setHlsRedirectEntries(entries map[string]url.URL) {
	if len(entries) == 0 {
		return
	}
	now := time.Now()
	hlsChannelsRedirectURLLock.Lock()
	if len(hlsChannelsRedirectURL) > 2048 {
		cutoff := now.Add(-6 * time.Hour)
		for k, v := range hlsChannelsRedirectURL {
			if v.updatedAt.Before(cutoff) {
				delete(hlsChannelsRedirectURL, k)
			}
		}
		if len(hlsChannelsRedirectURL) > 4096 {
			hlsChannelsRedirectURL = make(map[string]hlsRedirectEntry, len(entries))
		}
	}
	for k, u := range entries {
		hlsChannelsRedirectURL[k] = hlsRedirectEntry{target: u, updatedAt: now}
	}
	hlsChannelsRedirectURLLock.Unlock()
}

// In-memory cache for parsed m3u.Playlist objects across all authenticated users
var rawPlaylistCache map[string]*m3u.Playlist = map[string]*m3u.Playlist{}
var rawPlaylistCacheTime map[string]time.Time = map[string]time.Time{}
var rawPlaylistCacheLock = sync.RWMutex{}

// XXX Use key/value storage e.g: etcd, redis...
// and remove that dirty globals
var xtreamM3uCache map[string]cacheMeta = map[string]cacheMeta{}
var xtreamM3uCacheLock = sync.RWMutex{}

func (c *Config) cacheXtreamM3u(playlist *m3u.Playlist, cacheName string) error {
	return c.cacheXtreamM3uForUser(playlist, cacheName, c.User.String(), c.Password.String())
}

func (c *Config) cacheXtreamM3uForUser(playlist *m3u.Playlist, cacheName string, user, password string) error {
	xtreamM3uCacheLock.Lock()
	defer xtreamM3uCacheLock.Unlock()

	path := filepath.Join(os.TempDir(), uuid.NewV4().String()+".iptv-proxy.m3u")
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()

	if err := c.marshallPlaylistIntoForUser(f, playlist, true, user, password); err != nil {
		return err
	}
	if prev, exists := xtreamM3uCache[cacheName]; exists && prev.string != "" && prev.string != path {
		_ = os.Remove(prev.string)
	}
	xtreamM3uCache[cacheName] = cacheMeta{path, time.Now()}

	return nil
}

func (c *Config) xtreamGenerateM3u(userAgent string, extension string) (*m3u.Playlist, error) {
	log.Printf("[iptv-proxy] xtreamGenerateM3u called with extension: %s", extension)

	enabled := c.GetEnabledProvidersOrFallback()

	var playlist = new(m3u.Playlist)
	playlist.Tracks = make([]m3u.Track, 0)

	var livePrefix string
	if extension != "" {
		livePrefix = "live/"
	}
	var ext string
	if extension != "" {
		ext = "." + extension
	}

	batchTargets := make(map[string]StreamRoutingTarget)

	for provIdx, prov := range enabled {
		client, err := getClientForProvider(prov)
		if err != nil {
			log.Printf("[iptv-proxy] xtreamGenerateM3u: Error connecting to provider %s (%s): %v", prov.Name, prov.XtreamBaseURL, err)
			continue
		}

		// 1. Live Categories & Streams
		includeVirtualMusic := c.ProxyConfig.Filters.IsAllowed("live", VirtualMusicCategoryName)
		includeInternetMusic := c.ProxyConfig.Filters.IsAllowed("live", VirtualInternetMusicCategoryName)
		seenMusicTrack := make(map[string]bool)
		var musicTracks []m3u.Track
		liveCat, err := client.GetCachedLiveCategories()
		if err == nil {
			catNameByID := make(map[int64]string, len(liveCat))
			for _, category := range liveCat {
				catNameByID[int64(category.ID)] = category.Name
			}

			registerAndBuildTrack := func(streamID interface{}, streamName, streamEPGID, streamIcon, catName, groupTitle string) (string, m3u.Track) {
				origID := fmt.Sprint(streamID)
				var virtualID string
				origNum, numErr := strconv.Atoi(origID)
				if numErr == nil && provIdx > 0 {
					virtualID = strconv.Itoa(EncodeVirtualStreamID(provIdx, origNum))
				} else if provIdx > 0 {
					virtualID = fmt.Sprintf("p%d_%s", provIdx, origID)
				} else {
					virtualID = origID
				}

				epgID := streamEPGID
				epgGroup := epgGroupFromCategoryName(catName)
				if c.epgEnricher != nil {
					epgID = c.epgEnricher.ResolveChannelEPGIDForIDs(origID, virtualID, streamName, epgID, epgGroup)
				}
				resolvedIcon := normalizeMediaIconURL(streamIcon)
				if resolvedIcon == "" && c.epgEnricher != nil && epgID != "" {
					resolvedIcon = normalizeMediaIconURL(c.epgEnricher.GetChannelIcon(epgID))
				}

				batchTargets[virtualID] = StreamRoutingTarget{
					ProviderIndex: provIdx,
					VirtualID:     virtualID,
					OriginalID:    origID,
					StreamType:    "live",
					Name:          streamName,
					Icon:          resolvedIcon,
					EPGChannelID:  epgID,
					CategoryGroup: epgGroup,
				}

				track := m3u.Track{Name: streamName, Length: -1, URI: "", Tags: nil}
				if epgID != "" {
					track.Tags = append(track.Tags, m3u.Tag{Name: "tvg-id", Value: epgID})
				}
				if streamName != "" {
					track.Tags = append(track.Tags, m3u.Tag{Name: "tvg-name", Value: streamName})
				}
				if resolvedIcon != "" {
					track.Tags = append(track.Tags, m3u.Tag{Name: "tvg-logo", Value: resolvedIcon})
				}
				track.Tags = append(track.Tags, m3u.Tag{Name: "group-title", Value: groupTitle})
				track.URI = fmt.Sprintf("%s/%s%s/%s/%s%s", prov.XtreamBaseURL, livePrefix, prov.XtreamUser, prov.XtreamPassword, virtualID, ext)
				return virtualID, track
			}

			type liveCatFlags struct {
				origName    string
				displayName string
				allowed     bool
				music       bool
			}
			liveFlagsByID := make(map[int64]liveCatFlags, len(liveCat))
			for _, category := range liveCat {
				catDisplayName := category.Name
				if len(enabled) > 1 {
					catDisplayName = fmt.Sprintf("[%s] %s", prov.Name, category.Name)
				}
				isAllowedCat := c.ProxyConfig.Filters.IsAllowed("live", category.Name) || c.ProxyConfig.Filters.IsAllowed("live", catDisplayName)
				isMusicCat := includeVirtualMusic && IsMusicCategoryName(category.Name)
				liveFlagsByID[int64(category.ID)] = liveCatFlags{
					origName:    category.Name,
					displayName: catDisplayName,
					allowed:     isAllowedCat,
					music:       isMusicCat,
				}
			}

			// Fast path: 1 bulk cached call instead of N per-category HTTP requests
			if allLive, errAll := client.GetCachedAllLiveStreams(); errAll == nil && len(allLive) > 0 {
				for _, stream := range allLive {
					cid := int64(stream.CategoryID)
					fl := liveFlagsByID[cid]
					if fl.allowed {
						_, track := registerAndBuildTrack(stream.ID, stream.Name, stream.EPGChannelID, stream.Icon, fl.origName, fl.displayName)
						playlist.Tracks = append(playlist.Tracks, track)
					}
					if includeVirtualMusic && (fl.music || IsMusicChannelName(stream.Name)) {
						virtualID, musicTrack := registerAndBuildTrack(stream.ID, stream.Name, stream.EPGChannelID, stream.Icon, catNameByID[cid], VirtualMusicCategoryName)
						if !seenMusicTrack[virtualID] && !c.ProxyConfig.Filters.IsMusicChannelExcluded(virtualID) && !c.ProxyConfig.Filters.IsMusicChannelExcluded(fmt.Sprint(stream.ID)) {
							seenMusicTrack[virtualID] = true
							musicTracks = append(musicTracks, musicTrack)
						}
					}
				}
			} else {
				liveResults := make([][]xtream.Stream, len(liveCat))
				var liveWG sync.WaitGroup
				liveSem := make(chan struct{}, 4)

				for idx, category := range liveCat {
					fl := liveFlagsByID[int64(category.ID)]
					if !fl.allowed && !fl.music {
						continue
					}
					liveWG.Add(1)
					go func(i int, catID string) {
						defer liveWG.Done()
						liveSem <- struct{}{}
						defer func() { <-liveSem }()
						if streams, errL := client.GetLiveStreams(catID); errL == nil {
							liveResults[i] = streams
						}
					}(idx, fmt.Sprint(category.ID))
				}
				liveWG.Wait()

				for idx, category := range liveCat {
					fl := liveFlagsByID[int64(category.ID)]
					for _, stream := range liveResults[idx] {
						if fl.allowed {
							_, track := registerAndBuildTrack(stream.ID, stream.Name, stream.EPGChannelID, stream.Icon, category.Name, fl.displayName)
							playlist.Tracks = append(playlist.Tracks, track)
						}
						if fl.music {
							virtualID, musicTrack := registerAndBuildTrack(stream.ID, stream.Name, stream.EPGChannelID, stream.Icon, category.Name, VirtualMusicCategoryName)
							if !seenMusicTrack[virtualID] && !c.ProxyConfig.Filters.IsMusicChannelExcluded(virtualID) && !c.ProxyConfig.Filters.IsMusicChannelExcluded(fmt.Sprint(stream.ID)) {
								seenMusicTrack[virtualID] = true
								musicTracks = append(musicTracks, musicTrack)
							}
						}
					}
				}
			}
		}
		if includeInternetMusic && c.ProxyConfig != nil && c.ProxyConfig.Filters != nil {
			customMusic := c.ProxyConfig.Filters.GetCustomMusicChannels()
			if len(customMusic) > 0 {
				var baseProv config.ProviderItem
				if len(enabled) > 0 {
					baseProv = enabled[0]
				} else {
					baseProv = config.ProviderItem{
						XtreamBaseURL:  c.XtreamBaseURL,
						XtreamUser:     c.XtreamUser.String(),
						XtreamPassword: c.XtreamPassword.String(),
					}
				}
				for _, ch := range customMusic {
					if seenMusicTrack[ch.ID] {
						continue
					}
					seenMusicTrack[ch.ID] = true
					icon := normalizeMediaIconURL(ch.Logo)
					if icon == "" && c.epgEnricher != nil && ch.EPGID != "" {
						icon = normalizeMediaIconURL(c.epgEnricher.GetChannelIcon(ch.EPGID))
					}
					batchTargets[ch.ID] = StreamRoutingTarget{
						ProviderIndex: -1,
						VirtualID:     ch.ID,
						OriginalID:    ch.ID,
						StreamType:    "live",
						Name:          ch.Name,
						Icon:          icon,
						EPGChannelID:  ch.EPGID,
						CategoryGroup: VirtualInternetMusicCategoryName,
					}
					track := m3u.Track{Name: ch.Name, Length: -1, Tags: nil}
					if ch.EPGID != "" {
						track.Tags = append(track.Tags, m3u.Tag{Name: "tvg-id", Value: ch.EPGID})
					}
					if ch.Name != "" {
						track.Tags = append(track.Tags, m3u.Tag{Name: "tvg-name", Value: ch.Name})
					}
					if icon != "" {
						track.Tags = append(track.Tags, m3u.Tag{Name: "tvg-logo", Value: icon})
					}
					track.Tags = append(track.Tags, m3u.Tag{Name: "group-title", Value: VirtualInternetMusicCategoryName})
					track.URI = fmt.Sprintf("%s/%s%s/%s/%s%s", baseProv.XtreamBaseURL, livePrefix, baseProv.XtreamUser, baseProv.XtreamPassword, ch.ID, ext)
					musicTracks = append(musicTracks, track)
				}
			}
		}
		if len(musicTracks) > 0 {
			sort.SliceStable(musicTracks, func(i, j int) bool {
				return strings.ToLower(strings.TrimSpace(musicTracks[i].Name)) < strings.ToLower(strings.TrimSpace(musicTracks[j].Name))
			})
			for i := range musicTracks {
				musicTracks[i].Tags = append(musicTracks[i].Tags, m3u.Tag{Name: "tvg-chno", Value: strconv.Itoa(i + 1)})
			}
			playlist.Tracks = append(playlist.Tracks, musicTracks...)
		}

		// 2. VOD Categories & Streams
		vodCat, err := client.GetCachedVodCategories()
		if err == nil {
			allowedVodDisplayByID := make(map[int64]string, len(vodCat))
			for _, category := range vodCat {
				catDisplayName := category.Name
				if len(enabled) > 1 {
					catDisplayName = fmt.Sprintf("[%s] %s", prov.Name, category.Name)
				}
				if c.ProxyConfig.Filters.IsAllowed("vod", category.Name) || c.ProxyConfig.Filters.IsAllowed("vod", catDisplayName) {
					allowedVodDisplayByID[int64(category.ID)] = catDisplayName
				}
			}

			appendVodTrack := func(vod xtream.Stream, catDisplayName string) {
				track := m3u.Track{Name: vod.Name, Length: -1, URI: "", Tags: nil}
				if vod.Name != "" {
					track.Tags = append(track.Tags, m3u.Tag{Name: "tvg-name", Value: vod.Name})
				}
				if vod.Icon != "" {
					track.Tags = append(track.Tags, m3u.Tag{Name: "tvg-logo", Value: vod.Icon})
				}
				track.Tags = append(track.Tags, m3u.Tag{Name: "group-title", Value: catDisplayName})

				origID := strconv.Itoa(int(vod.ID))
				var virtualID string
				if provIdx > 0 {
					virtualID = strconv.Itoa(EncodeVirtualStreamID(provIdx, int(vod.ID)))
				} else {
					virtualID = origID
				}

				batchTargets[virtualID] = StreamRoutingTarget{
					ProviderIndex: provIdx,
					VirtualID:     virtualID,
					OriginalID:    origID,
					StreamType:    "movie",
					Name:          vod.Name,
					Icon:          vod.Icon,
				}

				track.URI = fmt.Sprintf("%s/movie/%s/%s/%s%s", prov.XtreamBaseURL, prov.XtreamUser, prov.XtreamPassword, virtualID, ext)
				playlist.Tracks = append(playlist.Tracks, track)
			}

			if len(allowedVodDisplayByID) > 0 {
				if allVod, errBulk := client.GetCachedAllVodStreams(); errBulk == nil && len(allVod) > 0 {
					for _, vod := range allVod {
						if catDisplayName, ok := allowedVodDisplayByID[int64(vod.CategoryID)]; ok {
							appendVodTrack(vod, catDisplayName)
						}
					}
				} else {
					vodResults := make([][]xtream.Stream, len(vodCat))
					var vodWG sync.WaitGroup
					vodSem := make(chan struct{}, 4)

					for idx, category := range vodCat {
						if _, ok := allowedVodDisplayByID[int64(category.ID)]; !ok {
							continue
						}
						vodWG.Add(1)
						go func(i int, catID string) {
							defer vodWG.Done()
							vodSem <- struct{}{}
							defer func() { <-vodSem }()
							if vods, errV := client.GetVideoOnDemandStreams(catID); errV == nil {
								vodResults[i] = vods
							}
						}(idx, fmt.Sprint(category.ID))
					}
					vodWG.Wait()

					for idx, category := range vodCat {
						catDisplayName := allowedVodDisplayByID[int64(category.ID)]
						for _, vod := range vodResults[idx] {
							appendVodTrack(vod, catDisplayName)
						}
					}
				}
			}
		}

		// 3. Series Categories & Streams
		seriesCat, err := client.GetCachedSeriesCategories()
		if err == nil {
			allowedSeriesDisplayByID := make(map[int64]string, len(seriesCat))
			for _, category := range seriesCat {
				catDisplayName := category.Name
				if len(enabled) > 1 {
					catDisplayName = fmt.Sprintf("[%s] %s", prov.Name, category.Name)
				}
				if c.ProxyConfig.Filters.IsAllowed("series", category.Name) || c.ProxyConfig.Filters.IsAllowed("series", catDisplayName) {
					allowedSeriesDisplayByID[int64(category.ID)] = catDisplayName
				}
			}

			appendSerieTrack := func(serie xtream.SeriesInfo, catDisplayName string) {
				track := m3u.Track{Name: serie.Name, Length: -1, URI: "", Tags: nil}
				if serie.Name != "" {
					track.Tags = append(track.Tags, m3u.Tag{Name: "tvg-name", Value: serie.Name})
				}
				if serie.Cover != "" {
					track.Tags = append(track.Tags, m3u.Tag{Name: "tvg-logo", Value: serie.Cover})
				}
				track.Tags = append(track.Tags, m3u.Tag{Name: "group-title", Value: catDisplayName})

				origID := strconv.Itoa(int(serie.SeriesID))
				var virtualID string
				if provIdx > 0 {
					virtualID = strconv.Itoa(EncodeVirtualStreamID(provIdx, int(serie.SeriesID)))
				} else {
					virtualID = origID
				}

				batchTargets[virtualID] = StreamRoutingTarget{
					ProviderIndex: provIdx,
					VirtualID:     virtualID,
					OriginalID:    origID,
					StreamType:    "series",
					Name:          serie.Name,
					SeriesName:    serie.Name,
					Icon:          serie.Cover,
				}

				track.URI = fmt.Sprintf("%s/series/%s/%s/%s%s", prov.XtreamBaseURL, prov.XtreamUser, prov.XtreamPassword, virtualID, ext)
				playlist.Tracks = append(playlist.Tracks, track)
			}

			if len(allowedSeriesDisplayByID) > 0 {
				if allSeries, errBulk := client.GetCachedAllSeries(); errBulk == nil && len(allSeries) > 0 {
					for _, serie := range allSeries {
						if serie.CategoryID == nil {
							continue
						}
						if catDisplayName, ok := allowedSeriesDisplayByID[int64(*serie.CategoryID)]; ok {
							appendSerieTrack(serie, catDisplayName)
						}
					}
				} else {
					seriesResults := make([][]xtream.SeriesInfo, len(seriesCat))
					var seriesWG sync.WaitGroup
					seriesSem := make(chan struct{}, 4)

					for idx, category := range seriesCat {
						if _, ok := allowedSeriesDisplayByID[int64(category.ID)]; !ok {
							continue
						}
						seriesWG.Add(1)
						go func(i int, catID string) {
							defer seriesWG.Done()
							seriesSem <- struct{}{}
							defer func() { <-seriesSem }()
							if sList, errS := client.GetSeries(catID); errS == nil {
								seriesResults[i] = sList
							}
						}(idx, fmt.Sprint(category.ID))
					}
					seriesWG.Wait()

					for idx, category := range seriesCat {
						catDisplayName := allowedSeriesDisplayByID[int64(category.ID)]
						for _, serie := range seriesResults[idx] {
							appendSerieTrack(serie, catDisplayName)
						}
					}
				}
			}
		}
	}

	c.RegisterStreamTargetsBatch(batchTargets)

	log.Printf("[iptv-proxy] Aggregated total tracks in playlist: %d", len(playlist.Tracks))
	return playlist, nil
}

func (c *Config) xtreamGetAuto(ctx *gin.Context) {
	newQuery := ctx.Request.URL.Query()
	q := c.RemoteURL.Query()
	for k, v := range q {
		if k == "username" || k == "password" {
			continue
		}

		newQuery.Add(k, strings.Join(v, ","))
	}
	ctx.Request.URL.RawQuery = newQuery.Encode()

	c.xtreamGet(ctx)
}

func (c *Config) xtreamGet(ctx *gin.Context) {
	rawURL := fmt.Sprintf("%s/get.php?username=%s&password=%s", c.XtreamBaseURL, c.XtreamUser, c.XtreamPassword)

	q := ctx.Request.URL.Query()

	for k, v := range q {
		if k == "username" || k == "password" {
			continue
		}

		rawURL = fmt.Sprintf("%s&%s=%s", rawURL, k, strings.Join(v, ","))
	}

	m3uURL, err := url.Parse(rawURL)
	if err != nil {
		ctx.AbortWithError(http.StatusInternalServerError, err) // nolint: errcheck
		return
	}

	authUser := c.User.String()
	authPass := c.Password.String()
	if val, exists := ctx.Get("auth_user"); exists {
		if u, ok := val.(*config.UserItem); ok {
			authUser = u.Username
			authPass = u.Password
		}
	} else if u := ctx.Query("username"); u != "" {
		authUser = u
		authPass = ctx.Query("password")
	}

	baseCacheKey := m3uURL.String()
	userCacheKey := fmt.Sprintf("%s:%s", baseCacheKey, authUser)

	xtreamM3uCacheLock.RLock()
	meta, ok := xtreamM3uCache[userCacheKey]
	d := time.Since(meta.Time)
	isExpired := d.Hours() >= float64(c.M3UCacheExpiration)
	xtreamM3uCacheLock.RUnlock()

	if ok {
		ctx.Header("Content-Disposition", fmt.Sprintf(`attachment; filename=%q`, c.M3UFileName))
		xtreamM3uCacheLock.RLock()
		path := xtreamM3uCache[userCacheKey].string
		xtreamM3uCacheLock.RUnlock()
		ctx.Header("Content-Type", "application/octet-stream")
		ctx.File(path)

		if isExpired {
			c.refreshingMutex.Lock()
			if !c.refreshing[userCacheKey] {
				c.refreshing[userCacheKey] = true
				c.refreshingMutex.Unlock()

				go func() {
					defer func() {
						c.refreshingMutex.Lock()
						c.refreshing[userCacheKey] = false
						c.refreshingMutex.Unlock()
					}()

					log.Printf("[iptv-proxy] Background M3U refresh starting...")
					playlist, err := m3u.Parse(m3uURL.String())
					if err == nil {
						c.cacheXtreamM3uForUser(&playlist, userCacheKey, authUser, authPass)
						log.Printf("[iptv-proxy] Background M3U refresh completed successfully.")
					} else {
						log.Printf("[iptv-proxy] Background M3U refresh failed: %v", err)
					}
				}()
			} else {
				c.refreshingMutex.Unlock()
			}
		}
		return
	}

	log.Printf("[iptv-proxy] %v | %s | xtream cache m3u file\n", time.Now().Format("2006/01/02 - 15:04:05"), ctx.ClientIP())
	playlist, err := m3u.Parse(m3uURL.String())
	if err != nil {
		ctx.AbortWithError(http.StatusInternalServerError, err) // nolint: errcheck
		return
	}

	// Apply filters to raw M3U
	var filteredTracks []m3u.Track
	for _, track := range playlist.Tracks {
		groupTitle := ""
		for _, tag := range track.Tags {
			if tag.Name == "group-title" {
				groupTitle = tag.Value
				break
			}
		}
		// Since we don't know if a raw M3U track is Live/VOD/Series easily, we'll use AllowedLiveCategories as the global filter for raw M3U
		if c.ProxyConfig.Filters.IsAllowed("live", groupTitle) {
			filteredTracks = append(filteredTracks, track)
		}
	}
	playlist.Tracks = filteredTracks

	if err := c.cacheXtreamM3uForUser(&playlist, userCacheKey, authUser, authPass); err != nil {
		ctx.AbortWithError(http.StatusInternalServerError, err) // nolint: errcheck
		return
	}

	ctx.Header("Content-Disposition", fmt.Sprintf(`attachment; filename=%q`, c.M3UFileName))
	xtreamM3uCacheLock.RLock()
	path := xtreamM3uCache[userCacheKey].string
	xtreamM3uCacheLock.RUnlock()
	ctx.Header("Content-Type", "application/octet-stream")

	ctx.File(path)
}

func (c *Config) xtreamApiGet(ctx *gin.Context) {
	log.Printf("[iptv-proxy] xtreamApiGet called")
	const (
		apiGet = "apiget"
	)

	var (
		extension    = ctx.Query("output")
		baseCacheKey = apiGet + extension
	)

	authUser := c.User.String()
	authPass := c.Password.String()
	if val, exists := ctx.Get("auth_user"); exists {
		if u, ok := val.(*config.UserItem); ok {
			authUser = u.Username
			authPass = u.Password
		}
	} else if u := ctx.Query("username"); u != "" {
		authUser = u
		authPass = ctx.Query("password")
	}

	userCacheKey := fmt.Sprintf("%s:%s", baseCacheKey, authUser)
	log.Printf("[iptv-proxy] User: %s, Extension: %s, CacheName: %s", authUser, extension, userCacheKey)

	xtreamM3uCacheLock.RLock()
	meta, ok := xtreamM3uCache[userCacheKey]
	d := time.Since(meta.Time)
	isExpired := d.Hours() >= float64(c.M3UCacheExpiration)
	xtreamM3uCacheLock.RUnlock()

	userAgent := ctx.Request.UserAgent()

	if ok {
		ctx.Header("Content-Disposition", fmt.Sprintf(`attachment; filename=%q`, c.M3UFileName))
		xtreamM3uCacheLock.RLock()
		path := xtreamM3uCache[userCacheKey].string
		xtreamM3uCacheLock.RUnlock()
		ctx.Header("Content-Type", "application/octet-stream")
		ctx.File(path)

		if isExpired {
			c.refreshingMutex.Lock()
			if !c.refreshing[baseCacheKey] {
				c.refreshing[baseCacheKey] = true
				c.refreshingMutex.Unlock()

				go func() {
					defer func() {
						c.refreshingMutex.Lock()
						c.refreshing[baseCacheKey] = false
						c.refreshingMutex.Unlock()
					}()

					log.Printf("[iptv-proxy] Background API M3U refresh starting...")
					playlist, err := c.xtreamGenerateM3u(userAgent, extension)
					if err == nil {
						rawPlaylistCacheLock.Lock()
						rawPlaylistCache[baseCacheKey] = playlist
						rawPlaylistCacheTime[baseCacheKey] = time.Now()
						rawPlaylistCacheLock.Unlock()

						c.cacheXtreamM3uForUser(playlist, userCacheKey, authUser, authPass)
						log.Printf("[iptv-proxy] Background API M3U refresh completed successfully.")
					} else {
						log.Printf("[iptv-proxy] Background API M3U refresh failed: %v", err)
					}
				}()
			} else {
				c.refreshingMutex.Unlock()
			}
		}
		return
	}

	// Check if in-memory raw playlist cache is valid
	rawPlaylistCacheLock.RLock()
	rawPl, rawPlOk := rawPlaylistCache[baseCacheKey]
	rawTime := rawPlaylistCacheTime[baseCacheKey]
	rawExpired := time.Since(rawTime).Hours() >= float64(c.M3UCacheExpiration)
	rawPlaylistCacheLock.RUnlock()

	var playlist *m3u.Playlist
	if rawPlOk && !rawExpired && rawPl != nil {
		playlist = rawPl
	} else {
		log.Printf("[iptv-proxy] %v | %s | xtream generating API m3u from providers\n", time.Now().Format("2006/01/02 - 15:04:05"), ctx.ClientIP())
		var err error
		playlist, err = c.xtreamGenerateM3u(userAgent, extension)
		if err != nil {
			ctx.AbortWithError(http.StatusInternalServerError, err) // nolint: errcheck
			return
		}
		rawPlaylistCacheLock.Lock()
		rawPlaylistCache[baseCacheKey] = playlist
		rawPlaylistCacheTime[baseCacheKey] = time.Now()
		rawPlaylistCacheLock.Unlock()
	}

	if err := c.cacheXtreamM3uForUser(playlist, userCacheKey, authUser, authPass); err != nil {
		ctx.AbortWithError(http.StatusInternalServerError, err) // nolint: errcheck
		return
	}

	ctx.Header("Content-Disposition", fmt.Sprintf(`attachment; filename=%q`, c.M3UFileName))
	xtreamM3uCacheLock.RLock()
	path := xtreamM3uCache[userCacheKey].string
	xtreamM3uCacheLock.RUnlock()
	ctx.Header("Content-Type", "application/octet-stream")

	ctx.File(path)

}

const (
	VirtualWatchlistCategoryName     = "★ WATCHLIST"
	VirtualWatchlistVODCategoryID    = "999901"
	VirtualWatchlistSeriesCategoryID = "999902"
)

func xtreamStreamToMap(st xtream.Stream, streamIDVal interface{}, categoryIDStr string, epgID string) map[string]interface{} {
	addedStr := ""
	if st.Added != nil {
		addedStr = strconv.FormatInt(st.Added.Unix(), 10)
	}
	var archiveDur interface{}
	if st.TVArchiveDuration != nil {
		archiveDur = int(*st.TVArchiveDuration)
	}
	m := map[string]interface{}{
		"num":                  int(st.Number),
		"name":                 st.Name,
		"stream_type":          st.Type,
		"stream_id":            streamIDVal,
		"stream_icon":          st.Icon,
		"epg_channel_id":       epgID,
		"added":                addedStr,
		"category_id":          categoryIDStr,
		"category_name":        st.CategoryName,
		"container_extension":  st.ContainerExtension,
		"custom_sid":           st.CustomSid,
		"tv_archive":           int(st.TVArchive),
		"tv_archive_duration":  archiveDur,
		"rating":               float64(st.Rating),
		"rating_5based":        float64(st.Rating5based),
	}
	if st.DirectSource != "" {
		m["direct_source"] = st.DirectSource
	}
	return m
}

func xtreamSeriesToMap(sr xtream.SeriesInfo, seriesIDVal interface{}, categoryIDStr string) map[string]interface{} {
	var lastMod interface{}
	if sr.LastModified != nil {
		lastMod = strconv.FormatInt(sr.LastModified.Unix(), 10)
	}
	var backdrops interface{}
	if sr.BackdropPath != nil {
		if sr.BackdropPath.SingleString && len(sr.BackdropPath.Slice) > 0 {
			backdrops = sr.BackdropPath.Slice[0]
		} else if sr.BackdropPath.Slice != nil {
			backdrops = sr.BackdropPath.Slice
		} else {
			backdrops = []string{}
		}
	} else {
		backdrops = []string{}
	}
	m := map[string]interface{}{
		"num":              int(sr.Num),
		"name":             sr.Name,
		"series_id":        seriesIDVal,
		"cover":            sr.Cover,
		"plot":             sr.Plot,
		"cast":             sr.Cast,
		"director":         sr.Director,
		"genre":            sr.Genre,
		"releaseDate":      sr.ReleaseDate,
		"rating":           int(sr.Rating),
		"rating_5based":    float64(sr.Rating5),
		"backdrop_path":    backdrops,
		"youtube_trailer":  sr.YoutubeTrailer,
		"episode_run_time": int(sr.EpisodeRunTime),
		"category_id":      categoryIDStr,
	}
	if lastMod != nil {
		m["last_modified"] = lastMod
	}
	if sr.StreamType != "" {
		m["stream_type"] = sr.StreamType
	}
	return m
}

func convertTypedStreamsResponse(
	c *Config,
	subResp interface{},
	provIdx int,
	streamType string,
	overrideCatParam string,
	encodeCatForMulti bool,
	catGroups map[string]string,
) ([]map[string]interface{}, map[string]StreamRoutingTarget, bool) {
	switch typed := subResp.(type) {
	case []xtream.Stream:
		out := make([]map[string]interface{}, 0, len(typed))
		batchTargets := make(map[string]StreamRoutingTarget, len(typed))
		for _, st := range typed {
			origNum := int(st.ID)
			rawID := strconv.Itoa(origNum)
			var virtualID string
			var idVal interface{} = origNum
			if provIdx > 0 {
				vNum := EncodeVirtualStreamID(provIdx, origNum)
				virtualID = strconv.Itoa(vNum)
				idVal = vNum
			} else {
				virtualID = rawID
			}

			catStr := overrideCatParam
			if catStr == "" {
				origCat := int(st.CategoryID)
				if encodeCatForMulti && provIdx > 0 {
					catStr = strconv.Itoa(EncodeVirtualCategoryID(provIdx, origCat))
				} else {
					catStr = strconv.Itoa(origCat)
				}
			}

			epgID := st.EPGChannelID
			categoryGroup := ""
			if catGroups != nil {
				if provIdx > 0 {
					categoryGroup = catGroups[virtualID]
				} else {
					categoryGroup = catGroups[rawID]
				}
			}
			if streamType == "live" && c.epgEnricher != nil {
				epgID = c.epgEnricher.ResolveChannelEPGIDForIDs(rawID, virtualID, st.Name, epgID, categoryGroup)
			}

			resolvedIcon := normalizeMediaIconURL(st.Icon)
			if streamType == "live" && resolvedIcon == "" && c.epgEnricher != nil && epgID != "" {
				resolvedIcon = normalizeMediaIconURL(c.epgEnricher.GetChannelIcon(epgID))
			}
			stCopy := st
			if resolvedIcon != "" {
				stCopy.Icon = resolvedIcon
			}

			out = append(out, xtreamStreamToMap(stCopy, idVal, catStr, epgID))
			batchTargets[virtualID] = StreamRoutingTarget{
				ProviderIndex: provIdx,
				VirtualID:     virtualID,
				OriginalID:    rawID,
				StreamType:    streamType,
				Name:          st.Name,
				Icon:          resolvedIcon,
				EPGChannelID:  epgID,
				CategoryGroup: categoryGroup,
			}
		}
		return out, batchTargets, true

	case []xtream.SeriesInfo:
		out := make([]map[string]interface{}, 0, len(typed))
		batchTargets := make(map[string]StreamRoutingTarget, len(typed))
		for _, sr := range typed {
			origNum := int(sr.SeriesID)
			rawID := strconv.Itoa(origNum)
			var virtualID string
			var idVal interface{} = origNum
			if provIdx > 0 {
				vNum := EncodeVirtualStreamID(provIdx, origNum)
				virtualID = strconv.Itoa(vNum)
				idVal = vNum
			} else {
				virtualID = rawID
			}

			catStr := overrideCatParam
			if catStr == "" && sr.CategoryID != nil {
				origCat := int(*sr.CategoryID)
				if encodeCatForMulti && provIdx > 0 {
					catStr = strconv.Itoa(EncodeVirtualCategoryID(provIdx, origCat))
				} else {
					catStr = strconv.Itoa(origCat)
				}
			}

			coverIcon := normalizeMediaIconURL(sr.Cover)
			if coverIcon == "" && sr.BackdropPath != nil {
				for _, bp := range sr.BackdropPath.Slice {
					if norm := normalizeMediaIconURL(bp); norm != "" {
						coverIcon = norm
						break
					}
				}
			}

			out = append(out, xtreamSeriesToMap(sr, idVal, catStr))
			batchTargets[virtualID] = StreamRoutingTarget{
				ProviderIndex: provIdx,
				VirtualID:     virtualID,
				OriginalID:    rawID,
				StreamType:    "series",
				Name:          sr.Name,
				Icon:          coverIcon,
				SeriesName:    sr.Name,
			}
		}
		return out, batchTargets, true
	}
	return nil, nil, false
}

func (c *Config) buildWatchlistXtreamItems(enabled []config.ProviderItem, itemType string, catID string) []map[string]interface{} {
	if c.ProxyConfig == nil || c.ProxyConfig.Filters == nil {
		return nil
	}
	wl := c.ProxyConfig.Filters.GetWatchlist(itemType)
	if len(wl) == 0 {
		return nil
	}
	wantIDs := make(map[string]config.WatchlistItem, len(wl))
	for _, it := range wl {
		wantIDs[it.ID] = it
	}

	var result []map[string]interface{}
	seen := make(map[string]bool)

	for provIdx, prov := range enabled {
		client, err := getClientForProvider(prov)
		if err != nil {
			continue
		}
		if itemType == "series" {
			seriesList, errS := client.GetCachedAllSeries()
			if errS != nil {
				continue
			}
			for _, sr := range seriesList {
				rawID := strconv.Itoa(int(sr.SeriesID))
				vID := rawID
				if provIdx > 0 {
					vID = strconv.Itoa(EncodeVirtualStreamID(provIdx, int(sr.SeriesID)))
				}
				if _, ok := wantIDs[vID]; !ok {
					if _, okRaw := wantIDs[rawID]; !okRaw {
						continue
					}
				}
				if seen[vID] {
					continue
				}
				seen[vID] = true
				result = append(result, xtreamSeriesToMap(sr, vID, catID))
			}
		} else {
			vodList, errV := client.GetCachedAllVodStreams()
			if errV != nil {
				continue
			}
			for _, st := range vodList {
				rawID := strconv.Itoa(int(st.ID))
				vID := rawID
				if provIdx > 0 {
					vID = strconv.Itoa(EncodeVirtualStreamID(provIdx, int(st.ID)))
				}
				if _, ok := wantIDs[vID]; !ok {
					if _, okRaw := wantIDs[rawID]; !okRaw {
						continue
					}
				}
				if seen[vID] {
					continue
				}
				seen[vID] = true
				result = append(result, xtreamStreamToMap(st, vID, catID, st.EPGChannelID))
			}
		}
	}
	return result
}

func (c *Config) xtreamPlayerAPIGET(ctx *gin.Context) {
	c.xtreamPlayerAPI(ctx, ctx.Request.URL.Query())
}

func (c *Config) xtreamPlayerAPIPOST(ctx *gin.Context) {
	contents, err := ioutil.ReadAll(ctx.Request.Body)
	if err != nil {
		ctx.AbortWithError(http.StatusInternalServerError, err) // nolint: errcheck
		return
	}

	q, err := url.ParseQuery(string(contents))
	if err != nil {
		ctx.AbortWithError(http.StatusInternalServerError, err) // nolint: errcheck
		return
	}

	c.xtreamPlayerAPI(ctx, q)
}

func (c *Config) xtreamPlayerAPI(ctx *gin.Context, q url.Values) {
	var action string
	if len(q["action"]) > 0 {
		action = q["action"][0]
	}

	cacheKey, cacheable := c.metadataCacheKey(action, q)
	if cacheable {
		if entry, ok, isExpired := c.metadataCache.Get(cacheKey); ok {
			if !isExpired {
				log.Printf("[iptv-proxy] %v | %s |Action\t%s (cache hit)\n", time.Now().Format("2006/01/02 - 15:04:05"), ctx.ClientIP(), action)
				writeCachedHTTPResponse(ctx, http.StatusOK, entry)
				return
			}
			// Stale cache hit: serve immediately so client never times out or drops connection, and refresh in background
			log.Printf("[iptv-proxy] %v | %s |Action\t%s (stale cache hit, serving immediately)\n", time.Now().Format("2006/01/02 - 15:04:05"), ctx.ClientIP(), action)
			writeCachedHTTPResponse(ctx, http.StatusOK, entry)
			go c.revalidatePlayerAPI(action, q, cacheKey)
			return
		}

		if c.metadataInFlight != nil {
			waited, done := c.metadataInFlight.Start(cacheKey)
			if waited {
				if entry, ok, _ := c.metadataCache.Get(cacheKey); ok && len(entry.payload) > 0 {
					log.Printf("[iptv-proxy] %v | %s |Action\t%s (in-flight cache hit)\n", time.Now().Format("2006/01/02 - 15:04:05"), ctx.ClientIP(), action)
					writeCachedHTTPResponse(ctx, http.StatusOK, entry)
					return
				}
			} else {
				defer done()
			}
		}
	}

	resp, httpcode, err := c.executePlayerAPI(action, q)
	if err != nil {
		if httpcode < 400 {
			httpcode = http.StatusBadGateway
		}
		ctx.JSON(httpcode, gin.H{"error": err.Error()})
		return
	}

	payload, err := gojson.Marshal(resp)
	if err != nil {
		ctx.AbortWithError(http.StatusInternalServerError, err)
		return
	}

	if action == "get_live_streams" && c.logoCache != nil {
		if list, ok := resp.([]map[string]interface{}); ok {
			changed := false
			for _, item := range list {
				icon := jsonScalarToString(item["stream_icon"])
				if icon == "" {
					continue
				}
				catID := jsonScalarToString(item["category_id"])
				alwaysProxy := catID == VirtualInternetMusicCategoryID
				rewritten := c.buildProxyLogoURL(ctx, icon, alwaysProxy)
				if rewritten != "" && rewritten != icon {
					item["stream_icon"] = rewritten
					changed = true
				}
			}
			if changed {
				if updated, errM := gojson.Marshal(list); errM == nil {
					payload = updated
				}
			}
		}
	}

	if action == "" {
		var loginMap map[string]interface{}
		if errM := gojson.Unmarshal(payload, &loginMap); errM == nil {
			if userInfo, ok := loginMap["user_info"].(map[string]interface{}); ok {
				if authUserVal, exists := ctx.Get("auth_user"); exists {
					if u, ok := authUserVal.(*config.UserItem); ok {
						userInfo["username"] = u.Username
						userInfo["password"] = u.Password
						if u.MaxConnections > 0 {
							userInfo["max_connections"] = strconv.Itoa(u.MaxConnections)
						}
						if c.userManager != nil {
							userInfo["active_cons"] = strconv.Itoa(c.userManager.ActiveConnections(u.Username))
						}
					}
				}
			}
			if serverInfo, ok := loginMap["server_info"].(map[string]interface{}); ok {
				// Automatically use the host header from the client request (e.g. VPS IP or domain)
				reqHost := ctx.Request.Host
				if h, p, errH := net.SplitHostPort(reqHost); errH == nil {
					serverInfo["url"] = h
					if pInt, errP := strconv.Atoi(p); errP == nil {
						serverInfo["port"] = pInt
						serverInfo["https_port"] = pInt
						serverInfo["rtmp_port"] = pInt
					}
				} else if reqHost != "" {
					serverInfo["url"] = reqHost
				}
			}
			if updated, errM := gojson.Marshal(loginMap); errM == nil {
				payload = updated
			}
		}
	}

	log.Printf("[iptv-proxy] %v | %s |Action\t%s\n", time.Now().Format("2006/01/02 - 15:04:05"), ctx.ClientIP(), action)

	if cacheable {
		c.metadataCache.Set(cacheKey, payload, "application/json")
		if entry, ok, _ := c.metadataCache.Get(cacheKey); ok {
			writeCachedHTTPResponse(ctx, http.StatusOK, entry)
			return
		}
	}

	ctx.Data(http.StatusOK, "application/json", payload)
}

func (c *Config) revalidatePlayerAPI(action string, q url.Values, cacheKey string) {
	if c.metadataInFlight != nil {
		waited, done := c.metadataInFlight.Start(cacheKey)
		if waited {
			return
		}
		defer done()
	}

	resp, _, err := c.executePlayerAPI(action, q)
	if err != nil {
		return
	}
	payload, errM := gojson.Marshal(resp)
	if errM != nil {
		return
	}
	c.metadataCache.Set(cacheKey, payload, "application/json")
	log.Printf("[iptv-proxy] Background revalidation completed for %s\n", action)
}

func (c *Config) executePlayerAPI(action string, q url.Values) (interface{}, int, error) {
	enabled := c.GetEnabledProvidersOrFallback()
	var resp interface{}
	var httpcode int = http.StatusOK
	var err error

	switch action {
	case "get_live_categories", "get_vod_categories", "get_series_categories":
		filterType := "live"
		if action == "get_vod_categories" {
			filterType = "vod"
		} else if action == "get_series_categories" {
			filterType = "series"
		}

		var aggregated []map[string]interface{}
		for provIdx, prov := range enabled {
			client, errClient := getClientForProvider(prov)
			if errClient != nil {
				log.Printf("[iptv-proxy] Warning: failed to connect to provider %s: %v", prov.Name, errClient)
				continue
			}

			subResp, _, errAction := client.Action(c.ProxyConfig, action, q)
			if errAction != nil {
				log.Printf("[iptv-proxy] Warning: provider %s action %s error: %v", prov.Name, action, errAction)
				continue
			}

			if typedCats, ok := subResp.([]xtream.Category); ok {
				for _, cat := range typedCats {
					origName := cat.Name
					displayName := origName
					if len(enabled) > 1 {
						displayName = fmt.Sprintf("[%s] %s", prov.Name, origName)
					}
					if !c.ProxyConfig.Filters.IsAllowed(filterType, origName) && !c.ProxyConfig.Filters.IsAllowed(filterType, displayName) {
						continue
					}
					catIDStr := strconv.Itoa(int(cat.ID))
					if provIdx > 0 {
						catIDStr = strconv.Itoa(EncodeVirtualCategoryID(provIdx, int(cat.ID)))
					}
					aggregated = append(aggregated, map[string]interface{}{
						"category_id":   catIDStr,
						"category_name": displayName,
						"parent_id":     int(cat.Parent),
					})
				}
				continue
			}

			b, errM := gojson.Marshal(subResp)
			if errM != nil {
				continue
			}
			var list []map[string]interface{}
			if errU := unmarshalJSONUseNumber(b, &list); errU != nil {
				continue
			}

			for _, cat := range list {
				origName := jsonScalarToString(cat["category_name"])
				displayName := origName
				if len(enabled) > 1 {
					displayName = fmt.Sprintf("[%s] %s", prov.Name, origName)
					cat["category_name"] = displayName
				}

				if !c.ProxyConfig.Filters.IsAllowed(filterType, origName) && !c.ProxyConfig.Filters.IsAllowed(filterType, displayName) {
					continue
				}

				if provIdx > 0 {
					origIDStr := jsonScalarToString(cat["category_id"])
					if num, errParse := strconv.Atoi(origIDStr); errParse == nil {
						cat["category_id"] = strconv.Itoa(EncodeVirtualCategoryID(provIdx, num))
					} else {
						cat["category_id"] = fmt.Sprintf("p%d_%s", provIdx, origIDStr)
					}
				}
				aggregated = append(aggregated, cat)
			}
		}
		if action == "get_live_categories" && c.ProxyConfig.Filters.IsAllowed("live", VirtualMusicCategoryName) {
			hasExactMusic := false
			for _, cat := range aggregated {
				if strings.EqualFold(strings.TrimSpace(jsonScalarToString(cat["category_name"])), VirtualMusicCategoryName) {
					hasExactMusic = true
					break
				}
			}
			if !hasExactMusic && c.hasAnyUpstreamMusicCategory(enabled) {
				aggregated = append(aggregated, map[string]interface{}{
					"category_id":   VirtualMusicCategoryID,
					"category_name": VirtualMusicCategoryName,
					"parent_id":     0,
				})
			}
		}
		if action == "get_live_categories" && c.ProxyConfig != nil && c.ProxyConfig.Filters != nil {
			for _, sec := range c.ProxyConfig.Filters.GetCustomSections() {
				if c.ProxyConfig.Filters.IsAllowed("live", sec) {
					aggregated = append(aggregated, map[string]interface{}{
						"category_id":   customCategoryID(sec),
						"category_name": sec,
						"parent_id":     0,
					})
				}
			}
		}
		if action == "get_vod_categories" && c.ProxyConfig != nil && c.ProxyConfig.Filters != nil && len(c.ProxyConfig.Filters.GetWatchlist("vod")) > 0 {
			aggregated = append([]map[string]interface{}{{
				"category_id":   VirtualWatchlistVODCategoryID,
				"category_name": VirtualWatchlistCategoryName,
				"parent_id":     0,
			}}, aggregated...)
		}
		if action == "get_series_categories" && c.ProxyConfig != nil && c.ProxyConfig.Filters != nil && len(c.ProxyConfig.Filters.GetWatchlist("series")) > 0 {
			aggregated = append([]map[string]interface{}{{
				"category_id":   VirtualWatchlistSeriesCategoryID,
				"category_name": VirtualWatchlistCategoryName,
				"parent_id":     0,
			}}, aggregated...)
		}
		resp = aggregated

	case "get_live_streams", "get_vod_streams", "get_series":
		streamType := "live"
		idKey := "stream_id"
		if action == "get_vod_streams" {
			streamType = "movie"
		} else if action == "get_series" {
			streamType = "series"
			idKey = "series_id"
		}

		catParam := ""
		if len(q["category_id"]) > 0 {
			catParam = q["category_id"][0]
		}

		if action == "get_live_streams" && catParam == VirtualMusicCategoryID {
			if !c.ProxyConfig.Filters.IsAllowed("live", VirtualMusicCategoryName) {
				resp = []map[string]interface{}{}
				break
			}
			musicList, musicTargets := c.buildVirtualMusicLiveStreams(enabled)
			c.RegisterStreamTargetsBatch(musicTargets)
			resp = musicList
			break
		}

		if action == "get_live_streams" && catParam == VirtualInternetMusicCategoryID {
			if !c.ProxyConfig.Filters.IsAllowed("live", VirtualInternetMusicCategoryName) {
				resp = []map[string]interface{}{}
				break
			}
			internetList, internetTargets := c.buildInternetMusicLiveStreams()
			c.RegisterStreamTargetsBatch(internetTargets)
			resp = internetList
			break
		}

		if action == "get_vod_streams" && catParam == VirtualWatchlistVODCategoryID {
			resp = c.buildWatchlistXtreamItems(enabled, "vod", VirtualWatchlistVODCategoryID)
			break
		}
		if action == "get_series" && catParam == VirtualWatchlistSeriesCategoryID {
			resp = c.buildWatchlistXtreamItems(enabled, "series", VirtualWatchlistSeriesCategoryID)
			break
		}

		if catParam != "" {
			provIdx, origCatID := DecodeVirtualCategoryID(catParam, len(enabled))
			if provIdx < 0 || provIdx >= len(enabled) {
				provIdx = 0
			}
			targetProv := enabled[provIdx]

			client, errClient := getClientForProvider(targetProv)
			if errClient != nil {
				return nil, http.StatusBadGateway, errClient
			}

			subQ := url.Values{}
			for k, v := range q {
				subQ[k] = v
			}
			subQ.Set("category_id", origCatID)

			subResp, code, errAction := client.Action(c.ProxyConfig, action, subQ)
			if errAction != nil {
				return nil, code, errAction
			}

			var catGroups map[string]string
			if streamType == "live" {
				catGroups = c.SnapshotCategoryGroups()
			}
			if list, batchTargets, okTyped := convertTypedStreamsResponse(c, subResp, provIdx, streamType, catParam, false, catGroups); okTyped {
				c.RegisterStreamTargetsBatch(batchTargets)
				resp = list
			} else {
				b, _ := gojson.Marshal(subResp)
				var list []map[string]interface{}
				if errU := unmarshalJSONUseNumber(b, &list); errU == nil {
					batchTargets := make(map[string]StreamRoutingTarget, len(list))
					for _, item := range list {
						rawID := jsonScalarToString(item[idKey])
						var virtualID string
						origNum, numErr := strconv.Atoi(rawID)
						if numErr == nil && provIdx > 0 {
							vNum := EncodeVirtualStreamID(provIdx, origNum)
							virtualID = strconv.Itoa(vNum)
							item[idKey] = vNum
						} else if provIdx > 0 {
							virtualID = fmt.Sprintf("p%d_%s", provIdx, rawID)
							item[idKey] = virtualID
						} else {
							virtualID = rawID
						}
						item["category_id"] = catParam

						chanName := ""
						if n, ok := item["name"]; ok && n != nil {
							chanName = fmt.Sprint(n)
						}
						epgID := ""
						if ep, ok := item["epg_channel_id"]; ok && ep != nil {
							epgID = fmt.Sprint(ep)
						}
						categoryGroup := ""
						if catGroups != nil {
							categoryGroup = catGroups[virtualID]
						}
						if streamType == "live" && c.epgEnricher != nil {
							epgID = c.epgEnricher.ResolveChannelEPGIDForIDs(rawID, virtualID, chanName, epgID, categoryGroup)
							item["epg_channel_id"] = epgID
						}

						itemIcon := extractItemIcon(item)
						if streamType == "live" && itemIcon == "" && c.epgEnricher != nil && epgID != "" {
							if fallbackIcon := normalizeMediaIconURL(c.epgEnricher.GetChannelIcon(epgID)); fallbackIcon != "" {
								itemIcon = fallbackIcon
								item["stream_icon"] = fallbackIcon
							}
						}
						seriesName := ""
						if streamType == "series" {
							seriesName = chanName
						}
						batchTargets[virtualID] = StreamRoutingTarget{
							ProviderIndex: provIdx,
							VirtualID:     virtualID,
							OriginalID:    rawID,
							StreamType:    streamType,
							Name:          chanName,
							Icon:          itemIcon,
							SeriesName:    seriesName,
							EPGChannelID:  epgID,
							CategoryGroup: categoryGroup,
						}
					}
					c.RegisterStreamTargetsBatch(batchTargets)
					resp = list
				} else {
					resp = subResp
				}
			}
		} else {
			if len(enabled) == 1 {
				client, errClient := getClientForProvider(enabled[0])
				if errClient != nil {
					return nil, http.StatusBadGateway, errClient
				}
				subResp, code, errAction := client.Action(c.ProxyConfig, action, q)
				if errAction != nil {
					return nil, code, errAction
				}
				resp = subResp
				var catGroups map[string]string
				if streamType == "live" {
					catGroups = c.SnapshotCategoryGroups()
				}
				list, singleBatch, okTyped := convertTypedStreamsResponse(c, subResp, 0, streamType, "", false, catGroups)
				if !okTyped {
					if b, errM := gojson.Marshal(subResp); errM == nil {
						if errU := unmarshalJSONUseNumber(b, &list); errU == nil {
							okTyped = true
							singleBatch = make(map[string]StreamRoutingTarget, len(list))
							for _, item := range list {
								rawID := jsonScalarToString(item[idKey])
								chanName := ""
								if n, ok := item["name"]; ok && n != nil {
									chanName = fmt.Sprint(n)
								}
								epgID := ""
								if ep, ok := item["epg_channel_id"]; ok && ep != nil {
									epgID = fmt.Sprint(ep)
								}
								categoryGroup := ""
								if catGroups != nil {
									categoryGroup = catGroups[rawID]
								}
								if streamType == "live" && c.epgEnricher != nil {
									epgID = c.epgEnricher.ResolveChannelEPGIDForIDs(rawID, rawID, chanName, epgID, categoryGroup)
									item["epg_channel_id"] = epgID
								}
								itemIcon := extractItemIcon(item)
								if streamType == "live" && itemIcon == "" && c.epgEnricher != nil && epgID != "" {
									if fallbackIcon := normalizeMediaIconURL(c.epgEnricher.GetChannelIcon(epgID)); fallbackIcon != "" {
										itemIcon = fallbackIcon
										item["stream_icon"] = fallbackIcon
									}
								}
								seriesName := ""
								if streamType == "series" {
									seriesName = chanName
								}
								singleBatch[rawID] = StreamRoutingTarget{
									ProviderIndex: 0,
									VirtualID:     rawID,
									OriginalID:    rawID,
									StreamType:    streamType,
									Name:          chanName,
									Icon:          itemIcon,
									SeriesName:    seriesName,
									EPGChannelID:  epgID,
									CategoryGroup: categoryGroup,
								}
							}
						}
					}
				}
				if okTyped {
					c.RegisterStreamTargetsBatch(singleBatch)
					if streamType == "live" {
						if c.ProxyConfig.Filters.IsAllowed("live", VirtualMusicCategoryName) {
							musicList, musicTargets := c.buildVirtualMusicLiveStreams(enabled)
							if len(musicTargets) > 0 {
								c.RegisterStreamTargetsBatch(musicTargets)
							}
							if len(musicList) > 0 {
								list = append(list, musicList...)
							}
						}
						if c.ProxyConfig.Filters.IsAllowed("live", VirtualInternetMusicCategoryName) {
							internetList, internetTargets := c.buildInternetMusicLiveStreams()
							if len(internetTargets) > 0 {
								c.RegisterStreamTargetsBatch(internetTargets)
							}
							if len(internetList) > 0 {
								list = append(list, internetList...)
							}
						}
						c.MarkFullLiveCatalogLoaded()
						resp = list
					} else if streamType == "movie" {
						if wlItems := c.buildWatchlistXtreamItems(enabled, "vod", VirtualWatchlistVODCategoryID); len(wlItems) > 0 {
							list = append(wlItems, list...)
						}
						resp = list
					} else if streamType == "series" {
						if wlItems := c.buildWatchlistXtreamItems(enabled, "series", VirtualWatchlistSeriesCategoryID); len(wlItems) > 0 {
							list = append(wlItems, list...)
						}
						resp = list
					}
				}
			} else {
				var aggregated []map[string]interface{}
				batchTargets := make(map[string]StreamRoutingTarget)
				var catGroups map[string]string
				if streamType == "live" {
					catGroups = c.SnapshotCategoryGroups()
				}
				for provIdx, prov := range enabled {
					client, errClient := getClientForProvider(prov)
					if errClient != nil {
						continue
					}

					subResp, _, errAction := client.Action(c.ProxyConfig, action, q)
					if errAction != nil {
						continue
					}

					if typedList, provBatch, okTyped := convertTypedStreamsResponse(c, subResp, provIdx, streamType, "", true, catGroups); okTyped {
						for k, v := range provBatch {
							batchTargets[k] = v
						}
						aggregated = append(aggregated, typedList...)
						continue
					}

					b, _ := gojson.Marshal(subResp)
					var list []map[string]interface{}
					if errU := unmarshalJSONUseNumber(b, &list); errU != nil {
						continue
					}

					for _, item := range list {
						rawID := jsonScalarToString(item[idKey])
						var virtualID string
						origNum, numErr := strconv.Atoi(rawID)
						if numErr == nil && provIdx > 0 {
							vNum := EncodeVirtualStreamID(provIdx, origNum)
							virtualID = strconv.Itoa(vNum)
							item[idKey] = vNum
						} else if provIdx > 0 {
							virtualID = fmt.Sprintf("p%d_%s", provIdx, rawID)
							item[idKey] = virtualID
						} else {
							virtualID = rawID
						}

						if provIdx > 0 {
							origCatStr := jsonScalarToString(item["category_id"])
							if origCatNum, errParse := strconv.Atoi(origCatStr); errParse == nil {
								item["category_id"] = strconv.Itoa(EncodeVirtualCategoryID(provIdx, origCatNum))
							} else {
								item["category_id"] = fmt.Sprintf("p%d_%s", provIdx, origCatStr)
							}
						}

						chanName := ""
						if n, ok := item["name"]; ok && n != nil {
							chanName = fmt.Sprint(n)
						}
						epgID := ""
						if ep, ok := item["epg_channel_id"]; ok && ep != nil {
							epgID = fmt.Sprint(ep)
						}
						categoryGroup := ""
						if catGroups != nil {
							categoryGroup = catGroups[virtualID]
						}
						if streamType == "live" && c.epgEnricher != nil {
							epgID = c.epgEnricher.ResolveChannelEPGIDForIDs(rawID, virtualID, chanName, epgID, categoryGroup)
							item["epg_channel_id"] = epgID
						}

						itemIcon := extractItemIcon(item)
						if streamType == "live" && itemIcon == "" && c.epgEnricher != nil && epgID != "" {
							if fallbackIcon := normalizeMediaIconURL(c.epgEnricher.GetChannelIcon(epgID)); fallbackIcon != "" {
								itemIcon = fallbackIcon
								item["stream_icon"] = fallbackIcon
							}
						}
						seriesName := ""
						if streamType == "series" {
							seriesName = chanName
						}
						batchTargets[virtualID] = StreamRoutingTarget{
							ProviderIndex: provIdx,
							VirtualID:     virtualID,
							OriginalID:    rawID,
							StreamType:    streamType,
							Name:          chanName,
							Icon:          itemIcon,
							SeriesName:    seriesName,
							EPGChannelID:  epgID,
							CategoryGroup: categoryGroup,
						}
						aggregated = append(aggregated, item)
					}
				}
				c.RegisterStreamTargetsBatch(batchTargets)
				if streamType == "live" {
					if c.ProxyConfig.Filters.IsAllowed("live", VirtualMusicCategoryName) {
						musicList, musicTargets := c.buildVirtualMusicLiveStreams(enabled)
						if len(musicTargets) > 0 {
							c.RegisterStreamTargetsBatch(musicTargets)
						}
						if len(musicList) > 0 {
							aggregated = append(aggregated, musicList...)
						}
					}
					if c.ProxyConfig.Filters.IsAllowed("live", VirtualInternetMusicCategoryName) {
						internetList, internetTargets := c.buildInternetMusicLiveStreams()
						if len(internetTargets) > 0 {
							c.RegisterStreamTargetsBatch(internetTargets)
						}
						if len(internetList) > 0 {
							aggregated = append(aggregated, internetList...)
						}
					}
					c.MarkFullLiveCatalogLoaded()
				}
				if action == "get_vod_categories" && c.ProxyConfig != nil && c.ProxyConfig.Filters != nil && len(c.ProxyConfig.Filters.GetWatchlist("vod")) > 0 {
			aggregated = append([]map[string]interface{}{{
				"category_id":   VirtualWatchlistVODCategoryID,
				"category_name": VirtualWatchlistCategoryName,
				"parent_id":     0,
			}}, aggregated...)
		}
		if action == "get_series_categories" && c.ProxyConfig != nil && c.ProxyConfig.Filters != nil && len(c.ProxyConfig.Filters.GetWatchlist("series")) > 0 {
			aggregated = append([]map[string]interface{}{{
				"category_id":   VirtualWatchlistSeriesCategoryID,
				"category_name": VirtualWatchlistCategoryName,
				"parent_id":     0,
			}}, aggregated...)
		}
		resp = aggregated
			}
		}

	case "get_vod_info":
		vodID := ""
		if len(q["vod_id"]) > 0 {
			vodID = q["vod_id"][0]
		}
		targetProv, origID := c.ResolveTargetStream("movie", vodID)
		client, errClient := getClientForProvider(targetProv)
		if errClient != nil {
			return nil, http.StatusBadGateway, errClient
		}
		subQ := url.Values{}
		for k, v := range q {
			subQ[k] = v
		}
		subQ.Set("vod_id", origID)
		resp, httpcode, err = client.Action(c.ProxyConfig, action, subQ)
		if err != nil {
			return nil, httpcode, err
		}
		if movieName, movieIcon := extractVODInfoMetadata(resp); movieName != "" || movieIcon != "" {
			provIdx := c.FindProviderIndex(targetProv)
			c.RegisterStreamTarget(vodID, StreamRoutingTarget{
				ProviderIndex: provIdx,
				VirtualID:     vodID,
				OriginalID:    origID,
				StreamType:    "movie",
				Name:          movieName,
				Icon:          movieIcon,
			})
		}

	case "get_series_info":
		seriesID := ""
		if len(q["series_id"]) > 0 {
			seriesID = q["series_id"][0]
		}
		targetProv, origID := c.ResolveTargetStream("series", seriesID)
		client, errClient := getClientForProvider(targetProv)
		if errClient != nil {
			return nil, http.StatusBadGateway, errClient
		}
		subQ := url.Values{}
		for k, v := range q {
			subQ[k] = v
		}
		subQ.Set("series_id", origID)
		resp, httpcode, err = client.Action(c.ProxyConfig, action, subQ)
		if err != nil {
			return nil, httpcode, err
		}

		provIdx := c.FindProviderIndex(targetProv)
		b, _ := json.Marshal(resp)
		var seriesData map[string]interface{}
		if errU := unmarshalJSONUseNumber(b, &seriesData); errU == nil {
			fallbackName := ""
			fallbackCover := ""
			if existingSeries, ok := c.LookupStreamMetadataByType("series", seriesID); ok {
				fallbackName = existingSeries.Name
				if fallbackName == "" {
					fallbackName = existingSeries.SeriesName
				}
				fallbackCover = existingSeries.Icon
			}
			batchTargets := extractSeriesInfoTargets(seriesData, provIdx, fallbackName, fallbackCover)
			if len(batchTargets) > 0 {
				c.RegisterStreamTargetsBatch(batchTargets)
				c.saveSeriesMetadataCacheAsync()
			}
		}

	case "get_short_epg", "get_simple_data_table", "get_simple_date_table":
		streamID := ""
		if len(q["stream_id"]) > 0 {
			streamID = q["stream_id"][0]
		}
		targetProv, origID := c.ResolveTargetStream("live", streamID)
		client, errClient := getClientForProvider(targetProv)
		if errClient != nil {
			return nil, http.StatusBadGateway, errClient
		}
		subQ := url.Values{}
		for k, v := range q {
			subQ[k] = v
		}
		subQ.Set("stream_id", origID)
		resp, httpcode, err = client.Action(c.ProxyConfig, action, subQ)
		if err != nil {
			if httpcode == http.StatusUnauthorized || httpcode == http.StatusForbidden {
				invalidateClientForProvider(targetProv)
			}
			return nil, httpcode, err
		}

		if c.epgEnricher != nil && httpcode == http.StatusOK && resp != nil {
			meta, ok := c.LookupStreamMetadata(streamID)
			chanName := ""
			epgID := ""
			origMetaID := streamID
			categoryGroup := ""
			if ok {
				chanName = meta.Name
				epgID = meta.EPGChannelID
				if meta.OriginalID != "" {
					origMetaID = meta.OriginalID
				}
				categoryGroup = meta.CategoryGroup
			}
			epgID = c.epgEnricher.ResolveChannelEPGIDForIDs(origMetaID, streamID, chanName, epgID, categoryGroup)
			sourceID := c.epgEnricher.GetCustomMappingSourceForIDs(origMetaID, streamID, chanName)

			if respBytes, errM := json.Marshal(resp); errM == nil && len(respBytes) > 0 {
				var epgData map[string]interface{}
				if errJson := json.Unmarshal(respBytes, &epgData); errJson == nil {
					rawListings, _ := epgData["epg_listings"].([]interface{})
					enriched := c.epgEnricher.EnrichXtreamEPGListingsForIDs(origMetaID, streamID, chanName, epgID, rawListings, sourceID)
					epgData["epg_listings"] = enriched
					resp = epgData
				} else {
					var rawArr []interface{}
					if errArr := json.Unmarshal(respBytes, &rawArr); errArr == nil {
						enriched := c.epgEnricher.EnrichXtreamEPGListingsForIDs(origMetaID, streamID, chanName, epgID, rawArr, sourceID)
						resp = enriched
					}
				}
			}
		}

	default:
		client, errClient := getClientForProvider(enabled[0])
		if errClient != nil {
			return nil, http.StatusBadGateway, errClient
		}
		resp, httpcode, err = client.Action(c.ProxyConfig, action, q)
		if err != nil {
			if httpcode == http.StatusUnauthorized || httpcode == http.StatusForbidden {
				invalidateClientForProvider(enabled[0])
			}
			return nil, httpcode, err
		}
	}

	return resp, httpcode, err
}

func (c *Config) xtreamXMLTV(ctx *gin.Context) {
	cacheKey := "xmltv_cache_key"
	entry, ok, isExpired := c.xmltvCache.Get(cacheKey)

	if ok {
		log.Printf("[iptv-proxy] %v | %s | xmltv.php cache hit (expired: %v)\n", time.Now().Format("2006/01/02 - 15:04:05"), ctx.ClientIP(), isExpired)
		ctx.Header("Cache-Control", "no-store, no-cache, must-revalidate")
		writeCachedHTTPResponse(ctx, http.StatusOK, entry)

		if isExpired {
			c.refreshingMutex.Lock()
			if !c.refreshing[cacheKey] {
				c.refreshing[cacheKey] = true
				c.refreshingMutex.Unlock()

				go func() {
					defer func() {
						c.refreshingMutex.Lock()
						c.refreshing[cacheKey] = false
						c.refreshingMutex.Unlock()
					}()

					log.Printf("[iptv-proxy] Background XMLTV refresh starting...")
					enabled := c.GetEnabledProvidersOrFallback()
					if len(enabled) == 0 {
						return
					}
					c.EnsureLiveStreamMetadataLoaded()
					var xmlPayload []byte
					if c.epgEnricher != nil {
						xmlPayload = c.epgEnricher.EnrichXMLTV(nil, c.GetLiveStreamMetadataList())
					} else if client, err := getClientForProvider(enabled[0]); err == nil {
						xmlPayload, _ = client.GetXMLTV()
					}
					if len(xmlPayload) > 0 {
						c.xmltvCache.Set(cacheKey, xmlPayload, "application/xml")
					}
					log.Printf("[iptv-proxy] Background XMLTV refresh completed successfully.")
				}()
			} else {
				c.refreshingMutex.Unlock()
			}
		}
		return
	}

	var resp []byte
	var fetchErr error
	var fetchStatus int

	c.metadataInFlight.Do("xmltv:"+cacheKey, func() {
		if cached, ok, isExpired := c.xmltvCache.Get(cacheKey); ok && !isExpired {
			resp = cached.payload
			return
		}
		enabled := c.GetEnabledProvidersOrFallback()
		if len(enabled) == 0 {
			fetchStatus = http.StatusBadGateway
			return
		}

		var xmlPayload []byte
		if c.epgEnricher != nil {
			// Build guide directly from the local EPG enricher index without downloading & discarding
			// potentially 50+ MiB of raw upstream xmltv.php bytes.
			c.EnsureLiveStreamMetadataLoaded()
			xmlPayload = c.epgEnricher.EnrichXMLTV(nil, c.GetLiveStreamMetadataList())
		} else {
			client, err := getClientForProvider(enabled[0])
			if err != nil {
				fetchStatus = http.StatusInternalServerError
				fetchErr = err
				return
			}
			xmlPayload, _ = client.GetXMLTV()
		}

		c.xmltvCache.Set(cacheKey, xmlPayload, "application/xml")
		resp = xmlPayload
	})

	if fetchStatus == http.StatusBadGateway {
		ctx.AbortWithStatus(http.StatusBadGateway)
		return
	}
	if fetchStatus == http.StatusInternalServerError {
		ctx.AbortWithError(http.StatusInternalServerError, fetchErr) // nolint: errcheck
		return
	}
	ctx.Header("Cache-Control", "no-store, no-cache, must-revalidate")
	if cached, ok, _ := c.xmltvCache.Get(cacheKey); ok && len(cached.payload) > 0 {
		writeCachedHTTPResponse(ctx, http.StatusOK, cached)
		return
	}

	ctx.Data(http.StatusOK, "application/xml", resp)
}

func (c *Config) authenticateStreamUser(ctx *gin.Context, streamID string, streamType string) (func(), bool) {
	userParam := ctx.Param("user")
	passParam := ctx.Param("password")

	var authenticatedUser *config.UserItem
	if c.userManager != nil {
		if u, ok := c.userManager.Authenticate(userParam, passParam); ok {
			authenticatedUser = u
			c.userManager.RecordLogin(u.Username)
		}
	}
	if authenticatedUser == nil && (c.User.String() == userParam && c.Password.String() == passParam) {
		authenticatedUser = &config.UserItem{
			Username:       userParam,
			Password:       passParam,
			MaxConnections: 0,
			Enabled:        true,
		}
	}

	if authenticatedUser == nil {
		log.Printf("[iptv-proxy] Unauthorized stream request from %s for user %q", ctx.ClientIP(), userParam)
		ctx.AbortWithStatus(http.StatusUnauthorized)
		return nil, false
	}

	streamCtx, cancel := context.WithCancel(ctx.Request.Context())
	var slot *config.UserSlot
	var allowed bool = true
	if c.userManager != nil {
		streamURI := ctx.Request.URL.Path
		if streamURI == "" {
			streamURI = fmt.Sprintf("/%s/%s", streamType, streamID)
		}
		slot, allowed = c.userManager.AcquireSlot(authenticatedUser.Username, ctx.ClientIP(), streamID, streamURI, cancel)
	}

	if !allowed {
		log.Printf("[iptv-proxy] 403 Forbidden: User %q exceeded max connection limit (%d allowed) from IP %s",
			authenticatedUser.Username, authenticatedUser.MaxConnections, ctx.ClientIP())
		cancel()
		ctx.AbortWithStatusJSON(http.StatusForbidden, gin.H{
			"error": fmt.Sprintf("Max concurrent stream connections reached (%d)", authenticatedUser.MaxConnections),
		})
		return nil, false
	}

	ctx.Request = ctx.Request.WithContext(streamCtx)

	cleanup := func() {
		cancel()
		if c.userManager != nil && slot != nil {
			c.userManager.ReleaseSlot(authenticatedUser.Username, slot)
		}
	}
	return cleanup, true
}

func (c *Config) xtreamStreamHandler(ctx *gin.Context) {
	id := ctx.Param("id")
	cleanup, ok := c.authenticateStreamUser(ctx, id, "auto")
	if !ok {
		return
	}
	defer cleanup()

	baseID := strings.TrimSuffix(id, path.Ext(id))
	if customCh, found := c.getCustomMusicChannel(baseID); found {
		c.streamCustomMusicChannel(ctx, customCh)
		return
	}

	targetProv, origID := c.ResolveTargetStream("live", id)
	rpURL, err := url.Parse(fmt.Sprintf("%s/%s/%s/%s", targetProv.XtreamBaseURL, targetProv.XtreamUser, targetProv.XtreamPassword, origID))
	if err != nil {
		ctx.AbortWithError(http.StatusInternalServerError, err) // nolint: errcheck
		return
	}

	c.xtreamStream(ctx, rpURL)
}

func (c *Config) xtreamStreamLive(ctx *gin.Context) {
	id := ctx.Param("id")
	cleanup, ok := c.authenticateStreamUser(ctx, id, "live")
	if !ok {
		return
	}
	defer cleanup()

	baseID := strings.TrimSuffix(id, path.Ext(id))
	if customCh, found := c.getCustomMusicChannel(baseID); found {
		c.streamCustomMusicChannel(ctx, customCh)
		return
	}

	targetProv, origID := c.ResolveTargetStream("live", id)
	rpURL, err := url.Parse(fmt.Sprintf("%s/live/%s/%s/%s", targetProv.XtreamBaseURL, targetProv.XtreamUser, targetProv.XtreamPassword, origID))
	if err != nil {
		ctx.AbortWithError(http.StatusInternalServerError, err) // nolint: errcheck
		return
	}

	c.xtreamStream(ctx, rpURL)
}

func (c *Config) xtreamStreamPlay(ctx *gin.Context) {
	token := ctx.Param("token")
	t := ctx.Param("type")
	rpURL, err := url.Parse(fmt.Sprintf("%s/play/%s/%s", c.XtreamBaseURL, token, t))
	if err != nil {
		ctx.AbortWithError(http.StatusInternalServerError, err) // nolint: errcheck
		return
	}

	c.xtreamStream(ctx, rpURL)
}

func (c *Config) xtreamStreamTimeshift(ctx *gin.Context) {
	duration := ctx.Param("duration")
	start := ctx.Param("start")
	id := ctx.Param("id")
	cleanup, ok := c.authenticateStreamUser(ctx, id, "timeshift")
	if !ok {
		return
	}
	defer cleanup()

	targetProv, origID := c.ResolveTargetStream("live", id)
	rpURL, err := url.Parse(fmt.Sprintf("%s/timeshift/%s/%s/%s/%s/%s", targetProv.XtreamBaseURL, targetProv.XtreamUser, targetProv.XtreamPassword, duration, start, origID))
	if err != nil {
		ctx.AbortWithError(http.StatusInternalServerError, err) // nolint: errcheck
		return
	}

	c.stream(ctx, rpURL)
}

func (c *Config) xtreamStreamMovie(ctx *gin.Context) {
	id := ctx.Param("id")
	cleanup, ok := c.authenticateStreamUser(ctx, id, "movie")
	if !ok {
		return
	}
	defer cleanup()

	targetProv, origID := c.ResolveTargetStream("movie", id)
	rpURL, err := url.Parse(fmt.Sprintf("%s/movie/%s/%s/%s", targetProv.XtreamBaseURL, targetProv.XtreamUser, targetProv.XtreamPassword, origID))
	if err != nil {
		ctx.AbortWithError(http.StatusInternalServerError, err) // nolint: errcheck
		return
	}

	c.xtreamStream(ctx, rpURL)
}

func (c *Config) xtreamStreamSeries(ctx *gin.Context) {
	id := ctx.Param("id")
	cleanup, ok := c.authenticateStreamUser(ctx, id, "series")
	if !ok {
		return
	}
	defer cleanup()

	targetProv, origID := c.ResolveTargetStream("series", id)
	rpURL, err := url.Parse(fmt.Sprintf("%s/series/%s/%s/%s", targetProv.XtreamBaseURL, targetProv.XtreamUser, targetProv.XtreamPassword, origID))
	if err != nil {
		ctx.AbortWithError(http.StatusInternalServerError, err) // nolint: errcheck
		return
	}

	c.xtreamStream(ctx, rpURL)
}

func (c *Config) xtreamHlsStream(ctx *gin.Context) {
	chunk := ctx.Param("chunk")
	token := ctx.Param("token")
	s := strings.Split(chunk, "_")
	if len(s) != 2 {
		ctx.AbortWithError( // nolint: errcheck
			http.StatusInternalServerError,
			errors.New("HSL malformed chunk"),
		)
		return
	}
	channel := s[0]

	// 1. Serve from RAM cache if another device already fetched this segment
	if c.chunkCache != nil {
		if cachedData, cType, found := c.chunkCache.Get(chunk); found {
			ctx.Header("Access-Control-Allow-Origin", "*")
			ctx.Header("Access-Control-Allow-Methods", "GET, HEAD, OPTIONS")
			ctx.Header("Access-Control-Allow-Headers", "*")
			ctx.Header("X-Proxy-Cache", "HIT")
			if cType == "" {
				cType = "video/mp2t"
			}
			ctx.Data(http.StatusOK, cType, cachedData)
			return
		}
	}

	// 2. Resolve redirect URL: match token first to keep device on its own stream session
	url, err := getHlsRedirectURL(token, channel)
	if err != nil {
		ctx.AbortWithError(http.StatusInternalServerError, err) // nolint: errcheck
		return
	}

	req, err := url.Parse(
		fmt.Sprintf(
			"%s://%s/hls/%s/%s",
			url.Scheme,
			url.Host,
			token,
			chunk,
		),
	)

	if err != nil {
		ctx.AbortWithError(http.StatusInternalServerError, err) // nolint: errcheck
		return
	}

	c.xtreamStream(ctx, req)
}

func (c *Config) xtreamHlsrStream(ctx *gin.Context) {
	channel := ctx.Param("channel")
	token := ctx.Param("token")
	chunk := ctx.Param("chunk")

	if c.chunkCache != nil && chunk != "" {
		if cachedData, cType, found := c.chunkCache.Get(chunk); found {
			ctx.Header("Access-Control-Allow-Origin", "*")
			ctx.Header("Access-Control-Allow-Methods", "GET, HEAD, OPTIONS")
			ctx.Header("Access-Control-Allow-Headers", "*")
			ctx.Header("X-Proxy-Cache", "HIT")
			if cType == "" {
				cType = "video/mp2t"
			}
			ctx.Data(http.StatusOK, cType, cachedData)
			return
		}
	}

	url, err := getHlsRedirectURL(token, channel)
	if err != nil {
		ctx.AbortWithError(http.StatusInternalServerError, err) // nolint: errcheck
		return
	}

	targetProv, _ := c.ResolveTargetStream("live", channel)
	upstreamUser := targetProv.XtreamUser
	upstreamPass := targetProv.XtreamPassword
	if upstreamUser == "" {
		upstreamUser = c.XtreamUser.String()
	}
	if upstreamPass == "" {
		upstreamPass = c.XtreamPassword.String()
	}

	req, err := url.Parse(
		fmt.Sprintf(
			"%s://%s/hlsr/%s/%s/%s/%s/%s/%s",
			url.Scheme,
			url.Host,
			ctx.Param("token"),
			upstreamUser,
			upstreamPass,
			ctx.Param("channel"),
			ctx.Param("hash"),
			ctx.Param("chunk"),
		),
	)

	if err != nil {
		ctx.AbortWithError(http.StatusInternalServerError, err) // nolint: errcheck
		return
	}

	c.xtreamStream(ctx, req)
}

func (c *Config) metadataCacheKey(action string, q url.Values) (string, bool) {
	if c == nil || c.metadataCache == nil || c.MetadataCacheTTL <= 0 {
		return "", false
	}

	switch action {
	case "get_live_categories", "get_vod_categories", "get_series_categories",
		"get_live_streams", "get_vod_streams", "get_vod_info", "get_series",
		"get_series_info", "get_short_epg", "get_simple_data_table", "get_simple_date_table":
		return action + "|" + canonicalizeQuery(q), true
	default:
		return "", false
	}
}

func canonicalizeQuery(q url.Values) string {
	if len(q) == 0 {
		return ""
	}

	keys := make([]string, 0, len(q))
	for k := range q {
		if k == "username" || k == "password" {
			continue
		}
		keys = append(keys, k)
	}
	sort.Strings(keys)

	var b strings.Builder
	first := true
	for _, k := range keys {
		values := append([]string(nil), q[k]...)
		sort.Strings(values)
		for _, v := range values {
			if !first {
				b.WriteByte('&')
			}
			first = false
			b.WriteString(k)
			b.WriteByte('=')
			b.WriteString(v)
		}
	}

	return b.String()
}

func getHlsRedirectURL(token, channel string) (*url.URL, error) {
	hlsChannelsRedirectURLLock.RLock()
	defer hlsChannelsRedirectURLLock.RUnlock()

	// Prioritize token match to keep multi-device stream sessions separate
	if token != "" {
		if entry, ok := hlsChannelsRedirectURL[token]; ok {
			u := entry.target
			return &u, nil
		}
	}

	entry, ok := hlsChannelsRedirectURL[channel+".m3u8"]
	if !ok {
		entry, ok = hlsChannelsRedirectURL[channel]
	}
	if !ok {
		return nil, errors.New("HLS redirect url not found")
	}

	u := entry.target
	return &u, nil
}

func (c *Config) hlsXtreamStream(ctx *gin.Context, oriURL *url.URL) {
	var transport http.RoundTripper
	if c.httpClient != nil {
		transport = c.httpClient.Transport
	}
	client := &http.Client{
		Transport: transport,
		Timeout:   30 * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}

	req, err := http.NewRequest("GET", oriURL.String(), nil)
	if err != nil {
		ctx.AbortWithError(http.StatusInternalServerError, err) // nolint: errcheck
		return
	}

	mergeHttpHeader(req.Header, ctx.Request.Header)
	req.Header.Set("User-Agent", c.GetUpstreamUserAgent())
	if c.Referer != "" {
		req.Header.Set("Referer", c.Referer)
	} else {
		req.Header.Del("Referer")
	}
	cleanUpstreamHeaders(req.Header)

	resp, err := c.doRequestWithProxyRetry(client, req)
	if (err != nil || (resp != nil && isFailoverEligibleStatus(resp.StatusCode))) && !isProxyError(err) {
		backupURLs := c.GetAllProviderURLs()
		if c.ProxyConfig != nil && c.ProxyConfig.Provider != nil {
			for _, prov := range c.ProxyConfig.Provider.GetProviders() {
				if strings.Contains(prov.XtreamBaseURL, req.URL.Host) {
					for _, b := range prov.BackupURLs {
						if cb := config.CleanURL(b); cb != "" {
							backupURLs = append(backupURLs, cb)
						}
					}
					break
				}
			}
		}
		if len(backupURLs) > 1 {
			for _, bURL := range backupURLs {
				parsedB, errB := url.Parse(bURL)
				if errB != nil || parsedB.Host == req.URL.Host {
					continue
				}
				bReq := req.Clone(ctx.Request.Context())
				bReq.URL.Scheme = parsedB.Scheme
				bReq.URL.Host = parsedB.Host
				bReq.Host = parsedB.Host
				if c.Referer != "" {
					bReq.Header.Set("Referer", c.Referer)
				} else {
					bReq.Header.Del("Referer")
				}

				bResp, bErr := c.doRequestWithProxyRetry(client, bReq)
				if bErr == nil && bResp.StatusCode < 400 {
					if resp != nil && resp.Body != nil {
						resp.Body.Close()
					}
					resp = bResp
					err = nil
					c.TryAutoRotateToURL(bURL)
					break
				}
				if bResp != nil && bResp.Body != nil {
					bResp.Body.Close()
				}
			}
		}
	}
	if err != nil {
		ctx.AbortWithError(http.StatusInternalServerError, err) // nolint: errcheck
		return
	}
	if resp.StatusCode == http.StatusOK {
		b, err := ioutil.ReadAll(resp.Body)
		if err != nil {
			ctx.AbortWithError(http.StatusInternalServerError, err) // nolint: errcheck
			return
		}
		body := c.rewriteM3U8Body(string(b), ctx, oriURL)
		mergeHttpHeader(ctx.Writer.Header(), resp.Header)
		ctx.Header("Access-Control-Allow-Origin", "*")
		ctx.Header("Access-Control-Allow-Methods", "GET, HEAD, OPTIONS")
		ctx.Header("Access-Control-Allow-Headers", "*")
		ctx.Data(http.StatusOK, resp.Header.Get("Content-Type"), []byte(body))
		return
	}

	if resp.StatusCode == http.StatusFound {
		location, err := resp.Location()
		if err != nil {
			ctx.AbortWithError(http.StatusInternalServerError, err) // nolint: errcheck
			return
		}
		id := ctx.Param("id")
		baseID := strings.TrimSuffix(id, ".m3u8")
		entries := map[string]url.URL{
			id:               *location,
			baseID:           *location,
			baseID + ".m3u8": *location,
		}
		// Index by token from location path if present
		locParts := strings.Split(strings.Trim(location.Path, "/"), "/")
		for _, part := range locParts {
			if len(part) >= 16 && part != baseID {
				entries[part] = *location
			}
		}
		setHlsRedirectEntries(entries)

		chunkKey := location.String()
		isPlaylist := strings.Contains(chunkKey, ".m3u8")

		// Check HLS chunk RAM cache for non-playlist segments (.ts)
		if c.chunkCache != nil && !isPlaylist {
			if cachedData, cType, found := c.chunkCache.Get(chunkKey); found {
				ctx.Header("Access-Control-Allow-Origin", "*")
				ctx.Data(http.StatusOK, cType, cachedData)
				return
			}
		}

		hlsReq, err := http.NewRequest("GET", location.String(), nil)
		if err != nil {
			ctx.AbortWithError(http.StatusInternalServerError, err) // nolint: errcheck
			return
		}

		mergeHttpHeader(hlsReq.Header, ctx.Request.Header)
		hlsReq.Header.Set("User-Agent", c.GetUpstreamUserAgent())
		if c.Referer != "" {
			hlsReq.Header.Set("Referer", c.Referer)
		}
		cleanUpstreamHeaders(hlsReq.Header)

		hlsResp, err := c.doRequestWithProxyRetry(client, hlsReq)
		if err != nil {
			ctx.AbortWithError(http.StatusInternalServerError, err) // nolint: errcheck
			return
		}
		defer hlsResp.Body.Close()

		if isPlaylist {
			b, err := ioutil.ReadAll(io.LimitReader(hlsResp.Body, 4*1024*1024))
			if err != nil {
				ctx.AbortWithError(http.StatusInternalServerError, err) // nolint: errcheck
				return
			}
			body := c.rewriteM3U8Body(string(b), ctx, location)
			// Map any chunk tokens in the playlist to this server location
			tokenEntries := make(map[string]url.URL)
			for _, line := range strings.Split(string(b), "\n") {
				line = strings.TrimSpace(line)
				if strings.HasPrefix(line, "/hls/") {
					parts := strings.Split(strings.TrimPrefix(line, "/hls/"), "/")
					if len(parts) >= 2 && parts[0] != "" {
						tokenEntries[parts[0]] = *location
					}
				}
			}
			setHlsRedirectEntries(tokenEntries)
			mergeHttpHeader(ctx.Writer.Header(), hlsResp.Header)
			ctx.Header("Access-Control-Allow-Origin", "*")
			ctx.Header("Access-Control-Allow-Methods", "GET, HEAD, OPTIONS")
			ctx.Header("Access-Control-Allow-Headers", "*")
			ctx.Data(http.StatusOK, hlsResp.Header.Get("Content-Type"), []byte(body))
			return
		}

		// Stream .ts chunk directly to the viewer immediately (zero store-and-forward startup delay)
		// while teeing up to 10 MiB into chunkCache for other devices watching the same stream.
		mergeHttpHeader(ctx.Writer.Header(), hlsResp.Header)
		ctx.Header("Access-Control-Allow-Origin", "*")
		ctx.Header("Access-Control-Allow-Methods", "GET, HEAD, OPTIONS")
		ctx.Header("Access-Control-Allow-Headers", "*")
		ctx.Status(hlsResp.StatusCode)

		bufPtr := streamBufferPool.Get().(*[]byte)
		defer streamBufferPool.Put(bufPtr)

		const maxCacheableChunkBytes = 10 * 1024 * 1024
		var cacheBuf bytes.Buffer
		cacheEligible := c.chunkCache != nil && hlsResp.StatusCode == http.StatusOK &&
			(hlsResp.ContentLength <= 0 || hlsResp.ContentLength <= maxCacheableChunkBytes)

		var copyErr error
		ctx.Stream(func(w io.Writer) bool {
			buf := *bufPtr
			for {
				n, rerr := hlsResp.Body.Read(buf)
				if n > 0 {
					if cacheEligible {
						if cacheBuf.Len()+n <= maxCacheableChunkBytes {
							cacheBuf.Write(buf[:n])
						} else {
							cacheEligible = false
							cacheBuf.Reset()
						}
					}
					if _, werr := w.Write(buf[:n]); werr != nil {
						copyErr = werr
						return false
					}
				}
				if rerr != nil {
					if rerr != io.EOF {
						copyErr = rerr
					}
					return false
				}
			}
		})

		if cacheEligible && copyErr == nil && cacheBuf.Len() > 0 {
			c.chunkCache.Set(chunkKey, cacheBuf.Bytes(), hlsResp.Header.Get("Content-Type"))
		}
		return
	}

	ctx.Status(resp.StatusCode)
}

func (c *Config) rewriteM3U8Body(body string, ctx *gin.Context, location *url.URL) string {
	targetUser := ctx.Param("user")
	targetPass := ctx.Param("password")
	if targetUser == "" {
		if val, exists := ctx.Get("auth_user"); exists {
			if u, ok := val.(*config.UserItem); ok {
				targetUser = u.Username
				targetPass = u.Password
			}
		}
	}
	if targetUser == "" {
		targetUser = c.User.String()
	}
	if targetPass == "" {
		targetPass = c.Password.String()
	}

	body = strings.ReplaceAll(body, "/"+c.XtreamUser.String()+"/"+c.XtreamPassword.String()+"/", "/"+targetUser+"/"+targetPass+"/")
	if c.ProxyConfig != nil && c.ProxyConfig.Provider != nil {
		for _, prov := range c.ProxyConfig.Provider.GetProviders() {
			if prov.XtreamUser != "" && prov.XtreamPassword != "" {
				body = strings.ReplaceAll(body, "/"+prov.XtreamUser+"/"+prov.XtreamPassword+"/", "/"+targetUser+"/"+targetPass+"/")
			}
		}
	}

	proxyScheme := "http"
	if ctx.Request.TLS != nil || ctx.GetHeader("X-Forwarded-Proto") == "https" {
		proxyScheme = "https"
	}
	proxyBase := proxyScheme + "://" + ctx.Request.Host

	if location != nil && location.Host != "" {
		body = strings.ReplaceAll(body, location.Scheme+"://"+location.Host, proxyBase)
		body = strings.ReplaceAll(body, "http://"+location.Host, proxyBase)
		body = strings.ReplaceAll(body, "https://"+location.Host, proxyBase)
	}

	for _, u := range c.GetAllProviderURLs() {
		if parsed, err := url.Parse(u); err == nil && parsed.Host != "" {
			body = strings.ReplaceAll(body, parsed.Scheme+"://"+parsed.Host, proxyBase)
			body = strings.ReplaceAll(body, "http://"+parsed.Host, proxyBase)
			body = strings.ReplaceAll(body, "https://"+parsed.Host, proxyBase)
		}
	}

	return body
}

var episodeCodeSplitRe = regexp.MustCompile(`(?i)\bS\d{1,2}\s*E\d{1,3}\b`)

func unmarshalJSONUseNumber(b []byte, dst interface{}) error {
	dec := gojson.NewDecoder(bytes.NewReader(b))
	dec.UseNumber()
	return dec.Decode(dst)
}

func jsonScalarToString(v interface{}) string {
	if v == nil {
		return ""
	}
	switch val := v.(type) {
	case string:
		return strings.TrimSpace(val)
	case json.Number:
		s := strings.TrimSpace(val.String())
		if i, err := val.Int64(); err == nil {
			return strconv.FormatInt(i, 10)
		}
		if f, err := val.Float64(); err == nil && !math.IsNaN(f) && !math.IsInf(f, 0) && math.Trunc(f) == f {
			return strconv.FormatInt(int64(f), 10)
		}
		return s
	case float64:
		if math.IsNaN(val) || math.IsInf(val, 0) {
			return ""
		}
		if math.Trunc(val) == val {
			return strconv.FormatInt(int64(val), 10)
		}
		return strconv.FormatFloat(val, 'f', -1, 64)
	case float32:
		f := float64(val)
		if math.IsNaN(f) || math.IsInf(f, 0) {
			return ""
		}
		if math.Trunc(f) == f {
			return strconv.FormatInt(int64(f), 10)
		}
		return strconv.FormatFloat(f, 'f', -1, 32)
	case int:
		return strconv.Itoa(val)
	case int64:
		return strconv.FormatInt(val, 10)
	case int32:
		return strconv.FormatInt(int64(val), 10)
	case uint:
		return strconv.FormatUint(uint64(val), 10)
	case uint64:
		return strconv.FormatUint(val, 10)
	default:
		s := strings.TrimSpace(fmt.Sprint(v))
		if s == "<nil>" {
			return ""
		}
		return s
	}
}

func normalizeMediaIconURL(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" || s == "<nil>" {
		return ""
	}
	if strings.HasPrefix(s, "//") {
		return "https:" + s
	}
	if strings.HasPrefix(s, "http://") || strings.HasPrefix(s, "https://") {
		return s
	}
	if strings.HasPrefix(s, "/") && !strings.HasPrefix(s, "/admin/") {
		// Bare TMDB poster/backdrop path returned by some Xtream panels (e.g. "/ggFHVNu6YYI5L9pCfOacjizRGt.jpg")
		lower := strings.ToLower(s)
		if !strings.Contains(s[1:], "/") && (strings.HasSuffix(lower, ".jpg") || strings.HasSuffix(lower, ".jpeg") || strings.HasSuffix(lower, ".png") || strings.HasSuffix(lower, ".webp")) {
			return "https://image.tmdb.org/t/p/w500" + s
		}
		return s
	}
	if strings.HasPrefix(s, "/") {
		return s
	}
	return ""
}

func extractItemIcon(item map[string]interface{}) string {
	if item == nil {
		return ""
	}
	for _, key := range []string{"cover", "cover_big", "movie_image", "stream_icon", "icon", "poster"} {
		if val, ok := item[key]; ok && val != nil {
			if normalized := normalizeMediaIconURL(jsonScalarToString(val)); normalized != "" {
				return normalized
			}
		}
	}
	if bp, ok := item["backdrop_path"]; ok && bp != nil {
		switch b := bp.(type) {
		case string:
			if normalized := normalizeMediaIconURL(b); normalized != "" {
				return normalized
			}
		case []interface{}:
			for _, elem := range b {
				if normalized := normalizeMediaIconURL(jsonScalarToString(elem)); normalized != "" {
					return normalized
				}
			}
		}
	}
	return ""
}

func extractSeriesInfoTargets(seriesData map[string]interface{}, provIdx int, fallbackName, fallbackCover string) map[string]StreamRoutingTarget {
	if seriesData == nil {
		return nil
	}
	seriesName := strings.TrimSpace(fallbackName)
	seriesCover := normalizeMediaIconURL(fallbackCover)

	if infoMap, ok := seriesData["info"].(map[string]interface{}); ok {
		for _, k := range []string{"name", "title", "o_name"} {
			if n := jsonScalarToString(infoMap[k]); n != "" {
				seriesName = n
				break
			}
		}
		if c := extractItemIcon(infoMap); c != "" {
			seriesCover = c
		}
	}

	seasonCovers := make(map[string]string)
	firstSeasonCover := ""
	collectSeason := func(raw interface{}) {
		sm, ok := raw.(map[string]interface{})
		if !ok {
			return
		}
		c := extractItemIcon(sm)
		if c == "" {
			return
		}
		if firstSeasonCover == "" {
			firstSeasonCover = c
		}
		if sn := jsonScalarToString(sm["season_number"]); sn != "" {
			seasonCovers[sn] = c
		}
	}
	switch seasonsRaw := seriesData["seasons"].(type) {
	case []interface{}:
		for _, raw := range seasonsRaw {
			collectSeason(raw)
		}
	case map[string]interface{}:
		for _, raw := range seasonsRaw {
			collectSeason(raw)
		}
	}
	if seriesCover == "" && firstSeasonCover != "" {
		seriesCover = firstSeasonCover
	}

	batchTargets := make(map[string]StreamRoutingTarget)
	registerEpisode := func(seasonKey string, epMap map[string]interface{}) {
		if epMap == nil {
			return
		}
		epIDStr := jsonScalarToString(epMap["id"])
		if epIDStr == "" {
			epIDStr = jsonScalarToString(epMap["stream_id"])
		}
		if epIDStr == "" {
			return
		}

		epTitle := jsonScalarToString(epMap["title"])
		if epTitle == "" {
			epTitle = jsonScalarToString(epMap["name"])
		}
		seasonStr := strings.TrimSpace(seasonKey)
		if sVal := jsonScalarToString(epMap["season"]); sVal != "" {
			seasonStr = sVal
		}
		epNumStr := jsonScalarToString(epMap["episode_num"])
		if epNumStr == "" {
			epNumStr = jsonScalarToString(epMap["episode"])
		}

		epCover := seriesCover
		if epCover == "" && seasonStr != "" {
			epCover = seasonCovers[seasonStr]
		}
		if epInfo, ok := epMap["info"].(map[string]interface{}); ok {
			if epTitle == "" {
				epTitle = jsonScalarToString(epInfo["name"])
				if epTitle == "" {
					epTitle = jsonScalarToString(epInfo["title"])
				}
			}
			if seasonStr == "" {
				seasonStr = jsonScalarToString(epInfo["season"])
			}
			if epNumStr == "" {
				epNumStr = jsonScalarToString(epInfo["episode_num"])
			}
			if epCover == "" {
				epCover = extractItemIcon(epInfo)
			}
		}
		if epCover == "" {
			epCover = extractItemIcon(epMap)
		}

		resolvedSeriesName := seriesName
		if resolvedSeriesName == "" && epTitle != "" {
			if loc := episodeCodeSplitRe.FindStringIndex(epTitle); loc != nil && loc[0] > 0 {
				prefix := strings.TrimRight(strings.TrimSpace(epTitle[:loc[0]]), " -–—:|")
				if prefix != "" {
					resolvedSeriesName = prefix
				}
			}
		}

		epLabel := formatSeriesEpisodeLabel(resolvedSeriesName, epTitle, seasonStr, epNumStr)
		displayName := resolvedSeriesName
		if displayName == "" {
			displayName = epTitle
		}
		batchTargets[epIDStr] = StreamRoutingTarget{
			ProviderIndex: provIdx,
			VirtualID:     epIDStr,
			OriginalID:    epIDStr,
			StreamType:    "series_episode",
			Name:          displayName,
			SeriesName:    resolvedSeriesName,
			EpisodeTitle:  epLabel,
			Icon:          epCover,
		}
	}

	walkEpisodeContainer := func(seasonKey string, container interface{}) {
		switch items := container.(type) {
		case []interface{}:
			for _, raw := range items {
				if epMap, ok := raw.(map[string]interface{}); ok {
					registerEpisode(seasonKey, epMap)
				}
			}
		case map[string]interface{}:
			if _, hasID := items["id"]; hasID {
				registerEpisode(seasonKey, items)
				return
			}
			for _, raw := range items {
				if epMap, ok := raw.(map[string]interface{}); ok {
					registerEpisode(seasonKey, epMap)
				}
			}
		}
	}

	switch episodes := seriesData["episodes"].(type) {
	case map[string]interface{}:
		for seasonKey, epList := range episodes {
			walkEpisodeContainer(seasonKey, epList)
		}
	case []interface{}:
		for idx, item := range episodes {
			switch v := item.(type) {
			case []interface{}:
				walkEpisodeContainer(strconv.Itoa(idx+1), v)
			case map[string]interface{}:
				if _, hasID := v["id"]; hasID {
					registerEpisode("", v)
				} else if _, hasStreamID := v["stream_id"]; hasStreamID {
					registerEpisode("", v)
				} else {
					walkEpisodeContainer(strconv.Itoa(idx+1), v)
				}
			}
		}
	}

	return batchTargets
}

func extractVODInfoMetadata(resp interface{}) (string, string) {
	b, err := json.Marshal(resp)
	if err != nil {
		return "", ""
	}
	var data map[string]interface{}
	if err := unmarshalJSONUseNumber(b, &data); err != nil {
		return "", ""
	}
	name := ""
	icon := ""
	if infoMap, ok := data["info"].(map[string]interface{}); ok {
		for _, k := range []string{"name", "o_name", "title"} {
			if n := jsonScalarToString(infoMap[k]); n != "" {
				name = n
				break
			}
		}
		icon = extractItemIcon(infoMap)
	}
	if movieData, ok := data["movie_data"].(map[string]interface{}); ok {
		if name == "" {
			name = jsonScalarToString(movieData["name"])
		}
		if icon == "" {
			icon = extractItemIcon(movieData)
		}
	}
	return name, icon
}

func formatSeriesEpisodeLabel(seriesName, epTitle, seasonStr, epNumStr string) string {
	epTitle = strings.TrimSpace(epTitle)
	if seriesName != "" && epTitle != "" {
		trimmedSeries := strings.TrimSpace(seriesName)
		if strings.EqualFold(epTitle, trimmedSeries) {
			epTitle = ""
		} else if len(epTitle) >= len(trimmedSeries) && strings.EqualFold(epTitle[:len(trimmedSeries)], trimmedSeries) {
			rest := strings.TrimSpace(epTitle[len(trimmedSeries):])
			rest = strings.TrimLeft(rest, " -–—:|")
			if rest != "" {
				epTitle = strings.TrimSpace(rest)
			}
		}
	}
	sNum, sErr := strconv.Atoi(strings.TrimSpace(seasonStr))
	eNum, eErr := strconv.Atoi(strings.TrimSpace(epNumStr))
	code := ""
	if sErr == nil && eErr == nil && sNum >= 0 && eNum > 0 {
		code = fmt.Sprintf("S%02dE%02d", sNum, eNum)
	} else if eErr == nil && eNum > 0 {
		code = fmt.Sprintf("E%02d", eNum)
	}
	if code != "" {
		if epTitle == "" {
			return code
		}
		if strings.Contains(strings.ToUpper(epTitle), code) {
			return epTitle
		}
		return code + " · " + epTitle
	}
	return epTitle
}

func (c *Config) hasAnyUpstreamMusicCategory(enabled []config.ProviderItem) bool {
	for _, prov := range enabled {
		client, errClient := getClientForProvider(prov)
		if errClient != nil {
			continue
		}
		cats, errCats := client.GetCachedLiveCategories()
		if errCats != nil {
			continue
		}
		for _, cat := range cats {
			if IsMusicCategoryName(cat.Name) {
				return true
			}
		}
	}
	return false
}

func (c *Config) buildVirtualMusicLiveStreams(enabled []config.ProviderItem) ([]map[string]interface{}, map[string]StreamRoutingTarget) {
	result := []map[string]interface{}{}
	targets := make(map[string]StreamRoutingTarget)
	seen := make(map[string]bool)

	for provIdx, prov := range enabled {
		client, errClient := getClientForProvider(prov)
		if errClient != nil {
			continue
		}
		cats, errCats := client.GetCachedLiveCategories()
		if errCats != nil {
			continue
		}

		catNameByID := make(map[int64]string, len(cats))
		musicCatIDs := make(map[int64]bool)
		var musicCats []int64
		for _, cat := range cats {
			cid := int64(cat.ID)
			catNameByID[cid] = cat.Name
			if IsMusicCategoryName(cat.Name) {
				musicCatIDs[cid] = true
				musicCats = append(musicCats, cid)
			}
		}

		appendStream := func(st xtream.Stream, catName string) {
			origNum := int(st.ID)
			rawID := strconv.Itoa(origNum)
			var virtualID string
			var streamIDVal interface{} = origNum
			if provIdx > 0 {
				vNum := EncodeVirtualStreamID(provIdx, origNum)
				virtualID = strconv.Itoa(vNum)
				streamIDVal = vNum
			} else {
				virtualID = rawID
			}

			if seen[virtualID] {
				return
			}
			if c.ProxyConfig != nil && c.ProxyConfig.Filters != nil &&
				(c.ProxyConfig.Filters.IsMusicChannelExcluded(virtualID) || c.ProxyConfig.Filters.IsMusicChannelExcluded(rawID)) {
				return
			}
			seen[virtualID] = true

			epgGroup := epgGroupFromCategoryName(catName)
			epgID := st.EPGChannelID
			if c.epgEnricher != nil {
				epgID = c.epgEnricher.ResolveChannelEPGIDForIDs(rawID, virtualID, st.Name, epgID, epgGroup)
			}

			item := xtreamStreamToMap(st, streamIDVal, VirtualMusicCategoryID, epgID)

			targets[virtualID] = StreamRoutingTarget{
				ProviderIndex: provIdx,
				VirtualID:     virtualID,
				OriginalID:    rawID,
				StreamType:    "live",
				Name:          st.Name,
				Icon:          st.Icon,
				EPGChannelID:  epgID,
				CategoryGroup: epgGroup,
			}
			result = append(result, item)
		}

		// Fetch all live streams once so we catch MUSIC categories AND STINGRAY channels in any country/category
		if allStreams, errAll := client.GetCachedAllLiveStreams(); errAll == nil {
			for _, stream := range allStreams {
				cid := int64(stream.CategoryID)
				if !musicCatIDs[cid] && !IsMusicChannelName(stream.Name) {
					continue
				}
				appendStream(stream, catNameByID[cid])
			}
		} else {
			for _, cid := range musicCats {
				streams, errStreams := client.GetLiveStreams(strconv.FormatInt(cid, 10))
				if errStreams != nil {
					continue
				}
				for _, stream := range streams {
					appendStream(stream, catNameByID[cid])
				}
			}
		}
	}

	sort.SliceStable(result, func(i, j int) bool {
		ni := strings.ToLower(strings.TrimSpace(jsonScalarToString(result[i]["name"])))
		nj := strings.ToLower(strings.TrimSpace(jsonScalarToString(result[j]["name"])))
		return ni < nj
	})
	for i := range result {
		result[i]["num"] = i + 1
	}

	return result, targets
}

func customCategoryID(section string) string {
	sec := strings.TrimSpace(section)
	if sec == "" || strings.EqualFold(sec, VirtualInternetMusicCategoryName) {
		return VirtualInternetMusicCategoryID
	}
	var h uint32 = 2166136261
	for i := 0; i < len(sec); i++ {
		h ^= uint32(sec[i])
		h *= 16777619
	}
	return fmt.Sprintf("99%06d", h%1000000)
}

func (c *Config) buildInternetMusicLiveStreams() ([]map[string]interface{}, map[string]StreamRoutingTarget) {
	result := []map[string]interface{}{}
	targets := make(map[string]StreamRoutingTarget)
	seen := make(map[string]bool)

	if c != nil && c.ProxyConfig != nil && c.ProxyConfig.Filters != nil {
		for _, ch := range c.ProxyConfig.Filters.GetCustomMusicChannels() {
			if seen[ch.ID] {
				continue
			}
			seen[ch.ID] = true
			sec := strings.TrimSpace(ch.Category)
			if sec == "" {
				sec = VirtualInternetMusicCategoryName
			}
			catID := customCategoryID(sec)
			var streamIDVal interface{} = ch.ID
			if n, errConv := strconv.Atoi(ch.ID); errConv == nil {
				streamIDVal = n
			}
			icon := normalizeMediaIconURL(ch.Logo)
			if icon == "" && c.epgEnricher != nil && ch.EPGID != "" {
				icon = normalizeMediaIconURL(c.epgEnricher.GetChannelIcon(ch.EPGID))
			}
			item := map[string]interface{}{
				"num":                 0,
				"name":                ch.Name,
				"stream_type":         "live",
				"stream_id":           streamIDVal,
				"stream_icon":         icon,
				"epg_channel_id":      ch.EPGID,
				"added":               "0",
				"category_id":         catID,
				"custom_sid":          "",
				"tv_archive":          0,
				"direct_source":       "",
				"tv_archive_duration": 0,
			}
			targets[ch.ID] = StreamRoutingTarget{
				ProviderIndex: -1,
				VirtualID:     ch.ID,
				OriginalID:    ch.ID,
				StreamType:    "live",
				Name:          ch.Name,
				Icon:          icon,
				EPGChannelID:  ch.EPGID,
				CategoryGroup: sec,
			}
			result = append(result, item)
		}
	}

	sort.SliceStable(result, func(i, j int) bool {
		ni := strings.ToLower(strings.TrimSpace(jsonScalarToString(result[i]["name"])))
		nj := strings.ToLower(strings.TrimSpace(jsonScalarToString(result[j]["name"])))
		return ni < nj
	})
	for i := range result {
		result[i]["num"] = i + 1
	}

	return result, targets
}

func (c *Config) getCustomMusicChannel(baseID string) (config.CustomMusicChannel, bool) {
	if c == nil || c.ProxyConfig == nil || c.ProxyConfig.Filters == nil {
		return config.CustomMusicChannel{}, false
	}
	return c.ProxyConfig.Filters.GetCustomMusicChannelByID(baseID)
}

var m3u8TagURIRe = regexp.MustCompile(`URI="([^"]+)"`)

func (c *Config) streamCustomMusicChannel(ctx *gin.Context, ch config.CustomMusicChannel) {
	rawTarget := strings.TrimSpace(ctx.Query("target"))
	if rawTarget == "" {
		rawTarget = ch.URL
	}
	parsed, err := url.Parse(rawTarget)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		ctx.AbortWithError(http.StatusBadRequest, errors.New("invalid custom music stream URL")) // nolint: errcheck
		return
	}

	isLikelyM3U8 := strings.Contains(strings.ToLower(parsed.Path), ".m3u8") ||
		(ctx.Query("target") == "" && strings.HasSuffix(strings.ToLower(ctx.Param("id")), ".m3u8"))
	if !isLikelyM3U8 {
		c.stream(ctx, parsed)
		return
	}

	req, err := http.NewRequestWithContext(ctx.Request.Context(), http.MethodGet, parsed.String(), nil)
	if err != nil {
		ctx.AbortWithError(http.StatusInternalServerError, err) // nolint: errcheck
		return
	}
	req.Header.Set("User-Agent", c.GetUpstreamUserAgent())

	client := c.httpClient
	if client == nil {
		client = &http.Client{Timeout: 15 * time.Second}
	}
	resp, err := c.doRequestWithProxyRetry(client, req)
	if err != nil {
		ctx.AbortWithError(http.StatusBadGateway, err) // nolint: errcheck
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		ctx.Status(resp.StatusCode)
		return
	}

	bodyBytes, err := ioutil.ReadAll(io.LimitReader(resp.Body, 4*1024*1024))
	if err != nil {
		ctx.AbortWithError(http.StatusBadGateway, err) // nolint: errcheck
		return
	}

	cType := resp.Header.Get("Content-Type")
	trimmed := strings.TrimSpace(string(bodyBytes))
	if strings.HasPrefix(trimmed, "#EXTM3U") || strings.Contains(strings.ToLower(cType), "mpegurl") {
		baseURL := resp.Request.URL
		if baseURL == nil {
			baseURL = parsed
		}
		rewritten := c.rewriteExternalM3U8(string(bodyBytes), ctx, baseURL)
		ctx.Header("Access-Control-Allow-Origin", "*")
		ctx.Header("Access-Control-Allow-Methods", "GET, HEAD, OPTIONS")
		ctx.Header("Access-Control-Allow-Headers", "*")
		if cType == "" {
			cType = "application/vnd.apple.mpegurl"
		}
		ctx.Data(http.StatusOK, cType, []byte(rewritten))
		return
	}

	ctx.Header("Access-Control-Allow-Origin", "*")
	ctx.Data(http.StatusOK, cType, bodyBytes)
}

func (c *Config) rewriteExternalM3U8(body string, ctx *gin.Context, baseURL *url.URL) string {
	scheme := "http"
	if ctx.Request.TLS != nil || strings.EqualFold(ctx.GetHeader("X-Forwarded-Proto"), "https") {
		scheme = "https"
	}
	proxyEndpoint := scheme + "://" + ctx.Request.Host + ctx.Request.URL.Path

	resolveProxyURL := func(rawRef string) string {
		ref, err := url.Parse(strings.TrimSpace(rawRef))
		if err != nil {
			return rawRef
		}
		resolved := baseURL.ResolveReference(ref)
		return proxyEndpoint + "?target=" + url.QueryEscape(resolved.String())
	}

	lines := strings.Split(strings.ReplaceAll(body, "\r\n", "\n"), "\n")
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		if strings.HasPrefix(trimmed, "#") {
			if strings.Contains(trimmed, `URI="`) {
				lines[i] = m3u8TagURIRe.ReplaceAllStringFunc(line, func(match string) string {
					sub := m3u8TagURIRe.FindStringSubmatch(match)
					if len(sub) != 2 {
						return match
					}
					return `URI="` + resolveProxyURL(sub[1]) + `"`
				})
			}
			continue
		}
		lines[i] = resolveProxyURL(trimmed)
	}
	return strings.Join(lines, "\n")
}
