package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"time"
)

// Guided tour used to produce screenshots on a test machine.
// Only active when the LUMEN_TOUR environment variable is set.

func (a *App) TourMode() bool { return os.Getenv("LUMEN_TOUR") != "" && !afterGame() }

// afterGame: this window was reopened by the game-mode watcher after the game closed.
func afterGame() bool {
	for _, a := range os.Args[1:] {
		if a == "--after-game" {
			return true
		}
	}
	return false
}

func tourDir() string {
	d := os.Getenv("LUMEN_TOUR_DIR")
	if d == "" {
		d = filepath.Join(os.TempDir(), "lumen-tour")
	}
	_ = os.MkdirAll(d, 0o755)
	return d
}

func (a *App) TourShot(name string) string {
	if !a.TourMode() {
		return "off"
	}
	b, err := captureScreen()
	if err != nil {
		a.TourLog("capture " + name + ": " + err.Error())
		return err.Error()
	}
	_ = os.WriteFile(filepath.Join(tourDir(), name+".png"), b, 0o644)
	return ""
}

func (a *App) TourLog(text string) {
	if !a.TourMode() {
		return
	}
	f, err := os.OpenFile(filepath.Join(tourDir(), "tour.log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return
	}
	defer f.Close()
	_, _ = f.WriteString(time.Now().Format("15:04:05 ") + text + "\n")
}

func (a *App) TourDone() {
	if !a.TourMode() {
		return
	}
	// The app stays open, idle on the home page, so the test machine can measure it.
	_ = os.WriteFile(filepath.Join(tourDir(), "done.txt"), []byte("ok"), 0o644)
	go a.tourGameMode()
}

// tourGameMode tests the game mode on the test machine: when the workflow drops "gamemode.go",
// a fake game (a copy of ping.exe named like a demo game) runs ~80 s and Lumen hands over to the watcher.
func (a *App) tourGameMode() {
	trigger := filepath.Join(tourDir(), "gamemode.go")
	for i := 0; i < 900 && !exists(trigger); i++ {
		time.Sleep(time.Second)
	}
	if !exists(trigger) {
		return
	}
	src := filepath.Join(os.Getenv("SystemRoot"), "System32", "PING.EXE")
	dst := filepath.Join(os.TempDir(), "lumen-demo-367520.exe")
	b, err := os.ReadFile(src)
	if err != nil || os.WriteFile(dst, b, 0o755) != nil {
		a.TourLog("jeu factice impossible")
		return
	}
	cmd := exec.Command(dst, "-n", "80", "127.0.0.1")
	hideCmd(cmd)
	if err := cmd.Start(); err != nil {
		a.TourLog("jeu factice: " + err.Error())
		return
	}
	a.TourLog("jeu factice lancé (Hollow Knight)")
	a.store.Update(func(d *Data) { d.LastLaunch["steam:367520"] = time.Now().Unix() })
	a.waitThenGameMode()
	a.TourLog("mode jeu: " + strconv.FormatBool(handedOff.Load()))
}

func tourOn() bool { return os.Getenv("LUMEN_TOUR") != "" }

// Demo library for the tour: real Steam app ids, so the real art pipeline
// downloads real covers. Only used when LUMEN_TOUR is set (clean test machine).
var tourList = []struct {
	id   int
	name string
	gb   float64
}{
	{1091500, "Cyberpunk 2077", 70}, {1551360, "Forza Horizon 5", 110}, {1172470, "Apex Legends", 75},
	{632470, "Disco Elysium", 20}, {1888930, "The Last of Us Part I", 79}, {3241660, "R.E.P.O.", 1.2},
	{3527290, "PEAK", 2}, {648800, "Raft", 8}, {1245620, "ELDEN RING", 60}, {1086940, "Baldur's Gate 3", 122},
	{1145350, "Hades II", 10}, {367520, "Hollow Knight", 9}, {730, "Counter-Strike 2", 33},
	{381210, "Dead by Daylight", 50}, {2357570, "Overwatch 2", 52}, {252950, "Rocket League", 25},
	{1174180, "Red Dead Redemption 2", 120}, {413150, "Stardew Valley", 0.5},
}

func tourGames() []Game {
	var out []Game
	for _, t := range tourList {
		out = append(out, Game{ID: "steam:" + strconv.Itoa(t.id), Name: t.name, Source: "steam",
			SteamAppID: t.id, Size: int64(t.gb * 1e9), ProcNames: []string{"lumen-demo-" + strconv.Itoa(t.id) + ".exe"}})
	}
	return out
}

// tourSeed fills a fresh data file with ~10 weeks of plausible sessions.
func (a *App) tourSeed() {
	a.store.Update(func(d *Data) {
		if len(d.Sessions) > 0 {
			return
		}
		games := tourGames()
		now := time.Now().Unix()
		seed := int64(7)
		rnd := func() float64 { seed = seed * 16807 % 2147483647; return float64(seed) / 2147483647 }
		for day := 70; day >= 0; day-- {
			n := 0
			if rnd() >= .25 {
				n = 1 + int(rnd()*3)
			}
			for k := 0; k < n; k++ {
				g := games[int(rnd()*rnd()*float64(len(games)))]
				start := now - int64(day)*86400 - int64(rnd()*12*3600) - 3*3600
				dur := 900 + int64(rnd()*3*3600)
				if start+dur < now {
					d.Sessions = append(d.Sessions, Session{Game: g.ID, Start: start, End: start + dur})
				}
			}
		}
		sort.Slice(d.Sessions, func(i, j int) bool { return d.Sessions[i].Start < d.Sessions[j].Start })
		d.Favorites[games[0].ID], d.Favorites[games[8].ID], d.Favorites[games[10].ID] = true, true, true
		d.Settings.TopbarStats = true
	})
}

func tourApply(r *scanResult) {
	if !tourOn() {
		return
	}
	g := tourGames()
	r.Games = append(r.Games, g...)
	for i := range r.Sources {
		if r.Sources[i].ID == "steam" {
			r.Sources[i].Found, r.Sources[i].Count = true, r.Sources[i].Count+len(g)
			if r.Sources[i].Path == "" {
				r.Sources[i].Path = `C:\Program Files (x86)\Steam`
			}
		}
	}
}
