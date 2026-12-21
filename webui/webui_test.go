// SPDX-FileCopyrightText: 2026 Daniel J. Lauk <djlauk@users.noreply.github.com>
// SPDX-License-Identifier: GPL-3.0-or-later

package webui

import (
	"io/fs"
	"strings"
	"testing"
)

func TestFSContainsTheBuild(t *testing.T) {
	index, err := fs.ReadFile(FS(), "index.html")
	if err != nil {
		t.Fatalf("index.html missing: build the frontend first (go tool task build): %v", err)
	}
	if !strings.Contains(string(index), "<title>punchcard</title>") {
		t.Errorf("index.html is not the punchcard web view:\n%s", index)
	}
	assets, err := fs.ReadDir(FS(), "assets")
	if err != nil || len(assets) == 0 {
		t.Errorf("expected built assets, got %v, %v", assets, err)
	}
}
