# V2 Update - EPG Preview (2026-12-18)

## Résumé des modifications
- **En-tête & Navigation (`admin.html`, `admin.js`) :**
  - Suppression du logo (`brand-emblem`) à côté du titre **IPTV Manager**.
  - Suppression de l'icône cloche (`#v2BellBtn`) et de l'onglet **Statistics** dans le menu principal, remplacés par une icône engrenage (`#headerSettingsBtn`) en haut de page ouvrant directement **Settings**.
  - Suppression du bouton **Save Filters** dupliqué dans l'en-tête (`#saveFiltersBtn`) pour **Channels**, **Films** et **Series**.
  - Réorganisation du menu principal : `Providers · Users · Streams · VPN | EPG · Channels · Films · Series`.
- **Page Global Settings simplifiée en une seule page (`admin.html`, `admin_v2.css`, `admin_v2.js`, `settings.go`) :**
  - Regroupement des 3 sections (**Appearance & UI**, **EPG & Catalog**, **System Health, Backup & Logs**) sur une seule page pleine largeur sans menu latéral, avec grilles alignées en 4 colonnes sur desktop.
  - Suppression complète des sections **Admin & Alerts** (webhooks Discord/Telegram/custom, API keys), **Proxy & Network**, **Statistics** (`StatsCollector`, `/api/v2/stats*`, Chart.js), ainsi que des options **Timezone (EPG & Logs)** et **Auto-Hide Offline Channels**.
- **System Logs (`admin.html`, `admin_v2.js`, `admin_v2.css`, `server.go`, `stats.go`) :**
  - Formatage condensé des lignes : `[HH:MM:SS] - YYYY/MM/DD - [source] message` (et `[WARN]` / `[ERROR]` conservés pour les alertes/erreurs).
  - Capture des logs HTTP Gin (`200`, `404`, `5xx`, etc.) dans `SystemLogBuffer` sans codes ANSI, avec exclusion des endpoints de polling (`/admin/api/v2/system/logs`, `/admin/api/v2/system/health`).
  - Fenêtre agrandie (`height: 680px`), boutons de filtre directs (`ALL | INFO | WARN | ERROR`) et interrupteur **Auto (5s)** pour le rafraîchissement automatique.
- **Performance & EPG Preview (`admin.go`, `admin.js`) :**
  - `adminGetCategories` (`/admin/api/categories`) parallélisé par fournisseur et par type (Live/VOD/Series) avec cache mémoire de 10 minutes (contourné via `?refresh=1` ou sauvegarde des fournisseurs).
  - `playEPGGuidePreview` maintenu sur la configuration fluide (`enableStashBuffer: true`, `stashInitialSize: 512`, `liveBufferLatencyChasing: false`).

## Revenir en arrière (Rollback)

### Option A — Revenir à l'état GitHub d'avant "V2 Update - EPG Preview" (`108c514`)
```powershell
cd D:\GitHub\IPTV-PROXY
git fetch origin
git checkout -B main origin/backup/pre-v2-update-epg-preview
git push origin main --force-with-lease
go build -o iptv-proxy-v2.02.exe .
```

### Option B — Revenir au snapshot local `backup-2026-12-18-V2-Update-EPG-Preview`
```powershell
cd D:\GitHub\IPTV-PROXY
git checkout -B main backup-2026-12-18-V2-Update-EPG-Preview
go build -o iptv-proxy-v2.02.exe .
```

---

# UI/UX, Performance & Responsive Updates ("CSS, Main and Core updates")

## 1. Résumé des modifications

### Architecture & Performance (Core)
- **Découpage modulaire de l'interface** :
  - `pkg/server/web/admin.html` allégé (~524 Ko → ~93 Ko HTML).
  - Extraction des styles dans `pkg/server/web/admin.css`.
  - Extraction du JavaScript dans `pkg/server/web/admin.js`.
- **Serveur Go (`pkg/server/admin.go`)** :
  - Ajout de la route `/admin/assets/:file` servant les fichiers statiques embarqués (`//go:embed web/*`) avec `Cache-Control: public, max-age=86400`.
  - Cache-busting automatique via `?v=__ASSET_V__` basé sur `serverStartTime`.
- **Chargement parallèle & Lazy Rendering (`admin.js`)** :
  - `init()` exécute les appels initiaux en parallèle (`Promise.allSettled`) au lieu d'enchaîner 6 `await` séquentiels.
  - Rendu paresseux des onglets `Live TV`, `Movies`, `Series`, `EPG Sources`, `EPG Match Review` et `Custom Music` uniquement lors de leur ouverture, tout en conservant `saveFilters()` sûr même pour les onglets non encore ouverts.
  - Chargement différé (`defer`) de `mpegts.js`, `hls.js` et `admin.js`.
  - Debounce (150 ms) sur `filterList()`.
  - `content-visibility: auto` sur `.category-group-section` et `.category-subgroup-section`, `touch-action: manipulation` sur les contrôles interactifs, et transitions CSS ciblées.

### Responsive Mobile (Samsung S23 Ultra / `<= 768px`)
- **Navigation** : Grille 4×2 avec icônes, labels texte (`.tab-title`) et badges visibles.
- **Modales & Barre sticky** : `overscroll-behavior: contain` et `env(safe-area-inset-bottom)`.
- **Live TV** : Division en 4 sous-onglets (`Categories`, `EPG Sources`, `Match & TV Guide`, `Custom Music`) via `switchLiveSubTab()`.
- **EPG Sources (`#epgSourcesTable`)** : Masquage du `<colgroup>` et affichage en cartes empilées pleine largeur sur mobile.
- **Movies & Series** : Suppression du bouton `EXPORT` dupliqué (`#btnExportMissingEPG`), alignement des boutons `Grouped View` / `Expand All` / `Collapse All`, passage de `.group-pills-bar` en affichage multi-lignes vertical (`flex-wrap: wrap`), et en-têtes de groupes sur 2 lignes propres.
- **Streams** : Vue cartes `.mobile-only` ajoutée pour les chaînes multiplexées.
- **Users** : Correction du débordement de titre et grille d'édition `1fr` sous `480px`.
- **VPN** : Pipeline 3 nœuds orienté verticalement sur mobile.
- **Logs** : Hauteur terminal adaptée (`46vh`–`60vh`) et ajout du toggle **Wrap**.

---

## 2. Revenir en arrière (Rollback)

### Option A — Revenir à l'état GitHub d'avant la mise à jour
Une branche de sauvegarde `backup/pre-css-main-core-updates` a été créée sur GitHub (commit `21fef2a`) avant le push :

```powershell
cd D:\GitHub\IPTV-PROXY
git fetch origin
git checkout -B main origin/backup/pre-css-main-core-updates
git push origin main --force-with-lease
go build -o iptv-proxy.exe .
```

### Option B — Restaurer le backup local PC
Une archive ZIP contenant la version `"CSS, Main and Core updates"` a été enregistrée à côté du dépôt :
- `D:\GitHub\IPTV-PROXY_backup_CSS-Main-Core-updates.zip`
