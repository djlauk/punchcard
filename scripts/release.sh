#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 Daniel J. Lauk <djlauk@users.noreply.github.com>
# SPDX-License-Identifier: GPL-3.0-or-later

# Prepares a release locally: runs the checks, regenerates CHANGELOG.md,
# commits it as "chore(release): X.Y.Z" and tags that commit as vX.Y.Z.
# The program takes its version from the tag. It does not push; pushing
# the tag publishes the release.
# Same steps as scripts/release.ps1; keep the two in sync.
#
# Usage: scripts/release.sh X.Y.Z   (suggestion: git cliff --bumped-version)
# Needs: git, go, Node.js with npm, git-cliff.

set -euo pipefail

die() { echo "release: $*" >&2; exit 1; }

[ $# -eq 1 ] || die "usage: $0 X.Y.Z (suggested next version: git cliff --bumped-version)"
version=${1#v}
[[ $version =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]] || die "version must look like 1.2.0 (got '$version')"
tag="v$version"

cd "$(git rev-parse --show-toplevel)"

[ "$(git branch --show-current)" = master ] || die "releases are made from master"
[ -z "$(git status --porcelain)" ] || die "working tree is not clean"
[ -z "$(git tag --list "$tag")" ] || die "tag $tag already exists"
command -v git-cliff >/dev/null || die "git-cliff not found (https://git-cliff.org/docs/installation)"

# Make sure the release passes the checks before it gets a tag.
go tool task check
go run golang.org/x/vuln/cmd/govulncheck@latest ./...

# The changelog files the unreleased commits under the new tag, which
# does not exist yet; that is what breaks the chicken-and-egg loop.
git cliff --tag "$tag" --output CHANGELOG.md

git add CHANGELOG.md
git commit -m "chore(release): $version"
git tag -a "$tag" -m "chore(release): $version"

cat <<EOF

Tagged $tag. Review with: git show $tag
Publish with:             git push origin master $tag
Undo (before pushing):    git tag -d $tag && git reset --hard HEAD~1
EOF
