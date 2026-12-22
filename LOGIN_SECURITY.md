# Login Security

Documentation de l'analyse et des correctifs de sécurité, de gestion de session, de compatibilité Reverse Proxy (VPS) et d'intégration du Favicon pour les pages **Login** et **Admin** d'**IPTV Manager v2.03**.

## Analyse & Problèmes résolus

1. **Conflit de cookies multi-chemins (RFC 6265) et boucle de reconnexion** :
   - Lorsqu'un ancien cookie `iptv_admin_session` (`Path=/admin`) coexistait dans le navigateur avec un nouveau cookie (`Path=/`), le navigateur envoyait le cookie au chemin le plus long (`/admin`) **en premier**. `ctx.Cookie(...)` ne lisant que la première entrée, le jeton expiré masquait le jeton valide.
   - **Solution** :
     - Passage au cookie dédié **`iptv_admin_sid`** (`HttpOnly`, `SameSite=Lax`, `Path=/`, TTL 7 jours).
     - Nettoyage automatique des anciens cookies (`iptv_admin_session` sur `/` et `/admin`) dès la connexion et lors du **Log off**.
     - Validation itérative de **tous** les cookies reçus (`getValidAdminSessionFromRequest`) afin qu'un cookie obsolète ne puisse jamais bloquer une session active.

2. **Redirection `302` interceptée par GZIP (page avec lien `Found`)** :
   - `gzipMiddleware()` enveloppait le groupe `/admin` *avant* le middleware d'authentification et compressait les réponses `3xx`, ce qui empêchait la redirection automatique et affichait un lien HTML `Found`.
   - **Solution** :
     - Exclusion explicite des codes `3xx` (`300..399`) dans [`pkg/server/gzip.go`](pkg/server/gzip.go).
     - Exécution du middleware d'authentification **avant** `gzipMiddleware()` dans [`pkg/server/admin.go`](pkg/server/admin.go).

3. **Authentification administrateur résiliente & isolation TiviMate** :
   - Décodage JSON direct (avec limite 16 Ko) et support formulaire dans `POST /admin/login` et `POST /login`.
   - Comparaison du nom d'utilisateur insensible à la casse (`Admin` / `admin`, etc.) et vérification du mot de passe en temps constant (`subtle.ConstantTimeCompare`).
   - Support direct de `ADMIN_USER` / `ADMIN_PASSWORD` (évite la collision avec la variable système Linux `$USER=root`).
   - **Protection anti-lockout** : tant qu'aucun fichier `data/admin.json` dédié n'a été enregistré, les comptes actifs de `users.json` restent acceptés sur le login pour ne pas bloquer l'accès initial sur PC ou VPS. Dès qu'un compte admin unique est sauvegardé dans l'interface (**Users → Save Admin Credentials** → crée `data/admin.json`), **seul** cet identifiant unique peut ouvrir le Control Center.
   - Les routes clientes TiviMate / Xtream (`/get.php`, `/player_api.php`, `/xmltv.php`, `/live/...`, `/movie/...`, `/series/...`) restent 100 % indépendantes.

4. **Favicon & Icône Mobile (Login + Admin)** :
   - Génération et intégration de `favicon.ico` (multi-taille `32×32` + `64×64` détouré), `favicon-32.png`, `favicon-64.png` et `apple-touch-icon.png` (`180×180` pour iOS / Android).
   - Routes publiques servies avant authentification sur `/...` et `/admin/...` pour fonctionner en local comme derrière un reverse proxy VPS.

## Fichiers ajoutés ou modifiés

| Fichier | Rôle |
|---|---|
| [`pkg/server/admin.go`](pkg/server/admin.go) | Cookie `iptv_admin_sid`, lecture multi-cookies, purge des cookies obsolètes, `verifyAdminLogin`, ordre des middlewares et routes publiques du favicon + `/login`. |
| [`pkg/server/gzip.go`](pkg/server/gzip.go) | Exclusion des redirections HTTP `3xx` de la compression GZIP. |
| [`pkg/server/admin_login_test.go`](pkg/server/admin_login_test.go) | Tests automatisés de bout en bout (redirection `302` avec `Accept-Encoding: gzip`, priorité de cookies obsolètes, fallback `users.json` puis verrouillage exclusif `admin.json`). |
| [`pkg/server/web/login.html`](pkg/server/web/login.html) | Liens `<link rel="icon">` / `apple-touch-icon` et chemins relatifs compatibles `/admin/login` et `/login`. |
| [`pkg/server/web/admin.html`](pkg/server/web/admin.html) | Liens `<link rel="icon">` / `apple-touch-icon` et bouton **Log off** compatible reverse proxy. |
| `pkg/server/web/favicon.ico`, `favicon-32.png`, `favicon-64.png`, `apple-touch-icon.png` | Icônes d'onglet navigateur et d'écran d'accueil mobile embarquées dans le binaire. |

## Recompiler et relancer en local (PowerShell)

```powershell
Get-Process -Name "iptv-proxy*" -ErrorAction SilentlyContinue | Stop-Process -Force; go build -o iptv-proxy-v2.03-fast.exe .; .\iptv-proxy-v2.03-fast.exe
```

## Comment revenir en arrière (Rollback)

### Option 1 : Via Git / GitHub (recommandé)

Branches et tags de sauvegarde disponibles :
- **`backup/2026-12-22-pre-Login-Security`** (et **`backup/2026-12-22-pre-Login-Security-pc`**) : état juste avant ce lot *Login Security*.
- **`backup/2026-12-22-pre-Login-Control-Center`** (ou tag **`Golden-Relaxe`**) : état avant toute l'interface de connexion (retour à l'ancien système Basic Auth).
- Tag **`Login-Security`** : version complète validée avec Login Security + Favicon.

Pour annuler uniquement le dernier commit *Login Security* :

```powershell
git -c safe.directory=D:/GitHub/IPTV-PROXY revert HEAD
```

Ou pour revenir complètement avant le Login Control Center (état `Golden-Relaxe`) :

```powershell
git -c safe.directory=D:/GitHub/IPTV-PROXY reset --hard Golden-Relaxe
```

### Option 2 : Via les backups locaux sur le PC (`backups\`)

- `backups\2026-12-22-Login-Security.zip` : archive complète des sources avec *Login Security* + *Favicon*.
- `backups\2026-12-22-pre-Login-Security.zip` : archive complète des sources juste avant *Login Security*.
- `backups\2026-12-22-pre-Login-Control-Center.zip` : archive complète des sources avant le Login Control Center.
