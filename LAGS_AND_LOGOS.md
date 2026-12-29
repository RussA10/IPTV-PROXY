# Lags and Logos

Documentation de l'analyse **« Lags and Logos »**, des **4 améliorations** implémentées dans `IPTV-Proxy`, et de la procédure de **retour arrière (rollback)**.

- **Date** : `2026-12-28`
- **Backup PC (ZIP)** : `backups/2026-12-28-Lags-and-Logos.zip`
- **Branche backup locale** : `backup/2026-12-28-Lags-and-Logos-pc`
- **Branche backup GitHub** : `backup/2026-12-28-Lags-and-Logos`
- **Tag Git** : `Lags-and-Logos`

---

## 1. Résumé de l'analyse

### A. Lags occasionnels & changement de provider / backup
1. **Rotations globales (`RotateToURL`) trop agressives** :
   - Sur les flux HLS `.m3u8` (`pkg/server/xtreamHandles.go`), toute erreur HTTP `>= 400` (même un `404` sur une chaîne morte) déclenchait une rotation globale vers une URL de backup.
   - Sur les flux live (`pkg/server/handlers.go`), jusqu'à 3 tentatives de backup étaient effectuées même sur `400/401/403/404`.
   - `RotateToURL` (`pkg/server/server.go`) modifiait `c.XtreamBaseURL`, `c.Referer` et `c.baseStreamURL` sans verrou (`mutex`), persistait dans `provider.json` et **vidait immédiatement les 3 caches** (`metadataCache`, `xmltvCache`, `chunkCache`), provoquant des lags pour tous les clients.
2. **Watchdog du relais partagé trop nerveux & pertes silencieuses** :
   - `stallTimeout = 8s` dans `pkg/server/relay.go` coupait le flux, injectait un paquet MPEG-TS *Discontinuity* (réinitialisant la synchro vidéo/audio dans TiviMate) et alternait immédiatement vers les URLs de backup.
   - `subscriberBuf = 128` (~1,68 Mo par client) jetait silencieusement des chunks lors de micro-ralentissements Wi-Fi/client, sans compteur ni log.
3. **Rafraîchissement EPG non aligné sur la nuit** :
   - `EPGEnricher.runPeriodicRefresher()` utilisait un `time.NewTicker(24 * time.Hour)` décalé selon l'heure de démarrage du serveur : les gros fichiers XMLTV (~22–45 Mo dans `data/epg_cache/`) pouvaient donc être téléchargés/parsés en plein prime time.
   - Il n'y avait pas de fenêtre de maintenance quotidienne à **03:00** quand aucun viewer n'est connecté.

### B. Logos des chaînes manquants dans TiviMate
- `EPGEnricher.GetChannelIcon(epgID)` existait déjà dans `pkg/server/epg_enricher.go` et les balises `<icon src="..."/>` des fichiers XMLTV étaient déjà parsées.
- Mais cette fonction n'était appelée que dans `pkg/server/admin.go` (interface admin), **jamais** pour les clients :
  - `EnrichXMLTV` émettait les `<channel>` live sans balise `<icon src="..."/>`.
  - `get_live_streams` ne retombait pas sur l'icône EPG si `stream_icon` était vide ou invalide.
  - La génération M3U n'écrivait `tvg-logo` que si l'icône du provider était non vide.

---

## 2. Résumé des 4 modifications appliquées

### 1. Failover intelligent & cooldown de rotation
- **`pkg/server/server.go`** :
  - Ajout de `rotateMu`, `lastRotatedAt` et `failoverEvents` sur `Config`.
  - Ajout de `isFailoverEligibleStatus(statusCode)` : failover autorisé uniquement sur erreur réseau, `5xx` ou `429` (jamais sur `400/401/403/404`).
  - Ajout de `TryAutoRotateToURL(newURL)` :
    - Exige **3 failovers en 30 s** avant de promouvoir une URL globalement.
    - Applique un **cooldown de 2 minutes** entre deux rotations automatiques.
    - Vide uniquement `chunkCache` (conserve `metadataCache` et `xmltvCache` chauds).
  - `RotateProviderToURL` / `rotateProviderToURLInternal` sécurisés par `rotateMu` (la rotation manuelle via l'admin garde `flushAllCaches = true`).
- **`pkg/server/handlers.go`** et **`pkg/server/xtreamHandles.go`** :
  - Failover conditionné à `isFailoverEligibleStatus`.
  - Remplacement de `c.RotateToURL(bURL)` par `c.TryAutoRotateToURL(bURL)`.

### 2. Relais plus tolérant & diagnostic des drops
- **`pkg/server/relay.go`** :
  - `subscriberBuf` : `128` (~1,68 Mo) → **`256`** (~3,37 Mo par client).
  - `stallTimeout` : `8s` → **`12s`**.
  - Ajout de `dropped` / `lastDropLog` sur `relaySubscriber` et `dropped_chunks` sur `ActiveStreamInfo`.
  - Log throttlé (max 1 fois / 30 s par client) en cas de chunks droppés pour un client lent.
  - Ajout de `StreamHub.HasActiveViewers()` (vérifie relais partagés et `directTaps`).

### 3. Maintenance quotidienne planifiée à 03:00
- **`pkg/server/server.go`** :
  - Ajout et démarrage de `StartDailyMaintenanceScheduler(ctx, 3, 0)` dans `NewServer`.
  - Chaque nuit à **03:00** (heure locale), **uniquement si `HasActiveViewers() == false`** :
    1. `c.epgEnricher.RefreshAll(false)`
    2. `c.InvalidateEPGCaches()`
    3. `c.chunkCache.Clear()`
    4. `runtime.GC()` + `debug.FreeOSMemory()`
- **`pkg/server/epg_enricher.go`** :
  - Retrait du lancement de `go e.runPeriodicRefresher()` (le rafraîchissement EPG quotidien passe désormais par la fenêtre de 03:00).

### 4. Fallback automatique des logos EPG pour TiviMate
- **`pkg/server/epg_enricher.go`** :
  - Extraction de `getChannelIconLocked(epgID)` (évite tout deadlock sous `e.mu.RLock()`).
  - Dans `EnrichXMLTV`, ajout de `<icon src="..."/>` pour chaque chaîne live (en utilisant `target.Icon`, sinon `getChannelIconLocked(resolvedEPG)` / `getChannelIconLocked(cid)`).
- **`pkg/server/xtreamHandles.go`** :
  - Fallback `c.epgEnricher.GetChannelIcon(epgID)` dans :
    - `registerAndBuildTrack` (M3U `tvg-logo` et `StreamRoutingTarget.Icon`)
    - `convertTypedStreamsResponse` (`get_live_streams` typé)
    - Les boucles JSON génériques `get_live_streams` (single-provider et multi-provider).

---

## 3. Vérification effectuée

- `go test ./...` : **OK**
  - `pkg/config` : OK (cached)
  - `pkg/server` : OK (`1.108s`)
  - `pkg/xtream-proxy` : OK (`4.157s`)
- `go build -buildvcs=false -o NUL .` : **OK**

---

## 4. Comment revenir en arrière (Rollback)

### Option A — Restaurer le snapshot « Lags and Logos » (backup PC ZIP)
```powershell
Expand-Archive -Path "D:\GitHub\IPTV-PROXY\backups\2026-12-28-Lags-and-Logos.zip" -DestinationPath "D:\GitHub\IPTV-PROXY" -Force
```

### Option B — Revenir à l'état AVANT « Lags and Logos » (branche git locale)
```powershell
Set-Location D:\GitHub\IPTV-PROXY
git checkout backup/2026-12-28-Lags-and-Logos-pc
```
*(Ou pour revenir uniquement aux fichiers modifiés par « Lags and Logos » sans changer de branche :)*
```powershell
git checkout backup/2026-12-28-Lags-and-Logos-pc -- pkg/server/server.go pkg/server/handlers.go pkg/server/relay.go pkg/server/epg_enricher.go pkg/server/xtreamHandles.go
```

### Option C — Depuis GitHub (branche de backup distante ou tag)
```powershell
git fetch origin
git checkout origin/backup/2026-12-28-Lags-and-Logos
# ou
git checkout tags/Lags-and-Logos
```
