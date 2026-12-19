#!/bin/sh
set -eu

root=$(cd "$(dirname "$0")/.." && pwd)
compose="$root/compose.yaml"

export COMPOSE_PROJECT_NAME=o11y-smoke

if docker volume inspect o11y_data >/dev/null 2>&1; then
	echo "a volume o11y_data exists; remove it or run this elsewhere" >&2
	exit 1
fi

tmp=$(mktemp -d)
cleanup() {
	docker compose -f "$compose" down --volumes --remove-orphans >/dev/null 2>&1 || true
	rm -rf "$tmp"
}
trap cleanup EXIT

step() { printf '\n==> %s\n' "$*"; }

step "build the image"
arch=$(docker version --format '{{.Server.Arch}}')
(cd "$root/core" && CGO_ENABLED=0 GOOS=linux GOARCH="$arch" go build -trimpath -o "$tmp/linux/$arch/o11y" .)
image=$(docker compose -f "$compose" config --images)
docker build --quiet --target release --file "$root/Dockerfile" --tag "$image" "$tmp" >/dev/null

step "healthy and answering on 127.0.0.1:8090"
docker compose -f "$compose" up -d --wait --wait-timeout 120
curl -fsS http://127.0.0.1:8090/api/health
echo
docker compose -f "$compose" down

step "create an Admin from the command line"
printf '%s\n' smoke-test-password |
	docker compose -f "$compose" run --rm -T o11y admin create smoke@example.com --password-stdin --dir=/data

step "ok"
