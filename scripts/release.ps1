# SPDX-FileCopyrightText: 2026 Daniel J. Lauk <djlauk@users.noreply.github.com>
# SPDX-License-Identifier: GPL-3.0-or-later

# Prepares a release locally: runs the checks, regenerates CHANGELOG.md,
# commits it as "chore(release): X.Y.Z" and tags that commit as vX.Y.Z.
# The program takes its version from the tag. It does not push; pushing
# the tag publishes the release.
# Same steps as scripts/release.sh; keep the two in sync.
#
# Usage: pwsh scripts/release.ps1 X.Y.Z   (suggestion: git cliff --bumped-version)
# Needs: git, go, Node.js with npm, git-cliff (winget install git-cliff).

param(
    [Parameter(Mandatory)][string]$Version
)

$ErrorActionPreference = 'Stop'
$PSNativeCommandUseErrorActionPreference = $true

$Version = $Version -replace '^v', ''
if ($Version -notmatch '^\d+\.\d+\.\d+$') {
    throw "Version must look like 1.2.0 (got '$Version')."
}
$tag = "v$Version"

$root = git rev-parse --show-toplevel
Push-Location $root
try {
    if ((git branch --show-current) -ne 'master') { throw 'Releases are made from master.' }
    if (git status --porcelain) { throw 'Working tree is not clean.' }
    if (git tag --list $tag) { throw "Tag $tag already exists." }
    if (-not (Get-Command git-cliff -ErrorAction SilentlyContinue)) {
        throw 'git-cliff not found (winget install git-cliff).'
    }

    # Make sure the release passes the checks before it gets a tag.
    go tool task check
    go run golang.org/x/vuln/cmd/govulncheck@latest ./...

    # The changelog files the unreleased commits under the new tag, which
    # does not exist yet; that is what breaks the chicken-and-egg loop.
    git cliff --tag $tag --output CHANGELOG.md

    git add CHANGELOG.md
    git commit -m "chore(release): $Version"
    git tag -a $tag -m "chore(release): $Version"

    Write-Host ""
    Write-Host "Tagged $tag. Review with: git show $tag"
    Write-Host "Publish with:             git push origin master $tag"
    Write-Host "Undo (before pushing):    git tag -d $tag; git reset --hard HEAD~1"
}
finally {
    Pop-Location
}
