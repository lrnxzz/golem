#!/usr/bin/env bash
# Checks every module: the linter and the formatter with the configuration in .golangci.yml, a go.mod that
# is tidy, and generated packets that are what the generator writes.
set -euo pipefail

cd "$(dirname "$0")/.."

mapfile -t modules < <(scripts/modules.sh)
packages=("${modules[@]/#/./}")
packages=("${packages[@]/%//...}")

golangci-lint run "${packages[@]}"

for module in "${modules[@]}"; do
	(cd "$module" && go mod tidy -diff)
done

go generate "${packages[@]}"
git diff --exit-code -- '*_gen.go'
