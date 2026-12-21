#!/usr/bin/env bash
# Builds the frontend assets into a release commit for the Go module and tags it.
# The main branch stays source-only; the tag points to a child commit that adds
# backend/public/build, which Go module downloads need.
#   infrastructure/scripts/release-module.sh 1.4.0
set -euo pipefail

if [ "$#" -ne 1 ]; then
	echo "usage: $0 <version>   (for example: 1.4.0)" >&2
	exit 2
fi

version="${1#v}"
if [[ ! "$version" =~ ^[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.-]+)?$ ]]; then
	echo "invalid version: $1 (expected X.Y.Z or X.Y.Z-prerelease)" >&2
	exit 2
fi

tag="backend/v${version}"
root="$(git rev-parse --show-toplevel)"
cd "$root"

if [ -n "$(git status --porcelain)" ]; then
	echo "the working tree is not clean; commit or stash changes first" >&2
	exit 1
fi

if git rev-parse -q --verify "refs/tags/${tag}" >/dev/null; then
	echo "tag ${tag} already exists" >&2
	exit 1
fi

if ! command -v npm >/dev/null; then
	echo "npm is required to build the admin assets" >&2
	exit 1
fi

tmp="$(mktemp -d)"
worktree="${tmp}/worktree"
cleanup() {
	if [ -d "$worktree" ]; then
		git -C "$root" worktree remove --force "$worktree" >/dev/null 2>&1 || true
	fi
	rm -rf "$tmp"
}
trap cleanup EXIT

git worktree add --detach "$worktree" HEAD >/dev/null

(
	cd "$worktree/backend"
	npm ci
	npm run build
)

if [ ! -f "$worktree/backend/public/build/manifest.json" ]; then
	echo "the build did not produce public/build/manifest.json" >&2
	exit 1
fi
if ! find "$worktree/backend/public/build/assets" -type f | grep -q .; then
	echo "the build did not produce any frontend assets" >&2
	exit 1
fi

git -C "$worktree" add -f backend/public/build
git -C "$worktree" commit -m "chore(backend): built assets for ${tag}"
commit="$(git -C "$worktree" rev-parse HEAD)"

if ! git -C "$worktree" ls-tree -r --name-only "$commit" -- backend/public/build/manifest.json | grep -q .; then
	echo "the release commit is missing backend/public/build/manifest.json" >&2
	exit 1
fi

git -C "$worktree" tag -a "$tag" -m "Root CMS backend ${tag}"

echo "created tag ${tag} at ${commit}"
echo "push it with: git push origin ${tag}"
