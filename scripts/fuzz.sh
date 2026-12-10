#!/usr/bin/env bash
# Runs every fuzz target (func Fuzz…) of every package of the plugin, one after the other,
# each for FUZZTIME (default 30s). New parsers bring their fuzz target in the same pull
# request (AGENTS.md of Runnel); this script finds them without a change to the Makefile.
set -euo pipefail

cd "$(dirname "$0")/.."
fuzztime=${FUZZTIME:-30s}
found=0
for pkg in $(go list ./...); do
	for target in $(go test -list '^Fuzz' "$pkg" | grep '^Fuzz' || true); do
		found=1
		echo "== $pkg $target ($fuzztime)"
		go test -run '^$' -fuzz "^${target}\$" -fuzztime "$fuzztime" "$pkg"
	done
done
if [[ $found -eq 0 ]]; then
	echo "no fuzz targets yet"
fi
