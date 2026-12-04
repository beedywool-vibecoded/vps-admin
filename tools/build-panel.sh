#!/usr/bin/env bash
# Builds the web panel into internal/web/dist, the folder the Go embed reads (internal/web/web.go).
#
# The panel is not in this repo: it is vps-admin-client's web app (one app, two builds) built in its
# panel mode. web/panel.pin names the version: a tag of the public repository and the commit it
# points to. The source is downloaded by commit (codeload tarball: public, no git, no token), so a
# moved tag can't change what a release embeds.
#
#   tools/build-panel.sh                          build the pinned version
#   tools/build-panel.sh --local ../vps-admin-client
#                                                 build from a local checkout (development)
#   tools/build-panel.sh --pin v0.3.0             pin another tag (reads its commit), then build it
#
# Needs Node 24 and npm (the kit, @beedywool/kit, comes from its GitHub release tarball).
set -euo pipefail

root=$(cd "$(dirname "$0")/.." && pwd)
pin="$root/web/panel.pin"
out="$root/internal/web/dist"

field() { sed -n "s/^$1=//p" "$pin" | head -n1; }
repo=$(field repo)

if [ "${1:-}" = "--pin" ]; then
    tag=${2:?usage: tools/build-panel.sh --pin <tag>}
    refs=$(git ls-remote "https://github.com/$repo.git" "refs/tags/$tag" "refs/tags/$tag^{}")
    # An annotated tag lists its own object, then the commit (^{}): the commit wins.
    commit=$(printf '%s\n' "$refs" | awk '/\^\{\}$/ { print $1; found = 1 } END { if (!found) exit 1 }' ||
        printf '%s\n' "$refs" | awk 'NR == 1 { print $1 }')
    [ -n "$commit" ] || { echo "No tag $tag in $repo." >&2; exit 1; }
    sed -i -e "s/^tag=.*/tag=$tag/" -e "s/^commit=.*/commit=$commit/" "$pin"
    echo "Pinned $repo $tag ($commit)."
    shift 2
fi

if [ "${1:-}" = "--local" ]; then
    src=$(cd "${2:?usage: tools/build-panel.sh --local <vps-admin-client checkout>}" && pwd)
    echo "Building the panel from the local checkout $src."
    cd "$src/web"
    [ -d node_modules ] || npm ci
else
    tag=$(field tag)
    commit=$(field commit)
    [[ "$commit" =~ ^[0-9a-f]{40}$ ]] || { echo "web/panel.pin: commit must be a full SHA." >&2; exit 1; }
    tmp=$(mktemp -d)
    trap 'rm -rf "$tmp"' EXIT
    echo "Building the panel from $repo $tag ($commit)."
    curl -fsSL --retry 3 "https://codeload.github.com/$repo/tar.gz/$commit" | tar -xz -C "$tmp" --strip-components=1
    cd "$tmp/web"
    npm ci --no-audit --no-fund
fi

npm run build:panel -- --outDir "$out" --emptyOutDir
# git keeps the folder (and go:embed finds it) through this empty file
touch "$out/.gitkeep"
echo "Panel built into internal/web/dist."
