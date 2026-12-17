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
