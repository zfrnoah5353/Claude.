//go:build !windows

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

func hideCmd(c *exec.Cmd) {}

func videosDir() string {
	if v := os.Getenv("LUMEN_VIDEOS"); v != "" {
		return v
	}
	h, _ := os.UserHomeDir()
	return filepath.Join(h, "Videos")
}

func fileBusy(p string) bool { return false }

func ffmpegCandidates() []string { return nil }

func wingetRoots() []string { return nil }

// recycle: on other systems (tests) the file is moved to a "corbeille" folder.
func recycle(p string) error {
	dir := os.Getenv("LUMEN_TRASH")
	if dir == "" {
		dir = filepath.Join(os.TempDir(), "lumen-corbeille")
	}
	_ = os.MkdirAll(dir, 0o755)
	return os.Rename(p, filepath.Join(dir, time.Now().Format("150405.000000-")+filepath.Base(p)))
}
