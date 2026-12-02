#!/usr/bin/env bash
# Prepares a release of every module at one version, the next patch, minor or major after the last vX.Y.Z
# tag, and prints it. Each module comes to require the others at that version, in a commit that carries a
# tag for each module and one for the repository. Pushing the commit and the tags is left to the caller.
set -euo pipefail

cd "$(dirname "$0")/.."

bump="${1:-}"

last="$(git tag --list 'v[0-9]*' --sort=-version:refname | head -n 1)"
IFS=. read -r major minor patch <<< "${last#v}"

case "$bump" in
	major) version="v$((major + 1)).0.0" ;;
	minor) version="v$((major + 0)).$((minor + 1)).0" ;;
	patch) version="v$((major + 0)).$((minor + 0)).$((patch + 1))" ;;
	*)
		echo "Usage: scripts/release.sh patch|minor|major" >&2
		exit 1
		;;
esac

if [[ -n "$(git status --porcelain)" ]]; then
	echo "Commit or discard what changed before releasing $version" >&2
	exit 1
fi

mapfile -t modules < <(scripts/modules.sh)

paths=()
for module in "${modules[@]}"; do
	paths+=("$(cd "$module" && GOWORK=off go list -m)")
done

# A module is fetched without the replace that points it at a folder, so what it requires of the others
# has to be the version they are released at.
for module in "${modules[@]}"; do
	for path in "${paths[@]}"; do
		if grep --quiet --extended-regexp "^(require)?[[:space:]]+$path v" "$module/go.mod"; then
			(cd "$module" && go mod edit -require="$path@$version")
		fi
	done
done

git commit --quiet --all --message "chore: release $version"

for module in "${modules[@]}"; do
	git tag --annotate --message "$module $version" "$module/$version"
done
git tag --annotate --message "$version" "$version"

echo "$version"
