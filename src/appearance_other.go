//go:build !windows

package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

func appearanceReparse(os.FileInfo) bool { return false }
func systemAppearance() string           { return "" } // No stable host signal on this platform.
func matchingFontPaths(family string, weight int) []string {
	// A fixed local fontconfig utility is optional. It does not contact the
	// network and only resolves the chosen font family, never scans user data.
	if _, e := os.Stat("/usr/bin/fc-match"); e != nil {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	b, e := exec.CommandContext(ctx, "/usr/bin/fc-match", "--format", "%{file}\\n", family).Output()
	if e != nil || len(b) > 4096 {
		return nil
	}
	p := strings.TrimSpace(string(b))
	if !filepath.IsAbs(p) {
		return nil
	}
	return []string{p}
}
