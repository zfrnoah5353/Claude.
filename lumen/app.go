package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

const appVersion = "2.0.0"

type scanResult struct {
	Games     []Game
	Sources   []SourceInfo
	SteamPath string
}

type App struct {
	ctx      context.Context
	store    *Store
	dataDir  string
	cacheDir string
	art      *ArtManager
	trk      *tracker
	mon      *monitorState
	clips    *clipManager
	selfPID  uint32

	mu        sync.RWMutex
	games     []Game
	sources   []SourceInfo
	steamPath string
	roots     []captureRoot
	scanned   chan struct{}
	scanOnce  sync.Once
	sizing    sync.Mutex
}

type GameView struct {
	Game
	Display    string `json:"display"`
	Favorite   bool   `json:"favorite"`
	Hidden     bool   `json:"hidden"`
	Custom     bool   `json:"custom"`
	CustomArt  bool   `json:"customArt"`
	Playtime   int64  `json:"playtime"`
	LastPlayed int64  `json:"lastPlayed"`
	ArtV       int    `json:"artV"`
	App        bool   `json:"app"`
}

type State struct {
	Games    []GameView       `json:"games"`
	Settings Settings         `json:"settings"`
	Sessions []Session        `json:"sessions"`
	Sources  []SourceInfo     `json:"sources"`
	Running  map[string]int64 `json:"running"`
	Platform string           `json:"platform"`
	Version  string           `json:"version"`
	DataDir  string           `json:"dataDir"`
}

func lumenDataDir() string {
	cfg, err := os.UserConfigDir()
	if err != nil {
		cfg = os.TempDir()
	}
	return filepath.Join(cfg, "Lumen")
}

func NewApp() *App {
	cfg, err := os.UserConfigDir()
	if err != nil {
		cfg = os.TempDir()
	}
	cache, err := os.UserCacheDir()
	if err != nil {
		cache = cfg
	}
	a := &App{
		dataDir:  filepath.Join(cfg, "Lumen"),
		cacheDir: filepath.Join(cache, "Lumen"),
		scanned:  make(chan struct{}),
		selfPID:  uint32(os.Getpid()),
	}
	_ = os.MkdirAll(a.dataDir, 0o755)
	_ = os.MkdirAll(a.cacheDir, 0o755)
	a.store = newStore(a.dataDir)
	a.art = newArtManager(a)
	a.trk = newTracker(a)
	a.mon = newMonitorState()
	a.clips = newClipManager(a)
	a.mon.platform = newPlatformMonitor(a.mon)
	var gen int
	a.store.Read(func(d *Data) { gen = d.ArtGen })
	if gen < 1 { // Lumen 2 draws art from icons: retry everything that had no image
		a.art.ClearMisses()
		a.store.Update(func(d *Data) { d.ArtGen = 1 })
	}
	return a
}

// kindIsApp: launchers and tools are apps (no play-time tracking, no game mode).
func kindIsApp(g Game, d *Data) bool {
	if k, ok := d.KindOverride[g.ID]; ok {
		return k == "app"
	}
	return g.Source == "apps"
}

func (a *App) isApp(g Game) bool {
	var app bool
	a.store.Read(func(d *Data) { app = kindIsApp(g, d) })
	return app
}

// trackedGames: everything whose play time is measured (apps excluded).
func (a *App) trackedGames() []Game {
	all := a.gamesSnapshot()
	out := all[:0:0]
	a.store.Read(func(d *Data) {
		for _, g := range all {
			if !kindIsApp(g, d) {
				out = append(out, g)
			}
		}
	})
	return out
}

// SetKind moves an entry between games and apps.
func (a *App) SetKind(id string, app bool) {
	g, ok := a.findGame(id)
	if !ok {
		return
	}
	a.store.Update(func(d *Data) {
		def := g.Source == "apps"
		switch {
		case app == def:
			delete(d.KindOverride, id)
		case app:
			d.KindOverride[id] = "app"
		default:
			d.KindOverride[id] = "game"
		}
	})
	a.emitState()
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	if tourOn() && afterGame() { // test machine: proof that the watcher reopened Lumen
		_ = os.WriteFile(filepath.Join(tourDir(), "revenu.txt"), []byte(time.Now().Format(time.RFC3339)), 0o644)
	}
	if tourOn() && !afterGame() {
		a.tourSeed()
		runtime.WindowMaximise(ctx)
	}
	var prev string
	a.store.Read(func(d *Data) {
		if len(d.Handoff) == 0 { // otherwise a game is still running: the tracker keeps the plan
			prev = d.PrevPowerPlan
		}
	})
	if prev != "" { // the launcher was closed while a game boosted the power plan
		_ = setPowerScheme(prev)
		a.store.Update(func(d *Data) { d.PrevPowerPlan = "" })
	}
	go func() {
		a.rescan()
		a.scanOnce.Do(func() { close(a.scanned) })
		go a.computeSizes()
		go a.trk.loop(ctx)
		go a.clips.loop(ctx)
	}()
}

func (a *App) shutdown(ctx context.Context) {
	if handedOff.Load() { // the light watcher owns the data file now (handoff already saved it)
		return
	}
	a.trk.stop()
	a.store.Save()
}

func (a *App) onSecondInstance(_ interface{}) {
	if a.ctx == nil {
		return
	}
	runtime.WindowUnminimise(a.ctx)
	runtime.WindowShow(a.ctx)
}

// ---------------------------------------------------------------- scanning

func (a *App) rescan() {
	r := scanAll()
	tourApply(&r)
	var custom []Game
	var sizes map[string]sizeEntry
	a.store.Read(func(d *Data) {
		custom = append(custom, d.CustomGames...)
		sizes = d.SizeCache
		for i := range r.Games {
			if r.Games[i].Size == 0 {
				if s, ok := sizes[r.Games[i].ID]; ok {
					r.Games[i].Size = s.Size
				}
			}
		}
		for i := range custom {
			if s, ok := sizes[custom[i].ID]; ok && custom[i].Size == 0 {
				custom[i].Size = s.Size
			}
		}
	})
	// an app found on the Desktop that you also added by hand: keep yours
	customNames := map[string]bool{}
	for _, c := range custom {
		customNames[normName(c.Name)] = true
		customNames[strings.ToLower(c.Exe)] = true
	}
	kept := r.Games[:0]
	for _, g := range r.Games {
		if g.Source == "apps" && (customNames[normName(g.Name)] || customNames[strings.ToLower(g.Exe)]) {
			continue
		}
		kept = append(kept, g)
	}
	games := append(kept, custom...)
	if len(custom) > 0 {
		r.Sources = append(r.Sources, SourceInfo{ID: "custom", Name: "Ajoutés manuellement", Found: true, Count: len(custom)})
	}
	a.mu.Lock()
	a.games, a.sources, a.steamPath = games, r.Sources, r.SteamPath
	a.roots = captureRoots(r.SteamPath)
	a.mu.Unlock()
}

func (a *App) computeSizes() {
	if !a.sizing.TryLock() {
		return
	}
	defer a.sizing.Unlock()
	a.mu.RLock()
	var todo []Game
	for _, g := range a.games {
		if g.Size == 0 && g.InstallDir != "" {
			todo = append(todo, g)
		}
	}
	a.mu.RUnlock()
	week := time.Now().Add(-7 * 24 * time.Hour).Unix()
	changed := false
	for _, g := range todo {
		var cached sizeEntry
		var ok bool
		a.store.Read(func(d *Data) { cached, ok = d.SizeCache[g.ID] })
		if ok && cached.At > week {
			continue
		}
		size := dirSize(g.InstallDir)
		a.store.Read(func(d *Data) { d.SizeCache[g.ID] = sizeEntry{Size: size, At: time.Now().Unix()} })
		a.mu.Lock()
		for i := range a.games {
			if a.games[i].ID == g.ID {
				a.games[i].Size = size
			}
		}
		a.mu.Unlock()
		changed = true
	}
	if changed {
		a.store.Save()
		a.emitState()
	}
}

func (a *App) waitScan() {
	select {
	case <-a.scanned:
	case <-time.After(15 * time.Second):
	}
}

func (a *App) findGame(id string) (Game, bool) {
	a.mu.RLock()
	defer a.mu.RUnlock()
	for _, g := range a.games {
		if g.ID == id {
			return g, true
		}
	}
	return Game{}, false
}

func (a *App) gamesSnapshot() []Game {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return append([]Game(nil), a.games...)
}

func (a *App) buildState() State {
	a.mu.RLock()
	games := append([]Game(nil), a.games...)
	sources := append([]SourceInfo(nil), a.sources...)
	a.mu.RUnlock()
	st := State{Platform: platformName, Version: appVersion, DataDir: a.dataDir, Running: a.trk.running()}
	a.store.Read(func(d *Data) {
		tracked := map[string]int64{}
		last := map[string]int64{}
		for _, s := range d.Sessions {
			tracked[s.Game] += s.End - s.Start
			if s.End > last[s.Game] {
				last[s.Game] = s.End
			}
		}
		for _, g := range games {
			v := GameView{Game: g, Display: g.Name, Favorite: d.Favorites[g.ID], Hidden: d.Hidden[g.ID],
				Custom: g.Source == "custom", ArtV: d.ArtVersion[g.ID] + d.ArtVersion["*"], App: kindIsApp(g, d)}
			if n := d.Renames[g.ID]; n != "" {
				v.Display = n
			}
			v.CustomArt = d.CustomArt[g.ID+"|cover"] || d.CustomArt[g.ID+"|hero"] || d.CustomArt[g.ID+"|logo"]
			v.Playtime = max(g.ImportedPlaytime, tracked[g.ID])
			v.LastPlayed = max(g.ImportedLastPlayed, last[g.ID], d.LastLaunch[g.ID])
			v.Exe, v.Args, v.URI = "", "", "" // not needed by the UI
			st.Games = append(st.Games, v)
		}
		st.Settings = d.Settings
		st.Sessions = append([]Session(nil), d.Sessions...)
	})
	sort.Slice(st.Games, func(i, j int) bool {
		return strings.ToLower(st.Games[i].Display) < strings.ToLower(st.Games[j].Display)
	})
	st.Sources = sources
	return st
}

func (a *App) emitState() {
	if a.ctx != nil {
		runtime.EventsEmit(a.ctx, "state", a.buildState())
	}
}

// ---------------------------------------------------------------- bound API

func (a *App) GetState() State {
	a.waitScan()
	return a.buildState()
}

func (a *App) Rescan() State {
	a.rescan()
	go a.computeSizes()
	return a.buildState()
}

func (a *App) Launch(id string) string {
	g, ok := a.findGame(id)
	if !ok {
		return "Jeu introuvable"
	}
	if err := launchGame(g); err != nil {
		return "Impossible de lancer : " + err.Error()
	}
	a.store.Update(func(d *Data) { d.LastLaunch[id] = time.Now().Unix() })
	if a.isApp(g) { // an app or a launcher: just open it
		return ""
	}
	s := a.store.Settings()
	if s.PerfMode && s.KillBloatOnLaunch {
		go a.killSuggested(true)
	}
	if s.GameMode && !(s.PerfMode && s.CloseOnLaunch) {
		go a.waitThenGameMode()
	} else if s.PerfMode {
		if s.CloseOnLaunch {
			go func() {
				time.Sleep(4 * time.Second)
				runtime.Quit(a.ctx)
			}()
		} else if s.MinimizeOnLaunch {
			go func() {
				time.Sleep(1500 * time.Millisecond)
				runtime.WindowMinimise(a.ctx)
				if s.TrimOnLaunch {
					time.Sleep(2 * time.Second)
					trimProcessTree(a.selfPID)
				}
			}()
		}
	}
	a.trk.pokeAfter(6 * time.Second)
	return ""
}

func (a *App) ToggleFavorite(id string) bool {
	var v bool
	a.store.Update(func(d *Data) {
		v = !d.Favorites[id]
		if v {
			d.Favorites[id] = true
		} else {
			delete(d.Favorites, id)
		}
	})
	return v
}

func (a *App) SetHidden(id string, hidden bool) {
	a.store.Update(func(d *Data) {
		if hidden {
			d.Hidden[id] = true
		} else {
			delete(d.Hidden, id)
		}
	})
}

func (a *App) Rename(id, name string) {
	name = strings.TrimSpace(name)
	a.store.Update(func(d *Data) {
		if name == "" {
			delete(d.Renames, id)
		} else {
			d.Renames[id] = name
		}
	})
}

var genericExe = map[string]bool{"game": true, "launcher": true, "start": true, "play": true, "client": true, "main": true, "app": true, "run": true}

func safeInstallDir(dir string) string {
	if dir == "" {
		return ""
	}
	dir = filepath.Clean(dir)
	parts := strings.Split(strings.Trim(strings.TrimPrefix(dir, filepath.VolumeName(dir)), `\/`), string(filepath.Separator))
	if len(parts) < 2 {
		return ""
	}
	low := strings.ToLower(parts[len(parts)-1])
	for _, bad := range []string{"desktop", "bureau", "downloads", "téléchargements", "program files", "program files (x86)", "windows", "system32", "documents"} {
		if low == bad {
			return ""
		}
	}
	return dir
}

// AddGame asks for an .exe / shortcut and adds it to the library.
func (a *App) AddGame() string {
	p, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title:   "Ajouter un jeu",
		Filters: []runtime.FileFilter{{DisplayName: "Jeux (*.exe, *.lnk, *.url)", Pattern: "*.exe;*.lnk;*.url"}},
	})
	if err != nil || p == "" {
		return ""
	}
	base := filepath.Base(p)
	name := strings.TrimSuffix(base, filepath.Ext(base))
	g := Game{ID: fmt.Sprintf("custom:%d", time.Now().UnixNano()), Source: "custom", Exe: p}
	switch strings.ToLower(filepath.Ext(p)) {
	case ".lnk":
		if t := lnkTarget(p); t != "" && strings.HasSuffix(strings.ToLower(t), ".exe") {
			g.InstallDir = safeInstallDir(filepath.Dir(t))
		}
	case ".url":
		t := urlFileTarget(p)
		var id int
		if _, err := fmt.Sscanf(t, "steam://rungameid/%d", &id); err == nil {
			g.SteamAppID = id
		}
	default:
		g.InstallDir = safeInstallDir(filepath.Dir(p))
		if genericExe[strings.ToLower(name)] || len(name) <= 3 {
			name = filepath.Base(filepath.Dir(p))
		}
	}
	g.Name = name
	a.store.Update(func(d *Data) { d.CustomGames = append(d.CustomGames, g) })
	a.rescan()
	go a.computeSizes()
	a.emitState()
	return g.ID
}

func (a *App) RemoveGame(id string) {
	a.store.Update(func(d *Data) {
		out := d.CustomGames[:0]
		for _, g := range d.CustomGames {
			if g.ID != id {
				out = append(out, g)
			}
		}
		d.CustomGames = out
		delete(d.Favorites, id)
		delete(d.Renames, id)
	})
	a.art.Reset(id)
	a.rescan()
	a.emitState()
}

func (a *App) ChooseArt(id, kind string) bool {
	g, ok := a.findGame(id)
	if !ok {
		return false
	}
	p, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title:   "Choisir une image",
		Filters: []runtime.FileFilter{{DisplayName: "Images", Pattern: "*.png;*.jpg;*.jpeg;*.webp;*.bmp;*.gif"}},
	})
	if err != nil || p == "" {
		return false
	}
	if err := a.art.SetCustom(g, kind, p); err != nil {
		runtime.EventsEmit(a.ctx, "toast", "Image illisible : "+err.Error())
		return false
	}
	a.store.Update(func(d *Data) {
		d.CustomArt[id+"|"+kind] = true
		d.ArtVersion[id]++
	})
	a.emitState()
	return true
}

func (a *App) ResetArt(id string) {
	a.art.Reset(id)
	a.store.Update(func(d *Data) {
		for _, k := range []string{"cover", "hero", "logo"} {
			delete(d.CustomArt, id+"|"+k)
		}
		d.ArtVersion[id]++
	})
	a.emitState()
}

func (a *App) OpenGameFolder(id string) string {
	g, ok := a.findGame(id)
	if !ok {
		return "Jeu introuvable"
	}
	dir := g.InstallDir
	if dir == "" && g.Exe != "" {
		dir = filepath.Dir(g.Exe)
	}
	if dir == "" || !isDir(dir) {
		return "Dossier introuvable"
	}
	if err := openPath(dir); err != nil {
		return err.Error()
	}
	return ""
}

func (a *App) OpenSourceFolder(id string) {
	a.mu.RLock()
	defer a.mu.RUnlock()
	for _, s := range a.sources {
		if s.ID == id && s.Path != "" {
			_ = openPath(s.Path)
		}
	}
}

func (a *App) SaveSettings(s Settings) Settings {
	var old Settings
	a.store.Update(func(d *Data) {
		old = d.Settings
		if s.PollSeconds < 2 {
			s.PollSeconds = 2
		}
		if s.PollSeconds > 60 {
			s.PollSeconds = 60
		}
		if s.AmbientStrength < 0 || s.AmbientStrength > 100 {
			s.AmbientStrength = 70
		}
		s.SteamGridDBKey = strings.TrimSpace(s.SteamGridDBKey)
		if s.ClipQuality != "light" && s.ClipQuality != "beautiful" {
			s.ClipQuality = "balanced"
		}
		if s.ClipFolders == nil {
			s.ClipFolders = old.ClipFolders
		}
		d.Settings = s
		if s.SteamGridDBKey != old.SteamGridDBKey || s.OnlineArt != old.OnlineArt {
			d.ArtVersion["*"]++
		}
	})
	if s.StartWithWindows != old.StartWithWindows {
		if err := setAutostart(s.StartWithWindows); err != nil {
			runtime.EventsEmit(a.ctx, "toast", "Démarrage automatique : "+err.Error())
		}
	}
	if s.SteamGridDBKey != old.SteamGridDBKey || s.OnlineArt != old.OnlineArt {
		a.art.ClearMisses()
		go a.emitState()
	}
	if s.PerfMode != old.PerfMode {
		a.trk.settingsChanged()
	}
	a.clips.poke()
	return s
}

type Perf struct {
	LauncherBytes uint64 `json:"launcherBytes"`
	Processes     int    `json:"processes"`
	SysTotal      uint64 `json:"sysTotal"`
	SysAvail      uint64 `json:"sysAvail"`
	SysLoad       uint32 `json:"sysLoad"`
	Boosted       bool   `json:"boosted"`
}

func (a *App) GetPerf() Perf {
	b, n := processTreeMemory(a.selfPID)
	t, av, load := systemMemory()
	return Perf{LauncherBytes: b, Processes: n, SysTotal: t, SysAvail: av, SysLoad: load, Boosted: a.trk.isBoosted()}
}

func (a *App) FreeLauncherRAM() int64 { return trimProcessTree(a.selfPID) }

func (a *App) BoostRAM() int64 { return trimAll(a.trk.gamePIDs()) }

func (a *App) OpenURL(u string) {
	if strings.HasPrefix(u, "https://") {
		runtime.BrowserOpenURL(a.ctx, u)
	}
}

func (a *App) OpenDataFolder() { _ = openPath(a.dataDir) }

func (a *App) ClearArtCache() {
	a.art.ClearCache()
	a.store.Update(func(d *Data) {
		d.ArtVersion["*"]++
		d.ArtLookup = map[string]int{}
	})
	a.emitState()
}

func (a *App) ResetStats() {
	a.store.Update(func(d *Data) {
		d.Sessions = nil
		d.LastLaunch = map[string]int64{}
	})
	a.emitState()
}

func (a *App) OpenCapture(p string) {
	if a.allowedFile(p) {
		_ = openPath(p)
	}
}

func (a *App) RevealCapture(p string) {
	if a.allowedFile(p) {
		_ = revealFile(p)
	}
}

func (a *App) OpenCaptureFolder(label string) {
	a.mu.RLock()
	defer a.mu.RUnlock()
	for _, r := range a.roots {
		if r.Label == label && isDir(r.Dir) {
			_ = openPath(r.Dir)
			return
		}
	}
}

// ---------------------------------------------------------------- HTTP

func (a *App) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch r.URL.Path {
	case "/art":
		a.serveArt(w, r)
	case "/picon":
		a.serveIcon(w, r)
	case "/thumb":
		a.serveThumb(w, r)
	case "/vthumb":
		a.serveVideoThumb(w, r)
	case "/file":
		p := r.URL.Query().Get("p")
		if !a.allowedFile(p) {
			http.NotFound(w, r)
			return
		}
		http.ServeFile(w, r, p)
	default:
		http.NotFound(w, r)
	}
}

func (a *App) serveArt(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	kind := q.Get("k")
	if _, ok := artKinds[kind]; !ok {
		http.NotFound(w, r)
		return
	}
	a.waitScan()
	g, ok := a.findGame(q.Get("id"))
	if !ok {
		http.NotFound(w, r)
		return
	}
	p := a.art.Get(g, kind)
	if p == "" {
		w.Header().Set("Cache-Control", "no-store")
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Cache-Control", "max-age=31536000, immutable")
	http.ServeFile(w, r, p)
}
