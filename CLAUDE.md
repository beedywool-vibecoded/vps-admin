# VPS Admin

A Go agent (`cmd/vps-admin`, `internal/`) installed on Linux servers: API, metrics, Docker, deploys
from GitHub, assistant, backups, signed self-updates. It embeds its web panel and serves it on its
own origin. The README (French) describes the features, install and security model.

## The web panel lives in vps-admin-client

The panel is **not** in this repo. It is the web app of
[vps-admin-client](https://github.com/beedywool-vibecoded/vps-admin-client) (public), which builds
in two modes from the same pages: the phone client (several servers, device tokens) and this panel
(one server, cookie session + `X-VPS-Admin` CSRF header, sign-in with a pairing code then a
passkey). **Change a page there**, never here; its CLAUDE.md says where the modes differ.

- `web/panel.pin`: the pinned version, a tag of vps-admin-client and its commit.
- `tools/build-panel.sh`: downloads that commit (codeload tarball: no git, no token), `npm ci`,
  `npm run build:panel`, output into `internal/web/dist` (what `internal/web/web.go` embeds with
  `//go:embed all:dist`; `.gitkeep` keeps the folder). Needs Node 24.
- Bump: tag vps-admin-client `vX.Y.Z`, then `tools/build-panel.sh --pin vX.Y.Z` here and commit
  `web/panel.pin`.
- Local development: `tools/build-panel.sh --local ../vps-admin-client`, then `go build`; or
  `npm run dev:panel` in `vps-admin-client/web` (Vite proxies `/api` to an agent on :7171).
- CI (`ci.yml`, job `panel`) and the release (`release.yml`) both run `tools/build-panel.sh`.

The Go side doesn't change for the panel: the embed path, CSP and security headers
(`internal/api/server.go`), auth and sessions (`internal/auth`), release signing and the
auto-update flow stay as they are. The panel's API calls are same-origin with the session cookie;
the client's are cross-origin with a bearer token (`clientCORS`).

## Never

- **Never create a tag or a GitHub release, and never run the release workflow.** A `v*.*.*` tag
  publishes a signed release, and every installed agent with auto-update installs it within hours.
  Releases are the owner's call. Pushing commits to `main` only runs CI.
- Contact the owner's servers, ssh anywhere, or use a real token.
- Run `deploy/install.sh`, or anything as root or with sudo, on this machine.
- Touch the untracked `app/` folder: it belongs to the owner.
- Put a Co-Authored-By or "Generated with" line in a commit (CI rejects it). No em dashes (CI too).

## Running an agent locally

Use a dev config in a temp folder, never the defaults (`/var/lib/vps-admin`):

```json
{
    "listen": "127.0.0.1:7171",
    "public_url": "http://localhost:7171",
    "data_dir": "/tmp/vpsa-dev/data",
    "docker_socket": "/tmp/vpsa-dev/no-docker.sock",
    "caddy_sites_dir": "/tmp/vpsa-dev/caddy",
    "nginx_sites_dir": "/tmp/vpsa-dev/nginx",
    "scripts_dir": "/tmp/vpsa-dev/scripts",
    "update": { "auto": false }
}
```

`go run ./cmd/vps-admin serve -config dev.json`, then `go run ./cmd/vps-admin pair -config dev.json`
for a code. `http://localhost:7171` is a secure origin, so passkeys work (Playwright's virtual
authenticator can sign in). Only look: no restarts, deploys, updates, firewall, scripts, containers
or users from the panel.

## Checks

```sh
gofmt -l .        # empty
go vet ./...
go test ./...
tools/build-panel.sh && go build ./cmd/vps-admin
```

Heavy commands (the panel build, `go build`) one at a time, under
`systemd-run --user --scope -p MemoryMax=3G`.
