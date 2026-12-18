# Performance Audit & Optimizations Changelog (2026-12-18)

## Résumé des changements appliqués

### 1. Configuration Mémoire & Conteneur
- **[Dockerfile](Dockerfile)** & **[docker-compose.yml](docker-compose.yml)** :
  - `GOMEMLIMIT` augmenté de `512MiB` à `896MiB` pour éviter le *GC thrashing* sur le VPS (2 Go RAM) tout en conservant une marge confortable pour l'OS.

### 2. Génération XMLTV & EPG Enricher
- **[pkg/server/epg_enricher.go](pkg/server/epg_enricher.go)** :
  - `EnrichXMLTV` : suppression de `xmlEscape()` (allocation d'un `bytes.Buffer` + `string` à chaque champ), de `fmt.Sprintf` et de `Time.Format` dans les boucles de chaînes/programmes ; écriture directe dans le buffer via `writeXMLEscaped` (`xml.EscapeText`) et `AppendFormat`.
  - `EnrichXMLTV` : lorsque le catalogue live est chargé, les chaînes externes non mappées sans programmes ne sont plus émises dans le XMLTV.
  - `epgProxyHeadClient` & `epgProxyFetchClient` : ajout d'un `http.Transport` dédié avec `MaxIdleConnsPerHost: 16` et `TLSHandshakeTimeout`.

### 3. Authentification & Persistance Utilisateurs
- **[pkg/config/users.go](pkg/config/users.go)** :
  - `UserManager.RecordLogin` : la sauvegarde disque (`saveUnlocked` / `fsync`) est désormais exécutée de façon **asynchrone** en goroutine (protégée par `persistPending atomic.Bool`) après libération du verrou `m.Lock()`, afin de ne plus bloquer les requêtes HTTP de streaming.

### 4. Playlists M3U, Player API & Cache HLS
- **[pkg/server/xtreamHandles.go](pkg/server/xtreamHandles.go)** :
  - `xtreamGenerateM3u` : parallélisation des appels par catégorie (Live, VOD, Séries) via un pool borné de 4 goroutines et enregistrement groupé des cibles via `RegisterStreamTargetsBatch`.
  - `executePlayerAPI` : remplacement des appels unitaires `LookupStreamMetadata` (`RLock` par flux) dans les boucles par un snapshot unique `SnapshotCategoryGroups()` ([pkg/server/server.go](pkg/server/server.go)).
  - `hlsChannelsRedirectURL` : remplacement de la map non bornée par `hlsRedirectEntry` avec horodatage et purge automatique (`setHlsRedirectEntries`).
  - `cacheXtreamM3uForUser` : suppression immédiate de l'ancien fichier temporaire `.iptv-proxy.m3u` lors du renouvellement.
  - `hlsXtreamStream` : ajout d'un `Timeout: 30s` sur le client HTTP et bornage de la lecture à 16 MiB via `io.LimitReader`.
- **[pkg/server/server.go](pkg/server/server.go)** :
  - `marshallPlaylistIntoForUser` : écriture disque bufferisée via `bufio.NewWriterSize(into, 64*1024)` avant `Sync()`.

### 5. Logs & Filtres
- **[pkg/server/stats.go](pkg/server/stats.go)** :
  - `SystemLogBuffer` : conversion en buffer circulaire à index fixe (`head` / `count`) pour supprimer les décalages de slice à chaque ligne de log.
- **[pkg/config/filters.go](pkg/config/filters.go)** :
  - `Filters.IsAllowed` : pré-calcul des préfixes en majuscules (`upperLive`, `upperVOD`, `upperSeries`) lors de `Load()` et `Save()`.

---

## Comment revenir en arrière (Rollback)

Les branches de sauvegarde créées avant ces modifications sont :
- **Local (PC) :** `backup/2026-12-18-pre-Cache-HLS-and-Pooling-HTTP-pc`
- **GitHub (origin) :** `backup/2026-12-18-pre-Cache-HLS-and-Pooling-HTTP`

### Option A — Revenir complètement à la version précédente
```bash
git checkout main
git reset --hard backup/2026-12-18-pre-Cache-HLS-and-Pooling-HTTP-pc
# Pour forcer sur GitHub si nécessaire :
git push origin main --force-with-lease
```

### Option B — Restaurer depuis GitHub (ex. sur le VPS)
```bash
git fetch origin
git checkout -B main origin/backup/2026-12-18-pre-Cache-HLS-and-Pooling-HTTP
docker compose up -d --build
```
