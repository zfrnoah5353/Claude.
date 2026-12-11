package main

// Mode jeu : pendant une partie, l'interface (WebView2, ~120 Mo) se ferme complètement.
// Il ne reste qu'un petit gardien sans fenêtre (~10 Mo) qui continue de compter le temps de jeu,
// puis rouvre Lumen quand le jeu se ferme. Lancer Lumen.exe pendant la partie reprend la main.

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime/debug"
	"strconv"
	"sync/atomic"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

const veilleArg = "--veille"

func veilleFiles(dataDir string) (pidFile, stopFile string) {
	return filepath.Join(dataDir, "veille.pid"), filepath.Join(dataDir, "veille.stop")
}

// stopVeille asks a running watcher to hand the running games back, and waits for it.
func stopVeille(dataDir string) {
	pidFile, stopFile := veilleFiles(dataDir)
	st, err := os.Stat(pidFile)
	if err != nil {
		return
	}
	if time.Since(st.ModTime()) > 8*time.Second { // left behind by a crash
		_ = os.Remove(pidFile)
		return
	}
	_ = os.WriteFile(stopFile, nil, 0o644)
	for i := 0; i < 80 && exists(pidFile); i++ {
		time.Sleep(100 * time.Millisecond)
	}
	_ = os.Remove(stopFile)
}

// runVeille is the whole life of the light watcher process.
func runVeille(a *App) {
	debug.SetGCPercent(20)
	debug.SetMemoryLimit(24 << 20)
	pidFile, stopFile := veilleFiles(a.dataDir)
	_ = os.Remove(stopFile)
	_ = os.WriteFile(pidFile, []byte(strconv.Itoa(os.Getpid())), 0o644)
	defer os.Remove(pidFile)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	a.rescan()
	a.scanOnce.Do(func() { close(a.scanned) })
	go a.trk.loop(ctx)
	go a.clips.loop(ctx)

	start := time.Now()
	seen := false
	var idleSince, trimmed time.Time
	tick := time.NewTicker(time.Second)
	defer tick.Stop()
	for now := range tick.C {
		_ = os.Chtimes(pidFile, now, now) // heartbeat
		if exists(stopFile) {             // the interface was opened: give it the running games
			_ = os.Remove(stopFile)
			a.clips.stopCurrent()
			a.trk.handoff()
			return
		}
		playing := a.trk.playing()
		switch {
		case playing:
			seen, idleSince = true, time.Time{}
		case idleSince.IsZero():
			idleSince = now
		}
		done := seen && !playing && now.Sub(idleSince) > 8*time.Second
		if done || (!seen && now.Sub(start) > 3*time.Minute) {
			a.clips.stopCurrent()
			a.trk.stop()
			a.store.Save()
			if seen && a.store.Settings().ReopenAfterGame {
				if exe, err := os.Executable(); err == nil {
					_ = exec.Command(exe, "--after-game").Start()
				}
			}
			return
		}
		if now.Sub(trimmed) > 30*time.Second {
			trimmed = now
			debug.FreeOSMemory()
			trimProcessTree(a.selfPID)
		}
	}
}

var handedOff atomic.Bool

// EnterGameMode closes the interface and leaves the light watcher running.
func (a *App) EnterGameMode() bool {
	if a.ctx == nil || !a.trk.playing() || handedOff.Swap(true) {
		return false
	}
	exe, err := os.Executable()
	if err != nil {
		handedOff.Store(false)
		return false
	}
	a.clips.stopCurrent()
	a.trk.handoff()
	a.store.freeze(true)
	cmd := exec.Command(exe, veilleArg)
	hideCmd(cmd)
	if err := cmd.Start(); err != nil { // could not start the watcher: keep tracking here
		a.store.freeze(false)
		handedOff.Store(false)
		a.trk = newTracker(a)
		go a.trk.loop(a.ctx)
		return false
	}
	runtime.EventsEmit(a.ctx, "gamemode", true)
	go func() {
		time.Sleep(1600 * time.Millisecond) // let the "mode jeu" animation play
		runtime.Quit(a.ctx)
	}()
	return true
}

// waitThenGameMode switches to the watcher once the launched game is really running.
func (a *App) waitThenGameMode() {
	for i := 0; i < 45; i++ {
		time.Sleep(2 * time.Second)
		if handedOff.Load() {
			return
		}
		a.trk.poke()
		if a.trk.playing() {
			time.Sleep(3 * time.Second)
			s := a.store.Settings()
			if s.GameMode {
				a.EnterGameMode()
			}
			return
		}
	}
}
