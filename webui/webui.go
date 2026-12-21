// SPDX-FileCopyrightText: 2026 Daniel J. Lauk <djlauk@users.noreply.github.com>
// SPDX-License-Identifier: GPL-3.0-or-later

// Package webui embeds the production build of the web view.
//
// The build (dist/) is created by `go tool task build` (or
// `npm --prefix web run build`) and is not committed: build the frontend
// before building or testing the Go code.
package webui

import (
	"embed"
	"io/fs"
)

//go:embed dist
var dist embed.FS

// FS returns the built web view, with dist/ as root.
func FS() fs.FS {
	sub, err := fs.Sub(dist, "dist")
	if err != nil {
		panic(err) // "dist" is a valid constant path; cannot fail.
	}
	return sub
}
