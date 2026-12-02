#!/usr/bin/env bash
# Prints the folder of every Go module in the repository, one per line. The modules build against each
# other's folders through a go.work, which this keeps with every module it finds.
set -euo pipefail

cd "$(dirname "$0")/.."

if [[ ! -f go.work ]]; then
	go work init
fi

go work use -r .

go list -m -f '{{.Dir}}' | sed "s|^$PWD/||" | sort
