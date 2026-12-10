#!/bin/sh
# Smoke test of the two Compose recipes in examples/compose/, against an image
# built from the working tree. CI runs it on every change to them or to the
# Dockerfile; run it locally with: scripts/smoke_test.sh
#
# It tags the local build with the image that the recipes name, so Compose uses
# it instead of pulling, and it needs ports 80, 443 and 8090 free. It refuses to
# run while a volume o11y_data exists, since it deletes that volume at the end.
set -eu

root=$(cd "$(dirname "$0")/.." && pwd)
alone="$root/examples/compose/compose.yaml"
caddy="$root/examples/compose/caddy/compose.yaml"
email=smoke@example.com
password=smoke-test-password

# Caddy issues localhost a certificate from its own CA, so curl takes -k.
export DOMAIN=localhost
export COMPOSE_PROJECT_NAME=o11y-smoke

if docker volume inspect o11y_data >/dev/null 2>&1; then
	echo "a volume o11y_data exists; remove it or run this elsewhere" >&2
	exit 1
fi

tmp=$(mktemp -d)
cleanup() {
	docker compose -f "$caddy" down --volumes --remove-orphans >/dev/null 2>&1 || true
	docker compose -f "$alone" down --volumes --remove-orphans >/dev/null 2>&1 || true
	rm -rf "$tmp"
}
trap cleanup EXIT

step() { printf '\n==> %s\n' "$*"; }

step "build the image"
arch=$(docker version --format '{{.Server.Arch}}')
(cd "$root" && CGO_ENABLED=0 GOOS=linux GOARCH="$arch" go build -trimpath -o "$tmp/linux/$arch/o11y" .)
image=$(docker compose -f "$alone" config --images)
if [ "$image" != "$(docker compose -f "$caddy" config --images | grep -v '^caddy')" ]; then
	echo "the two recipes name different o11y images" >&2
	exit 1
fi
docker build --quiet --target release --file "$root/Dockerfile" --tag "$image" "$tmp" >/dev/null

step "o11y alone: healthy and answering on 127.0.0.1:8090"
docker compose -f "$alone" up -d --wait --wait-timeout 120
curl -fsS http://127.0.0.1:8090/api/health
echo
docker compose -f "$alone" down

step "create an Admin from the command line"
printf '%s\n' "$password" |
	docker compose -f "$alone" run --rm -T o11y admin create "$email" --password-stdin --dir=/data

step "o11y with Caddy: health over HTTPS"
docker compose -f "$caddy" up -d --wait --wait-timeout 120
curl -fsSk --retry 10 --retry-all-errors --retry-delay 1 https://localhost/api/health
echo

step "o11y with Caddy: HTTP redirects to HTTPS"
curl -sS -o /dev/null -w '%{http_code} %{redirect_url}\n' http://localhost/api/health |
	grep -E '^30[178] https://localhost/api/health$'

step "o11y with Caddy: the session cookie is Secure, so o11y trusts Caddy"
curl -fsSk -o /dev/null -D "$tmp/headers" -c "$tmp/cookies" \
	-H 'Origin: https://localhost' -H 'Content-Type: application/json' \
	-d "{\"email\":\"$email\",\"password\":\"$password\"}" \
	https://localhost/api/login
grep -iq '^set-cookie:.*; Secure' "$tmp/headers"

step "o11y with Caddy: a Realtime stream arrives unbuffered"
# The stream never ends, so curl times out (exit 28) after reading its ready
# message; a buffering proxy would deliver nothing in that time.
curl -sSk -N -b "$tmp/cookies" --max-time 3 https://localhost/api/realtime >"$tmp/stream" || [ $? -eq 28 ]
cat "$tmp/stream"
grep -q '^event: ready$' "$tmp/stream"

step "ok"
