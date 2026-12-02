#!/usr/bin/env bash
# Runs the tests of every module with the race detector and writes one coverage profile for all of them.
set -euo pipefail

cd "$(dirname "$0")/.."

mapfile -t modules < <(scripts/modules.sh)
packages=("${modules[@]/#/./}")
packages=("${packages[@]/%//...}")

profile="${COVERAGE_PROFILE:-coverage.out}"

go test -race -count=1 -timeout=15m -covermode=atomic -coverpkg="$(IFS=,; echo "${packages[*]}")" \
	-coverprofile="$profile" "${packages[@]}"
