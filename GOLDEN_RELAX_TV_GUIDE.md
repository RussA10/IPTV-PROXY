# Golden Relax TV Guide

Documentation des changements apportés à la génération automatique du guide TV (EPG / XMLTV) pour la section **`4 GOLDEN RELAX`** (70 chaînes).

## Résumé des changements

- **Fichier modifié** : [`pkg/server/epg_enricher.go`](pkg/server/epg_enricher.go)
- **Fonctions ajoutées** :
  - `formatGoldenRelaxTitle(raw string) string` : nettoie le texte après le tiret (`-`, `–`, `—`) et le convertit en **format Titre** (première lettre de chaque mot en majuscule), tout en conservant certains sigles en majuscules (`4K`, `8K`, `2K`, `3D`, `HD`, `UHD`, `FHD`, `HDR`, `TV`, `VR`, `ASMR`, `USA`, `UK`, `EU`).
  - `ParseGoldenRelaxFromChannelName(channelName string, now time.Time) []EPGProgram` : détecte les chaînes commençant par `RX -` / `RX –` / `RX —` ou `4 GOLDEN -` (insensible à la casse) et génère **42 blocs de 4 heures** (soit **7 jours** à venir, alignés sur `00h / 04h / 08h / 12h / 16h / 20h UTC`).
- **Points d'intégration** (fallback après `ParseLiveEventFromChannelName`) :
  - `LookupProgrammes`
  - `LookupProgrammesFromSource`
  - `lookupProgramsForTargetLocked` (utilisé par `EnrichXMLTV`)
- **Portée** : actif dans le guide TV de l'interface admin, l'API Xtream (`player_api`) et le flux XMLTV.

## Exemples de titres générés

| Nom de la chaîne | Titre dans le guide TV |
|---|---|
| `RX – RELAX INSPIRATIONAL MOTIVATIONAL 4K` | `Relax Inspirational Motivational 4K` |
| `RX – RELAX VIETNAM 4K` | `Relax Vietnam 4K` |
| `RX – RELAX EUROPE TOWNS 4K` | `Relax Europe Towns 4K` |
| `4 GOLDEN - <titre>` | `<Titre formaté>` |

## Paramètres actuels

- **Durée d'un bloc** : `4` heures (`blockHours = 4`)
- **Horizon** : `7` jours (`totalBlocks = (7 * 24) / blockHours` = `42` blocs)
- **SourceName** : `"4 Golden Relax (Auto)"`

## Recompiler et relancer (PowerShell)

```powershell
Get-Process -Name "iptv-proxy*" -ErrorAction SilentlyContinue | Stop-Process -Force; go build -o iptv-proxy-v2.03-fast.exe .; .\iptv-proxy-v2.03-fast.exe
```

## Comment revenir en arrière (Rollback)

### Option 1 : Via Git / GitHub (recommandé)

```powershell
git checkout -- pkg/server/epg_enricher.go
# ou pour revenir à l'état exact avant ce commit :
git revert HEAD
```

Le backup GitHub est disponible via le tag/branche **`Golden-Relaxe`** (voir `git tag -l` / `git branch -a`).

### Option 2 : Via le backup local PC

Une archive de sauvegarde est créée dans `backups\2026-12-22-Golden-Relaxe.zip`.
Pour restaurer uniquement `epg_enricher.go`, extrais le fichier depuis l'archive vers `pkg\server\epg_enricher.go`, puis recompile avec la commande PowerShell ci-dessus.
