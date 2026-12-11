package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// The interface hands a running game to the light watcher: the session keeps its start time,
// and a frozen store no longer writes the data file.
func TestHandoffResume(t *testing.T) {
	dir := t.TempDir()
	ui := &App{dataDir: dir, store: newStore(dir)}
	ui.trk = newTracker(ui)
	start := time.Now().Unix() - 600
	ui.trk.active["steam:1"] = &activeGame{start: start, pids: []uint32{42}}
	ui.trk.handoff()
	ui.store.freeze(true)
	ui.store.Update(func(d *Data) { d.Favorites["x"] = true }) // must not reach the disk

	w := &App{dataDir: dir, store: newStore(dir)}
	if w.store.D.Favorites["x"] {
		t.Fatal("frozen store wrote the data file")
	}
	w.trk = newTracker(w)
	w.trk.resume()
	ag, ok := w.trk.active["steam:1"]
	if !ok || ag.start != start || ag.resumed == 0 {
		t.Fatalf("game not resumed: %+v", ag)
	}
	if len(w.store.D.Handoff) != 0 {
		t.Fatal("handoff not cleared")
	}
	if !w.trk.playing() {
		t.Fatal("watcher should see the game as playing")
	}
}

func TestStopVeilleStale(t *testing.T) {
	dir := t.TempDir()
	pid, _ := veilleFiles(dir)
	_ = os.WriteFile(pid, []byte("1"), 0o644)
	old := time.Now().Add(-time.Minute)
	_ = os.Chtimes(pid, old, old)
	stopVeille(dir)
	if _, err := os.Stat(filepath.Join(dir, "veille.pid")); err == nil {
		t.Fatal("stale pid file kept")
	}
}
