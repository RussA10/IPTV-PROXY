# Login Control Center

Documentation des changements apportés à l'authentification de l'interface d'administration (**IPTV Manager v2.03**) via une page de connexion dédiée, animée et responsive, sans aucun impact sur les utilisateurs IPTV / TiviMate.

## Objectifs & Analyse

1. **Isolation complète des flux IPTV / TiviMate** :
   - Les routes clientes Xtream Codes et M3U (`/get.php`, `/player_api.php`, `/xmltv.php`, `/live/...`, `/movie/...`, `/series/...`, `/healthz`) sont montées dans [`pkg/server/routes.go`](pkg/server/routes.go) et continuent d'authentifier les abonnés via `userManager` (`users.json`).
   - La nouvelle authentification par session ne s'applique **qu'au groupe `/admin`** dans [`pkg/server/admin.go`](pkg/server/admin.go).
2. **Accès administrateur unique (sans création de compte)** :
   - Seul le couple **User / Password** administrateur dédié (`c.getAdminCredentials()`, stocké dans `data/admin_auth.json` ou issu de la configuration admin du serveur) est autorisé à ouvrir `/admin`.
   - Les comptes clients TiviMate présents dans `users.json` ne peuvent plus accéder au panneau de configuration.
   - Aucun formulaire d'inscription ni de création de compte n'est exposé.
3. **Expérience mobile & desktop** :
   - Page responsive pensée pour une utilisation fréquente sur cellulaire (`100dvh`, `safe-area-inset`, police `16px` dans les champs pour éviter le zoom forcé sur iOS, navigation clavier `Suivant` → `Aller`).
   - Logo 3D multi-couches 100 % vectoriel (SVG), police `Poppins`, carte *glassmorphism*, bascule afficher/masquer le mot de passe, indicateur `Caps Lock` et bouton **Log off** dans l'en-tête du Control Center.

## Fichiers ajoutés ou modifiés

| Fichier | Rôle |
|---|---|
| [`pkg/server/web/login.html`](pkg/server/web/login.html) | Page de connexion HTML/CSS/JS autonome (logo 3D SVG, animations, responsive mobile/desktop). |
| [`pkg/server/web/login-bg.jpg`](pkg/server/web/login-bg.jpg) | Arrière-plan cinéma & vagues néon embarqué via `//go:embed web/*`. |
| [`pkg/server/admin.go`](pkg/server/admin.go) | Gestion des sessions en mémoire (`iptv_admin_session`, cookie `HttpOnly`, `SameSite=Lax`, TTL 7 jours), routes publiques `GET /admin/login`, `POST /admin/login`, `POST /admin/logout`, `GET /admin/login-bg.jpg` et middleware de protection `/admin`. |
| [`pkg/server/web/admin.html`](pkg/server/web/admin.html) | Mise à jour du badge de version (`v2.03`) et ajout du bouton **Log off** (`#headerLogoutBtn`) dans la barre d'actions en haut à droite. |

## Fonctionnement technique des routes `/admin` et `/login` (compatible Reverse Proxy VPS)

- **`GET /admin/login` (et alias `/login`)** : affiche `login.html` (ou redirige automatiquement vers `/admin/` ou `/` si une session valide existe déjà). Les chemins d'assets (`login-bg.jpg`), de soumission (`window.location.pathname`) et de déconnexion sont relatifs pour fonctionner aussi bien en accès direct (`/admin/login`) que derrière un reverse proxy Nginx/Traefik sur VPS qui expose `/admin/` à la racine (`/login`).
- **`POST /admin/login` (et alias `/login`)** : appelle `c.verifyAdminLogin(username, password)` :
  1. Vérifie d'abord les identifiants admin dédiés (`data/admin.json`, `ADMIN_USER` / `ADMIN_PASSWORD`, ou `USER` / `PASSWORD`).
  2. **Tant qu'aucun fichier `data/admin.json` dédié n'a été enregistré**, accepte également les comptes actifs de `users.json` (et le fallback `admin`) afin de ne jamais bloquer l'accès existant lors de la mise à jour sur le VPS. Dès qu'un identifiant admin unique est sauvegardé dans l'interface (`Save Admin Credentials` → crée `data/admin.json`), seul cet identifiant admin unique peut ouvrir le Control Center.
  3. Génère un jeton aléatoire de 32 octets (`crypto/rand`) valide 7 jours et dépose le cookie `iptv_admin_session` (`HttpOnly`, `SameSite=Lax`, `Path=/`).
- **`POST /admin/logout` (et alias `/logout`)** : révoque le jeton côté serveur et efface le cookie `iptv_admin_session`.
- **Middleware `/admin`** :
  1. Vérifie le cookie `iptv_admin_session`.
  2. Garde un fallback HTTP Basic Auth **uniquement** pour les identifiants admin dédiés (pratique pour d'éventuels scripts/API).
  3. Redirige les navigateurs non connectés vers `/admin/login` (`302 Found`), ou renvoie `401 Unauthorized` en JSON sur `/admin/api/...` sans popup navigateur.

## Recompiler et relancer (PowerShell)

```powershell
Get-Process -Name "iptv-proxy*" -ErrorAction SilentlyContinue | Stop-Process -Force; go build -o iptv-proxy-v2.03-fast.exe .; .\iptv-proxy-v2.03-fast.exe
```

## Comment revenir en arrière (Rollback)

### Option 1 : Via Git / GitHub (recommandé)

Deux points de restauration Git sont disponibles :
- **`Login-Control-Center`** : état complet incluant le Login Control Center.
- **`Golden-Relaxe`** : état juste avant l'ajout du Login Control Center (retour à l'authentification précédente tout en conservant le guide TV Golden Relax).

Pour annuler uniquement le commit du Login Control Center :

```powershell
git -c safe.directory=D:/GitHub/IPTV-PROXY revert HEAD
```

Ou pour restaurer les fichiers à l'état du tag précédent (`Golden-Relaxe`) :

```powershell
git -c safe.directory=D:/GitHub/IPTV-PROXY checkout Golden-Relaxe -- pkg/server/admin.go pkg/server/web/admin.html
Remove-Item pkg\server\web\login.html, pkg\server\web\login-bg.jpg -ErrorAction SilentlyContinue
```

Puis recompiler avec la commande PowerShell ci-dessus.

### Option 2 : Via le backup local PC

L'archive locale de cette version est enregistrée dans :
`backups\2026-12-22-Login-Control-Center.zip`

(Et l'archive de l'étape précédente reste disponible dans `backups\2026-12-22-Golden-Relaxe.zip`.)
