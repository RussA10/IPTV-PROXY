# Music Internet Descriptions

Documentation de l'analyse **« Music Internet Descriptions »** et des changements apportés à la génération automatique du guide TV (EPG / XMLTV) pour la section **`MUSIC | INTERNET`** (131 chaînes).

## 1. Résumé de l'analyse

### A. État du cache et des icônes dans IPTV-Proxy
- **Icônes des chaînes** : les images (PNG/JPG) ne sont **jamais** téléchargées ni stockées sur le serveur ; seules les **URLs** (`stream_icon`, `tvg-logo`, `icon`) sont conservées et transmises au lecteur client.
- **Caches mémoire (RAM)** :
  - `streamRoutingMap` / `streamTypedRoutingMap` (`pkg/server/server.go`) : sans expiration temporelle (vidé au redémarrage ou réinitialisation du catalogue).
  - `EPGEnricher.channels` (`pkg/server/epg_enricher.go`) : URLs d'icônes XMLTV en RAM.
  - `metadataCache` : TTL **15 min** par défaut (`--metadata-cache-ttl`), limite **128 Mo**.
  - `xmltvCache` : TTL **30 min** par défaut (`--xmltv-cache-ttl`), limite **128 Mo**.
  - Caches client Xtream : **10 min** (`liveStreamsCache`), **15 min** (VOD/séries/catégories).
- **Cache disque** :
  - `data/epg_cache/*.xmltv` (compressés gzip) : `cache_ttl_hours` = **24 h** dans `data/settings.json`.
  - Fenêtre de rétention chargée en RAM lors du parsing (`pkg/server/epg_enricher.go`) : **`-6 h` (passé) à `+36 h` (futur)**.
  - `data/series_metadata_cache.json` : persistance optionnelle des épisodes de séries (jusqu'à 25 000 entrées). Les chaînes live ne sont pas persistées sur disque.

### B. Contenu des fichiers XMLTV téléchargés
- Les fichiers bruts contiennent `<channel>` (`id`, `display-name`, `icon`, parfois `url`) et `<programme>` (`title`, `sub-title`, `desc`, `category`, `icon`, `date`, `episode-num`, `series-id`, `credits`, `rating`, `star-rating`, `country`, `review`, `subtitles`, `premiere`, `previously-shown`, `live`).
- `IPTV-Proxy` (`readProgrammeTitleDesc` dans `pkg/server/epg_enricher.go`) ne parse que `title`, `desc`, `start`, `end` (et `SourceName`/`SourceURL`) pour garder une empreinte RAM minimale.
- Échantillon observé dans `data/epg_cache/` (au `2026-12-27 22:54 UTC`) : ~0,3 à 2,6 jours dans le passé (Plex TV : ~11,8 j) et ~0,2 à 8,0 jours à venir selon la source.

### C. Croisement des 131 chaînes `MUSIC | INTERNET` avec `iptv-org`
- Source de référence : `https://iptv-org.github.io/api/guides.json` (**181 158** entrées).
- **39 chaînes** trouvées dans `iptv-org` (~30 %) — 38 en correspondance exacte (`channel@feed`), 1 par ID de base (`ClubbingTV.us`).
- **92 chaînes** sans aucun guide dans `iptv-org` (web-TV / musicales indépendantes).
- Avec priorité de langue **`fr` → `en` → langue d'origine** (`fr`: 10, `en`: 15, autres: 14), la génération via Docker (`ghcr.io/iptv-org/epg:master`) a produit **`data/music-internet.xml`** (**191,6 Ko**, en 48 s) :
  - **27 chaînes** avec programmes réels (**538 `<programme>`** au total, dont **431** avec `<desc>` ≈ 80 %).
  - **12 chaînes** en échec/0 programme sur ce premier essai (`tvprofil.com` 403, `chaines-tv.orange.fr` socket hang up, `m.tv.sms.cz` SSL, `tv.mail.ru`/`tvtv.us` 404, `distro.tv` DNS, `sky.com`/`xumo.tv` 0 prog).
- Chargée localement via `file:///D:/GitHub/IPTV-PROXY/data/music-internet.xml` (ou `file:///data/music-internet.xml` sous Docker).
- Sur le VPS, l'automatisation est possible via un cron quotidien écrivant `/data/music-internet.xml.tmp` puis renommant en `/data/music-internet.xml` ; `IPTV-Proxy` recharge automatiquement les sources `file://` toutes les 4 h. *(Cela met à jour l'EPG uniquement, pas la liste des chaînes ni les flux `.m3u8` / logos.)*

## 2. Résumé des changements de code

Pour les chaînes `MUSIC | INTERNET` qui n'ont toujours aucun programme XMLTV réel (ex. les 61 chaînes sans description restantes), un fallback automatique génère des **blocs de 2 heures sur 7 jours** avec le **nom de la chaîne** dans le titre et la description (exemple : `X 102.7 FM` → titre `X 102.7 FM`, description `X 102.7 FM`).

- **[`pkg/server/epg_enricher.go`](pkg/server/epg_enricher.go)** :
  - Ajout du champ `isMusicInternetFn func(channelName, epgID string) bool` et de la méthode `SetMusicInternetMatcher(...)`.
  - Ajout de `BuildChannelNameFallbackPrograms(channelName string, now time.Time, sourceName string) []EPGProgram` (`blockHours = 2`, `totalBlocks = 84`, `Title` = `Description` = nom de la chaîne).
  - Ajout de `musicInternetFallbackPrograms(...)`, appelé après `ParseGoldenRelaxFromChannelName` dans :
    - `LookupProgrammes`
    - `LookupProgrammesFromSource`
    - `lookupProgramsForTargetLocked` (utilisé par `EnrichXMLTV`)
  - `SourceName` : `"Music Internet (Auto)"`.
- **[`pkg/server/server.go`](pkg/server/server.go)** :
  - Branchement de `cfg.epgEnricher.SetMusicInternetMatcher(...)` pour identifier automatiquement les chaînes de `cfg.ProxyConfig.Filters.GetCustomMusicChannels()` (correspondance par nom normalisé ou `epg_id`).
- **[`pkg/server/music_category_test.go`](pkg/server/music_category_test.go)** :
  - Ajout de `TestMusicInternetFallbackPrograms` (vérifie les 84 blocs de 2 h, titre/description, fallback actif pour une chaîne `MUSIC | INTERNET` et inactif pour une autre chaîne).

> **Comportement** : ne s'applique **que** lorsqu'aucun programme XMLTV réel n'existe pour la chaîne. Toutes les chaînes ayant déjà un vrai guide le conservent intact.

## 3. Vérification

- `go test ./pkg/server -run "TestMusic|TestGoldenRelax" -v` → **PASS** (`TestMusicChannelExclusionPersistence`, `TestMusicInternetFallbackPrograms`).
- `go build -buildvcs=false -o NUL .` → **OK**.
- Binaire `iptv-proxy-v2.02.exe` compilé avec `"Music Internet (Auto)"`. *(Attention : `iptv-proxy-v2.03.exe` et `iptv-proxy-v2.03-fast.exe` sont d'anciens binaires.)*

## 4. Recompiler et tester (PowerShell)

```powershell
Get-Process -Name "iptv-proxy*" -ErrorAction SilentlyContinue | Stop-Process -Force
go build -o iptv-proxy-v2.02.exe .
.\iptv-proxy-v2.02.exe
```

Test rapide de l'API (remplace le port si différent de `8080`) :

```powershell
curl.exe "http://localhost:8080/admin/api/epg-programme?channel_name=X+102.7+FM&stream_id=99000470&epg_id=X1027FM.aw@SD&hours=6"
```

## 5. Backups & Comment revenir en arrière (Rollback)

### Backups créés
- **PC (archive locale)** : `backups\2026-12-27-Music-Internet-Descriptions.zip`
- **Git local** :
  - Branche : `backup/2026-12-27-Music-Internet-Descriptions-pc`
  - Branche (poussée vers GitHub) : `backup/2026-12-27-Music-Internet-Descriptions`
  - Tag : `Music-Internet-Descriptions`

### Option 1 : Via Git / GitHub (recommandé)

```powershell
# Annuler uniquement le commit Music Internet Descriptions :
git revert HEAD

# Ou restaurer les 3 fichiers modifiés à l'état du commit précédent (810efc5) :
git checkout 810efc5 -- pkg/server/epg_enricher.go pkg/server/server.go pkg/server/music_category_test.go
```

### Option 2 : Via le backup local PC

Extraire `pkg\server\epg_enricher.go`, `pkg\server\server.go`, `pkg\server\music_category_test.go` depuis `backups\2026-12-27-Music-Internet-Descriptions.zip` (ou restaurer depuis la branche `backup/2026-12-27-Music-Internet-Descriptions-pc`), puis recompiler.

### Pousser la version PC (`main`) vers GitHub (PowerShell)

```powershell
git push origin main
```

> *Note : les modifications préexistantes dans `pkg/config/users.go` et `pkg/config/users_test.go` n'ont pas été incluses dans ce commit afin de garder le backup strictement dédié à **Music Internet Descriptions**.*
