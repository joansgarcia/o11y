#!/bin/sh
# Checks what bin/o11y serves at GET /: the web UI or its placeholder.
set -eu

case "${1:-}" in
embedded)
	page='<div id="app">'
	version='with the web UI embedded'
	;;
placeholder)
	page='The web UI is not included in this build'
	version='without the web UI'
	;;
*)
	echo "usage: $0 embedded|placeholder" >&2
	exit 2
	;;
esac

binary=$(cd "$(dirname "$0")/.." && pwd)/bin/o11y
address=127.0.0.1:8097

"$binary" --version | grep -F "$version"

tmp=$(mktemp -d)
"$binary" serve --http="$address" --dir="$tmp" &
server=$!
cleanup() {
	kill "$server" 2>/dev/null || true
	wait "$server" 2>/dev/null || true
	rm -rf "$tmp"
}
trap cleanup EXIT

curl -fsS --retry 20 --retry-connrefused --retry-delay 1 "http://$address/api/health"
echo
curl -fsS "http://$address/" | grep -F "$page"
