# Speed Optimizations Changelog — v2.03-fast (2026-12-21)

## Résumé des changements appliqués

### 1. Caches RAM `RLock()` & Pré-compression Gzip ([pkg/server/cache.go](pkg/server/cache.go))
- `responseCache.Get` et `chunkCache.Get` : remplacement du `Lock()` exclusif par un **`RLock()`** concurrent avec horodatage `atomic.Int64` et sélection LRU échantillonnée (`selectLRUVictim`).
- `responseCache.Set` : pré-compression Gzip unique en arrière-plan lors de l'insertion (`compressCachePayload`), servie directement par `writeCachedHTTPResponse` (**0 % CPU et 0 allocation** sur les *cache hits* JSON/XML).

### 2. Accélération de `player_api.php`, `xmltv.php`, M3U & Watchlist ([pkg/server/xtreamHandles.go](pkg/server/xtreamHandles.go), [pkg/xtream-proxy/xtream-proxy.go](pkg/xtream-proxy/xtream-proxy.go), [pkg/server/server.go](pkg/server/server.go))
- Adoption de `goccy/go-json` et conversion directe des structs typées (`convertTypedStreamsResponse`, `xtreamStreamToMap`, `xtreamSeriesToMap`, `[]xtream.Category`) pour éliminer les doubles/triples `Marshal -> Unmarshal` JSON.
- Suppression du téléchargement inutile de `client.GetXMLTV()` lorsque `epgEnricher` est actif (`EnrichXMLTV` n'utilisait pas `rawXML`).
- Ajout de caches bulk en mémoire (15 min) pour VOD (`GetCachedAllVodStreams`), Séries (`GetCachedAllSeries`) et catégories Séries (`GetCachedSeriesCategories`) : génération M3U et Watchlist en 3 lectures RAM au lieu de centaines d'appels HTTP par catégorie.
- Réécriture M3U accélérée via `urlRewriteContext` + `strings.Replacer` pré-calculé hors boucle et retrait du `into.Sync()` bloquant.
- Fast-path XMLTV dans `writeXMLEscaped` ([pkg/server/epg_enricher.go](pkg/server/epg_enricher.go)) sans `xml.EscapeText` lorsqu'il n'y a pas de caractères spéciaux.

### 3. Streaming Direct/HLS, Cache DNS & Pool HTTP ([pkg/server/handlers.go](pkg/server/handlers.go), [pkg/server/server.go](pkg/server/server.go), [pkg/server/xtreamHandles.go](pkg/server/xtreamHandles.go))
- Streaming HLS direct dès le premier octet (plus de `ioutil.ReadAll` bloquant sur les segments `.ts` redirigés) tout en alimentant `chunkCache` à la volée.
- Coalescing des `Flush()` en Direct 1:1 : flush immédiat sur le premier paquet (TTFF instantané au zapping), puis par paliers de `64 Ko` ou `100 ms`.
- Cache DNS en mémoire (`TTL 5 min`) sur le `DialContext` direct + pool HTTP élargi (`MaxIdleConnsPerHost: 64`, `MaxConnsPerHost: 128`, `ReadBufferSize: 64 KiB`).
- `doRequestWithProxyRetry` ne purge plus le pool Keep-Alive global (`CloseIdleConnections`) lors d'une erreur isolée d'un flux.

### 4. Index `O(1)`, Cache Auth Admin & Logger unifié ([pkg/config/users.go](pkg/config/users.go), [pkg/config/filters.go](pkg/config/filters.go), [pkg/server/admin.go](pkg/server/admin.go), [pkg/server/stats.go](pkg/server/stats.go))
- Index `map` `O(1)` dans `UserManager` (auth/slots) et `Filters` (exclusions musique & chaînes custom).
- Cache mémoire de `admin.json` dans `getAdminCredentials()` / `adminSaveAdminAuth()`.
- Suppression de `globalLogBuffer` redondant au profit d'un unique `SystemLogBuffer` utilisant `bytes.IndexByte` sans concaténation `string` répétée.

### 5. Comment revenir en arrière (Rollback — « v2.03-fast »)
- **Backup Local (PC) :** `backup/2026-12-21-pre-Speed-Optimizations-pc` (et `backups/2026-12-21-pre-Speed-Optimizations.zip`)
- **Backup GitHub (`origin`) :** `backup/2026-12-21-pre-Speed-Optimizations`

```powershell
cd D:\GitHub\IPTV-PROXY
git fetch origin
git checkout main
git reset --hard origin/backup/2026-12-21-pre-Speed-Optimizations
git push origin main --force-with-lease
```

---

# Backup Provider & IPTV Server Performance Analyzer Changelog (2026-12-19)

## 1. Synthèse de l'analyse « IPTV Server Performance Analyzer »

Un audit complet en lecture seule (**924 sondes HTTP**, **3 passes intercalées** en mode Direct VPS `eth0` et via le tunnel VPN `iptv-proxy-gluetun`) a été réalisé sur l'inventaire initial de **154 serveurs de backup** (`38` IPv4 littérales + `116` domaines FQDN) :

- **Disponibilité & nettoyage DNS :**
  - **143 serveurs (92,86 %)** ont répondu `HTTP 200 OK` à `100 %` (`858/858` sondes réussies en Direct et via Gluetun).
  - **11 serveurs (7,14 %)** étaient totalement hors service (`0 %` de disponibilité) à cause d'erreurs DNS faisant autorité (`8 NXDOMAIN`, `2 NODATA`, `1 SERVFAIL`) et ont été exclus immédiatement.
- **Consolidation d'infrastructure (absence de diversité géographique réelle) :**
  - **100 % des 143 hôtes actifs** aboutissent dans **un seul et même sous-réseau IPv4 `/24`** (`60` adresses IP uniques observées), derrière une configuration frontale identique `nginx/1.18.0 (Ubuntu)` sans proxy CDN Cloudflare.
  - Les **105 domaines actifs** utilisent tous un **`TTL = 60s`** réparti sur **12 pools round-robin de 4 IP** espacées d'un pas fixe de `+63` (**90 domaines sur 105** partagent exactement les **4 mêmes adresses IP**, dont **22 alias `CNAME`** et **13 doublons `www.*`** qui ajoutent une résolution DNS supplémentaire inutile).
- **Comparaison de latence (IPv4 littérales vs Domaines, Direct vs Gluetun VPN) :**
  - **IPv4 littérales (zéro pénalité DNS) :** TTFB médian de **`192,13 ms`** en Direct (`35/38` classés `EXCELLENT < 200 ms`) et **`218,70 ms`** via Gluetun VPN, avec une gigue (*jitter*) inférieure à **`0,90 ms`** sur les meilleurs nœuds (`0,16 ms` à `0,83 ms`).
  - **Domaines FQDN (`TTL = 60s`) :** TTFB médian de **`253,52 ms`** en Direct et **`254,56 ms`** via Gluetun (`+36` à `+62 ms` de surcoût DNS récurrent toutes les 60 secondes), avec un risque de pic DNS dans le tunnel VPN (jusqu'à **`1 294,19 ms`** observés sur un domaine instable, gigue `474,77 ms`).
  - **Surcoût pur du tunnel Gluetun (NordVPN OpenVPN, `tun0` MTU `1431`) :** **`+26,57 ms`** de TTFB médian avec **`0` paquet perdu**.
- **Filtrage WAF Nginx (`User-Agent`) :**
  - Tous les serveurs actifs rejettent les User-Agents CLI (`curl/*`, `wget`, `python`) par un `TCP RST` immédiat (`Nginx return 444`), tandis que le `User-Agent` applicatif configuré (`IPTVSmartersPro`) obtient `HTTP 200 OK` sur 100 % des hôtes résolvables.
- **Réduction du pool de failover :**
  - Comme des dizaines d'URL pointaient vers les mêmes pools de 4 IP, l'inventaire de **154 backups** a été réduit à **moins de 10 serveurs optimaux** sélectionnés sur des pools IP distincts (priorité aux IPv4 littérales à gigue `< 0,9 ms` et aux domaines apex Direct-A les plus stables).

*(Les rapports complets, CSV de benchmark et tableau de bord HTML restent stockés localement dans `diagnostics/iptv_audit_20261219/` sans exposer d'adresses IP ou d'URL de fournisseurs sur GitHub.)*

---

## 2. Changements appliqués au test des serveurs de backup (Test un par un)

Le test groupé par lots de 5 (`batchSize = 5` / `maxConcurrentTests = 5`), initialement mis en place pour accélérer la vérification de 154 serveurs, a été remplacé par un **test séquentiel un par un** adapté à un pool réduit (`< 10` backups). Cela évite les pics de connexions simultanées sur le compte Xtream (`max_connections`) ainsi que la contention sur le mono-vCPU du VPS, tout en mesurant la latence réelle isolée de chaque serveur :

- **Interface Web ([pkg/server/web/admin.js](pkg/server/web/admin.js)) :**
  - `runBackupTests` : suppression du découpage par groupes de 5 (`batchSize = 5`) ; chaque serveur (principal + backups) est désormais testé individuellement l'un après l'autre avec mise à jour immédiate du statut (`Testing` → `Completed · sorted by speed`) et de la barre de progression.
  - `renderBackupTestProgress` : libellé mis à jour de `Testing in batches of 5` vers `Testing servers one by one`.
- **Serveur Go ([pkg/server/admin.go](pkg/server/admin.go)) :**
  - `adminTestProviders` (`/admin/api/providers/test`) : suppression du parallélisme par lots (`maxConcurrentTests = 5` / `sync.WaitGroup`) au profit d'une exécution séquentielle unitaire avec arrêt immédiat si le contexte HTTP est annulé (`Stop`).
  - `adminTestProvider` (`/admin/api/provider/test`) : passage des tests d'URL en exécution séquentielle un par un (suppression des goroutines simultanées) avec vérification d'annulation du contexte.

---

## 3. Comment revenir en arrière (Rollback — « Backup Provider »)

Les branches de sauvegarde créées avant cette mise à jour sont :
- **Backup Local (PC) :** `backup/2026-12-19-pre-Backup-Provider-pc` *(état exact du PC avant « Backup Provider »)*
- **Backup GitHub (`origin`) :** `backup/2026-12-19-pre-Backup-Provider` *(état exact de GitHub `origin/main` avant le push)*

### Option A — Revenir à la sauvegarde locale du PC (`backup/2026-12-19-pre-Backup-Provider-pc`)
```powershell
cd D:\GitHub\IPTV-PROXY
git checkout main
git reset --hard backup/2026-12-19-pre-Backup-Provider-pc
# Pour pousser ce retour arrière sur GitHub si nécessaire :
git push origin main --force-with-lease
```

### Option B — Revenir à la sauvegarde GitHub (`backup/2026-12-19-pre-Backup-Provider`, sur PC ou VPS)
```bash
git fetch origin
git checkout -B main origin/backup/2026-12-19-pre-Backup-Provider
# Sur GitHub si vous souhaitez restaurer origin/main à cet état :
git push origin main --force-with-lease
# Sur le VPS pour reconstruire le conteneur :
docker compose up -d --build
```

---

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
