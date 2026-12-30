#!/usr/bin/env sh
# Builds the frontend and the Go server into ./server, then the Next.js wrapper into ./.amplify.
# The server is static (no cgo), so it has no SQLite: this environment uses Postgres only.
set -eu

here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../.." && pwd)
out="$here/server"

go_version=$(sed -n 's/^go //p' "$root/go.mod")
if ! command -v go >/dev/null 2>&1; then
    case "$(uname -m)" in
        aarch64 | arm64) host=arm64 ;;
        *) host=amd64 ;;
    esac
    curl -fsSL "https://go.dev/dl/go${go_version}.linux-${host}.tar.gz" | tar -xz -C /tmp
    PATH="/tmp/go/bin:$PATH"
fi
export GOTOOLCHAIN=auto

rm -rf "$out"
mkdir -p "$out/bin"

(cd "$root" && npm ci && npm run build)
cp -r "$root/dist" "$out/public"
cp -r "$root/conf" "$root/templates" "$out/"

# Both architectures: the build machine may not match the one that runs the code.
version=$(sed -n 's/.*"version": *"\([^"]*\)".*/\1/p' "$root/package.json" | head -n 1)
commit=$(git -C "$root" rev-parse --short=7 HEAD 2>/dev/null || echo unknown)
for arch in amd64 arm64; do
    (cd "$root" && CGO_ENABLED=0 GOOS=linux GOARCH="$arch" go build -trimpath \
        -ldflags "-w -s -X main.Version=$version -X main.CommitHash=$commit -X main.BuildUnixTime=$(date +%s)" \
        -o "$out/bin/ezbookkeeping-$arch" ezbookkeeping.go)
done

cd "$here"
if [ "${1:-}" != "--server-only" ]; then
    npx @aws-amplifygen3/adapter-nextjs build
fi
