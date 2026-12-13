<div align="center">

<img src=".github/assets/banner-light.svg#gh-light-mode-only" alt="VPS Admin | Panel, déploiements et assistant pour tes serveurs Linux" width="100%">
<img src=".github/assets/banner-dark.svg#gh-dark-mode-only" alt="VPS Admin | Panel, déploiements et assistant pour tes serveurs Linux" width="100%">

<br>
<br>

<a href="https://go.dev"><img src="https://img.shields.io/badge/Go-4F378B?style=for-the-badge&logo=go&logoColor=D0BCFF" alt="Go"></a>
<a href="https://vuejs.org"><img src="https://img.shields.io/badge/Vue_3-4F378B?style=for-the-badge&logo=vuedotjs&logoColor=D0BCFF" alt="Vue 3"></a>
<a href="https://m3.material.io"><img src="https://img.shields.io/badge/Material_You-4F378B?style=for-the-badge&logo=materialdesign&logoColor=D0BCFF" alt="Material You"></a>
<a href="https://www.sqlite.org"><img src="https://img.shields.io/badge/SQLite-4F378B?style=for-the-badge&logo=sqlite&logoColor=D0BCFF" alt="SQLite"></a>
<a href="https://www.docker.com"><img src="https://img.shields.io/badge/Docker-4F378B?style=for-the-badge&logo=docker&logoColor=D0BCFF" alt="Docker"></a>
<a href="https://caddyserver.com"><img src="https://img.shields.io/badge/Caddy-4F378B?style=for-the-badge&logo=caddy&logoColor=D0BCFF" alt="Caddy"></a>

<img src="https://img.shields.io/badge/Linux-amd64_%2F_arm64-4A4458?style=flat-square&logo=linux&logoColor=white" alt="Linux amd64 / arm64">
<img src="https://img.shields.io/badge/client-PWA_multi--serveurs-633B48?style=flat-square&logo=pwa&logoColor=white" alt="Client PWA multi-serveurs">
<img src="https://img.shields.io/badge/connexion-passkey-4F378B?style=flat-square" alt="Passkey">
<img src="https://img.shields.io/badge/releases-sign%C3%A9es_ed25519-4A4458?style=flat-square" alt="Releases signées ed25519">
<img src="https://img.shields.io/badge/tests-34_fichiers_Go-0cce6b?style=flat-square" alt="Tests">
<img src="https://img.shields.io/badge/binaire-1_fichier_statique-633B48?style=flat-square" alt="Un seul binaire">

<br>
<br>

<b>
<a href="#preview">Aperçu</a> ·
<a href="#features">Fonctionnalités</a> ·
<a href="#install">Installation</a> ·
<a href="#security">Sécurité</a> ·
<a href="#stack">Stack</a> ·
<a href="#dev">Développement</a>
</b>

</div>

<br>

> **VPS Admin** est un panel d'administration à installer sur n'importe quel VPS Linux.
> Il tient en **un seul binaire Go** qui embarque le panel web Material 3, et un **client PWA**
> ([vps-admin-client](https://github.com/beedywool-vibecoded/vps-admin-client)) gère plusieurs serveurs depuis le téléphone. On y suit le serveur en direct, on déploie ses repos GitHub dans Docker en un clic,
> et un assistant IA, local ou en ligne, enquête sur les pannes. **Chaque modification attend ton approbation.**

<br>

<a name="preview"></a>
<img src=".github/assets/section-preview-light.svg#gh-light-mode-only" alt="01 | Aperçu" width="100%">
<img src=".github/assets/section-preview-dark.svg#gh-dark-mode-only" alt="01 | Aperçu" width="100%">

<table>
<tr>
<th>Vue d'ensemble</th>
<th>Material You, couleur Teal en thème clair</th>
</tr>
<tr>
<td><img src=".github/assets/screens/overview-dark.webp" alt="Vue d'ensemble : CPU, mémoire, disque, conteneurs, graphique d'utilisation"></td>
<td><img src=".github/assets/screens/overview-light.webp" alt="La même vue en thème clair avec une couleur de base teal"></td>
</tr>
<tr>
<th>Assistant : une action attend l'approbation</th>
<th>App déployée depuis GitHub</th>
</tr>
<tr>
<td><img src=".github/assets/screens/assistant.webp" alt="Chat avec Claude, outils en lecture, carte d'approbation et action bloquée"></td>
<td><img src=".github/assets/screens/app-detail.webp" alt="Déploiements, retour arrière et log de build en direct"></td>
</tr>
<tr>
<th>Nouvelle app : type de build détecté</th>
<th>Audit de sécurité</th>
</tr>
<tr>
<td><img src=".github/assets/screens/new-app.webp" alt="Choix du repo, détection automatique, variables d'environnement"></td>
<td><img src=".github/assets/screens/security.webp" alt="Score, contrôles SSH, réseau et mises à jour, ports ouverts"></td>
</tr>
</table>

<div align="center">
<img src=".github/assets/screens/pair.webp" alt="Appairage d'un navigateur par code" width="62%">
<img src=".github/assets/screens/m-overview.webp" alt="Le panel sur mobile" width="25%">
<br>
<sub>Appairage par code, puis passkey · Le panel sur téléphone</sub>
</div>

<br>

<a name="features"></a>
<img src=".github/assets/section-features-light.svg#gh-light-mode-only" alt="02 | Fonctionnalités" width="100%">
<img src=".github/assets/section-features-dark.svg#gh-dark-mode-only" alt="02 | Fonctionnalités" width="100%">

<table>
<tr>
<td width="33%" valign="top">

### Le serveur en direct

CPU, mémoire, disques, réseau et charge toutes les 5 secondes, historique sur **1 h et 24 h**.
Services systemd et conteneurs Docker groupés par projet compose : démarrer, arrêter,
redémarrer, **logs en direct**. Arrêter SSH ou le panel lui-même est refusé.

</td>
<td width="33%" valign="top">

### Déploiements GitHub

Une **GitHub App** se crée en un clic, en lecture seule sur les repos choisis. Dockerfile,
Compose, Node ou site statique : le type est **détecté tout seul**, commandes d'install,
de build et de démarrage personnalisables. Chaque push redéploie **sans coupure**, avec un
retour arrière instantané et un domaine HTTPS via Caddy. Variables d'environnement
chiffrées, passées à l'app ou **écrites dans un fichier `.env`** dont on choisit le chemin
(certains compose n'acceptent que ça). Un dossier compose déjà en place
se lie aussi à son repo : même mise à jour au push, bouton **Vérifier** et **Mettre à jour**,
et ses scripts s'affichent à côté de ses conteneurs.

</td>
<td width="33%" valign="top">

### Assistant IA

Trois fournisseurs au choix, réglables dans le panel : **Ollama** en local (gratuit, rien
ne sort du serveur), **Gemini** avec la clé gratuite d'AI Studio, ou **Claude Code** avec
ton abonnement Pro/Max (le CLI installé sur le serveur, ses outils natifs coupés ; aucune
clé API payante). L'assistant examine la machine avec les outils du panel et propose des
corrections. Les lectures passent seules, **chaque modification attend ton accord**, et
certaines actions sont bloquées quoi qu'il arrive.

</td>
</tr>
<tr>
<td valign="top">

### Audit de sécurité

Port SSH, mots de passe, root, pare-feu, **ufw et nftables qui se superposent**,
fail2ban, mises à jour en attente, LLMNR, ports ouverts et ports Docker qui
**contournent ufw**. Chaque point vient avec sa correction.

</td>
<td valign="top">

### Plusieurs serveurs

Le **client PWA** ([vps-admin-client](https://github.com/beedywool-vibecoded/vps-admin-client))
passe d'un serveur à l'autre depuis la barre du haut, avec un jeton par serveur gardé sur le
téléphone. Sur le web, chaque panel est celui du serveur qui l'héberge, avec sa propre passkey
liée à son domaine.

</td>
<td valign="top">

### Mises à jour automatiques

Un tag sur GitHub suffit : les binaires sont **signés en ed25519**. Les agents installent
la nouvelle version tout seuls, et reviennent à l'ancienne si elle ne démarre pas.

</td>
</tr>
</table>

<br>

<a name="install"></a>
<img src=".github/assets/section-install-light.svg#gh-light-mode-only" alt="03 | Installation" width="100%">
<img src=".github/assets/section-install-dark.svg#gh-dark-mode-only" alt="03 | Installation" width="100%">

Sur le serveur, en root, avec un nom de domaine qui pointe dessus :

```sh
curl -fsSL https://github.com/beedywool/vps-admin/releases/latest/download/install.sh \
  | sudo bash -s -- --domain admin.example.com
```

Repo **privé** : ajoute `--token <jeton>`, un jeton GitHub _fine-grained_ en lecture seule sur « Contents » de ce repo. Il reste dans la config pour que les mises à jour continuent.

| Étape | Ce que fait l'installeur                                                                                                                                                    |
| ----- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| 1     | Télécharge le binaire (amd64 ou arm64), vérifie la **signature ed25519** puis le checksum                                                                                   |
| 2     | Crée l'utilisateur système `vps-admin` (groupes `docker`, `systemd-journal`, `adm`)                                                                                         |
| 3     | Écrit la liste blanche sudo avec les vrais chemins des commandes                                                                                                            |
| 4     | Installe le service systemd et le script de retour arrière                                                                                                                  |
| 5     | Configure le reverse proxy trouvé : Caddy (domaine et dossier des apps) ou nginx (site dédié et certificat Let's Encrypt via certbot, proposé à l'installation s'il manque) |
| 6     | Affiche un **code d'appairage**                                                                                                                                             |

**Panel privé.** Si Tailscale tourne, l'installeur propose de servir le panel **uniquement sur le tailnet** (`--tailscale`, ou `--public` pour ne pas être questionné) : `tailscale serve` le publie sur `https://machine.tailnet.ts.net` avec un certificat du tailnet (active « HTTPS » dans la console Tailscale), et le domaine public ne reçoit plus que les webhooks GitHub. Pour WireGuard ou une IP de bureau : `--allow 10.8.0.0/24,…`, le reste reçoit un 403 (webhooks et renouvellement des certificats restent ouverts). Autres options : `--proxy caddy|nginx|none`, `--email`, `--no-tls`.

**Client PWA.** Rien à configurer : comme l'ancienne app Android, le [client multi-serveurs](https://github.com/beedywool-vibecoded/vps-admin-client) s'appaire avec le code de `sudo vps-admin pair`, où qu'il soit hébergé. L'agent accepte ses requêtes d'une autre origine seulement avec un jeton d'appareil (et pour l'appairage), jamais avec le cookie du panel.

**Launcher.** Pour afficher le panel dans le [Launcher](https://github.com/beedywool-vibecoded/launcher) et suivre son thème : `--launcher https://launcher.example.com` (`--launcher none` le retire, ou `launcher_origin` dans la config, ou la variable `LAUNCHER_ORIGIN`). Sans lui, le panel refuse toujours d'être affiché dans un cadre. La session du panel étant en `SameSite=Strict`, le Launcher doit être sur le même site (par exemple `launcher.example.com` et `admin.example.com`).

Ouvre ensuite le domaine, tape le code, crée ta passkey. Pour le client PWA ou un autre navigateur : `sudo vps-admin pair`. Relancer l'installeur répare ou met à jour sans toucher aux données.

<br>

<a name="security"></a>
<img src=".github/assets/section-security-light.svg#gh-light-mode-only" alt="04 | Sécurité" width="100%">
<img src=".github/assets/section-security-dark.svg#gh-dark-mode-only" alt="04 | Sécurité" width="100%">

<table>
<tr>
<td width="50%" valign="top">

**Accès**

- **Code d'appairage** généré par root : à usage unique, 10 minutes, seul le dernier compte, essais limités.
- **Web** : passkey obligatoire, cookie `__Host-` `SameSite=Strict`, en-tête anti-CSRF.
- **Jetons d'API** (Réglages, pour Beacon et d'autres apps) : préfixe `vpt_`, seule l'empreinte SHA-256 est gardée, révocables. Deux droits seulement : lire l'état (serveur, apps, conteneurs : noms et états) et redémarrer **une** app ou **un** conteneur choisi à la création. Jamais de suppression, de déploiement, de mise à jour, ni de variables, secrets ou journaux ; toutes les autres routes les refusent. Limités (30 lectures par minute, 6 redémarrages par heure), chaque redémarrage est dans le journal d'activité.
- **Client PWA** : jeton par appareil, gardé sur le téléphone derrière le verrouillage de l'app, révocable ; les autres origines ne peuvent appeler l'API qu'avec un jeton d'appareil, jamais avec le cookie du panel.
- **Journal d'audit** de chaque connexion et de chaque action, avec l'appareil et l'IP.

</td>
<td width="50%" valign="top">

**Serveur**

- L'agent écoute sur `127.0.0.1`, le TLS est assuré par Caddy ou par nginx avec certbot.
- Utilisateur dédié, root seulement pour les commandes de `/etc/sudoers.d/vps-admin`.
- Variables d'environnement, clé GitHub App et clés des fournisseurs d'IA **chiffrées** (AES-GCM).
- L'assistant ne peut jamais supprimer de volumes, toucher à SSH ou au pare-feu, lire des clés, ni éteindre le serveur.
- Ce qui affiche des secrets (fichiers `.env`, `docker inspect`, environnement des services) ou contacte une autre machine que le serveur et son réseau local (curl, ping, dig) attend aussi ton accord.
- Les commandes lancées sans ton accord tournent sous `vps-admin-agent`, un compte sans sudo ni docker qui ne lit ni les données ni la configuration du panneau (relance l'installeur pour le créer).

</td>
</tr>
</table>

> L'accès Docker reste équivalent à root, comme pour tout outil d'administration Docker.

<br>

<a name="stack"></a>
<img src=".github/assets/section-stack-light.svg#gh-light-mode-only" alt="05 | Stack" width="100%">
<img src=".github/assets/section-stack-dark.svg#gh-dark-mode-only" alt="05 | Stack" width="100%">

<table>
<tr>
<th align="left">Dossier</th>
<th align="left">Contenu</th>
</tr>
<tr><td><code>cmd/vps-admin</code></td><td>Point d'entrée : <code>serve</code>, <code>pair</code>, <code>version</code>.</td></tr>
<tr><td><code>internal/api</code></td><td>Routes HTTP, flux SSE, en-têtes de sécurité, panel embarqué.</td></tr>
<tr><td><code>internal/auth</code></td><td>Appairage, jetons, sessions, passkeys (go-webauthn).</td></tr>
<tr><td><code>internal/system</code></td><td>Métriques lues dans <code>/proc</code>, services systemd, audit de sécurité.</td></tr>
<tr><td><code>internal/docker</code></td><td>Client minimal de l'API Docker par le socket.</td></tr>
<tr><td><code>internal/deploy</code></td><td>Build et lancement des apps, contrôle HTTP, bascule Caddy, retour arrière.</td></tr>
<tr><td><code>internal/github</code></td><td>GitHub App (manifest), jetons d'installation, webhooks signés.</td></tr>
<tr><td><code>internal/assistant</code></td><td>Boucle de conversation, adaptateur OpenAI-compatible (Gemini, Ollama), pont MCP pour le CLI Claude Code, outils, politique d'approbation.</td></tr>
<tr><td><code>internal/alerts</code></td><td>Surveillance des conteneurs et des disques, webhook d'alerte (réglé dans le panel et le client).</td></tr>
<tr><td><code>internal/update</code></td><td>Releases signées, installation.</td></tr>
<tr><td><code>internal/store</code></td><td>SQLite en pur Go (binaire statique), historique append-only.</td></tr>
<tr><td><code>web/panel.pin</code></td><td>Version du panel embarqué : le panel est l'app web de <a href="https://github.com/beedywool-vibecoded/vps-admin-client">vps-admin-client</a> (une app, deux builds), construite en mode panel par <code>tools/build-panel.sh</code>.</td></tr>
<tr><td><code>deploy/</code></td><td>Installeur, unité systemd, <code>preflight.sh</code> (retour arrière).</td></tr>
</table>

<br>

<a name="dev"></a>
<img src=".github/assets/section-dev-light.svg#gh-light-mode-only" alt="06 | Développement" width="100%">
<img src=".github/assets/section-dev-dark.svg#gh-dark-mode-only" alt="06 | Développement" width="100%">

```sh
tools/build-panel.sh                            # le panel épinglé, compilé dans internal/web/dist
go test ./...
go run ./cmd/vps-admin serve -config dev.json   # 127.0.0.1:7171 par défaut
go run ./cmd/vps-admin pair -config dev.json
```

<details>
<summary><b>Le panel web</b></summary>

<br>

Le panel n'est plus dans ce repo : c'est l'app web de [vps-admin-client](https://github.com/beedywool-vibecoded/vps-admin-client),
la même que le client téléphone, construite en **mode panel** (un seul serveur, sa propre origine, cookie de session et
passkey). Une page se change là-bas, une seule fois pour les deux.

- `web/panel.pin` épingle la version : un tag du repo public et son commit. `tools/build-panel.sh` télécharge
  ce commit (archive codeload, sans git ni jeton), lance `npm ci` et `npm run build:panel`, et écrit le résultat
  dans `internal/web/dist`, que le binaire embarque. Il faut Node 24.
- Monter de version : taguer vps-admin-client (`vX.Y.Z`), puis `tools/build-panel.sh --pin vX.Y.Z` ici et committer
  `web/panel.pin`. La CI construit le panel épinglé ; la release l'embarque.
- Développer le panel avec un clone local : `tools/build-panel.sh --local ../vps-admin-client`, puis `go build`.
  Ou `npm run dev:panel` dans `vps-admin-client/web`, qui envoie `/api` à l'agent lancé sur :7171.

</details>

<details>
<summary><b>Tests d'intégration</b></summary>

<br>

- `VPSADMIN_DOCKER_TEST=1 go test ./internal/deploy -run Docker` : déploiement réel sur le Docker local, bascule, version cassée refusée, retour arrière, suppression.
- L'installeur et le retour arrière se testent dans un conteneur Debian avec systemd (`deploy/install.sh --binary`).
- `VPS_ADMIN_GITHUB_API` et `VPS_ADMIN_ANTHROPIC_URL` pointent l'agent vers de faux serveurs pour les tests de bout en bout.
- `VPS_ADMIN_OLLAMA_TEST=1 go test ./internal/assistant -run OllamaLive` interroge un vrai Ollama local, avec `qwen3:1.7b` par défaut (`VPS_ADMIN_OLLAMA_MODEL` pour en changer).
- `VPS_ADMIN_CLAUDE_TEST=1 go test ./internal/assistant -run ClaudeCodeLive` lance le vrai binaire `claude` contre un faux serveur Anthropic : il vérifie la vérification du jeton à l'enregistrement (un jeton révoqué est refusé, un jeton valide est gardé), le pont MCP, l'exécution d'un outil de lecture, l'approbation et le refus d'une modification, sans abonnement.

</details>

<details>
<summary><b>Publier une version</b></summary>

<br>

Pousser un tag `vX.Y.Z` lance le workflow `release` :

1. il construit le panel épinglé (`tools/build-panel.sh`), puis compile les binaires ;
2. il signe `SHA256SUMS` avec le secret `RELEASE_SIGNING_KEY` ;
3. il publie la release : un binaire par architecture, `install.sh` et
   `vps-admin-deploy.tar.gz` (les scripts du service en une seule archive, pour garder la
   liste des fichiers courte).

Pour un fork, génère ta propre paire de clés :

```sh
go run ./tools/release-sign -keygen
```

Les visuels de ce README se régénèrent avec `python3 tools/readme-assets.py <dossier de captures>`.

</details>

<br>

<img src=".github/assets/footer-light.svg#gh-light-mode-only" alt="beedywool.com" width="100%">
<img src=".github/assets/footer-dark.svg#gh-dark-mode-only" alt="beedywool.com" width="100%">
