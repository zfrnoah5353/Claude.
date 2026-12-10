//go:build !windows

package main

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
)

// Non-Windows builds exist only so the code can be compiled and tested on
// other systems; the launcher itself targets Windows.

const platformName = "other"

func scanAll() scanResult {
	var r scanResult
	if dir := os.Getenv("LUMEN_DEMO_DIR"); dir != "" {
		entries, _ := os.ReadDir(dir)
		for _, e := range entries {
			if e.IsDir() {
				r.Games = append(r.Games, Game{ID: "custom:" + e.Name(), Name: e.Name(), Source: "custom", InstallDir: filepath.Join(dir, e.Name())})
			}
		}
	}
	r.Sources = []SourceInfo{{ID: "steam", Name: "Steam"}}
	return r
}

func launchGame(g Game) error {
	if g.Exe != "" {
		return exec.Command(g.Exe).Start()
	}
	return errors.New("non pris en charge sur ce système")
}

func openPath(p string) error                      { return exec.Command("xdg-open", p).Start() }
func revealFile(p string) error                    { return openPath(filepath.Dir(p)) }
func snapshotProcs() []procInfo                    { return nil }
func procPath(pid uint32) string                   { return "" }
func processTreeMemory(root uint32) (uint64, int)  { return 0, 1 }
func trimProcessTree(root uint32) int64            { return 0 }
func trimAll(exclude map[uint32]bool) int64        { return 0 }
func systemMemory() (uint64, uint64, uint32)       { return 0, 0, 0 }
func setProcPriority(pid uint32, cls string) error { return nil }
func setTreePriority(root uint32, cls string)      {}
func activePowerScheme() string                    { return "" }
func setPowerScheme(guid string) error             { return nil }
func setAutostart(on bool) error                   { return nil }

const highPerfScheme = ""

func captureRoots(steam string) []captureRoot {
	home, _ := os.UserHomeDir()
	return []captureRoot{{Label: "Images", Dir: filepath.Join(home, "Pictures")}}
}

func captureScreen() ([]byte, error) { return nil, errors.New("non pris en charge") }
