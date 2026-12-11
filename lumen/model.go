package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
)

// Game is an installed game found by a scanner or added by the user.
type Game struct {
	ID         string   `json:"id"`
	Name       string   `json:"name"`
	Source     string   `json:"source"`
	InstallDir string   `json:"installDir,omitempty"`
	Exe        string   `json:"exe,omitempty"`
	Args       string   `json:"args,omitempty"`
	WorkDir    string   `json:"workDir,omitempty"`
	URI        string   `json:"uri,omitempty"`
	ProcNames  []string `json:"procNames,omitempty"`
	Size       int64    `json:"size"`
	SteamAppID int      `json:"steamAppId,omitempty"`
	// Imported from the store client (Steam): seconds and unix time.
	ImportedPlaytime   int64 `json:"importedPlaytime,omitempty"`
	ImportedLastPlayed int64 `json:"importedLastPlayed,omitempty"`
	// Icon: exe / .ico used to draw art when no store image exists. ArtURLs: store images (Epic).
	Icon    string            `json:"icon,omitempty"`
	ArtURLs map[string]string `json:"artUrls,omitempty"`
}

// Session is one tracked play session (unix seconds).
type Session struct {
	Game  string `json:"g"`
	Start int64  `json:"s"`
	End   int64  `json:"e"`
}

type Settings struct {
	PerfMode          bool   `json:"perfMode"`
	Animations        bool   `json:"animations"`
	Blur              bool   `json:"blur"`
	Ambient           bool   `json:"ambient"`
	AmbientStrength   int    `json:"ambientStrength"`
	Accent            string `json:"accent"`
	CardSize          string `json:"cardSize"`
	MinimizeOnLaunch  bool   `json:"minimizeOnLaunch"`
	TrimOnLaunch      bool   `json:"trimOnLaunch"`
	CloseOnLaunch     bool   `json:"closeOnLaunch"`
	BoostPriority     bool   `json:"boostPriority"`
	HighPowerPlan     bool   `json:"highPowerPlan"`
	LowerSelf         bool   `json:"lowerSelf"`
	PollSeconds       int    `json:"pollSeconds"`
	StartWithWindows  bool   `json:"startWithWindows"`
	StartMinimized    bool   `json:"startMinimized"`
	SteamGridDBKey    string `json:"steamGridDbKey"`
	OnlineArt         bool   `json:"onlineArt"`
	KillBloatOnLaunch bool   `json:"killBloatOnLaunch"`
	TopbarStats       bool   `json:"topbarStats"`
	// Clips légers
	ClipsAuto         bool     `json:"clipsAuto"`
	ClipQuality       string   `json:"clipQuality"` // light | balanced | beautiful
	ClipKeepOriginals bool     `json:"clipKeepOriginals"`
	ClipFolders       []string `json:"clipFolders"` // extra folders added by the user
	// Mode jeu : l'interface se ferme pendant la partie, un gardien de ~10 Mo compte le temps de jeu.
	GameMode        bool `json:"gameMode"`
	ReopenAfterGame bool `json:"reopenAfterGame"`
}

func defaultSettings() Settings {
	return Settings{
		PerfMode:         false,
		Animations:       true,
		Blur:             true,
		Ambient:          true,
		AmbientStrength:  70,
		Accent:           "#8b5cf6",
		CardSize:         "m",
		MinimizeOnLaunch: true,
		TrimOnLaunch:     true,
		LowerSelf:        true,
		PollSeconds:      5,
		OnlineArt:        true,
		ClipsAuto:        true,
		ClipQuality:      "balanced",
		GameMode:         true,
		ReopenAfterGame:  true,
	}
}

type sizeEntry struct {
	Size int64 `json:"size"`
	At   int64 `json:"at"`
}

// Data is everything persisted to disk.
type Data struct {
	Version     int                  `json:"version"`
	Settings    Settings             `json:"settings"`
	Favorites   map[string]bool      `json:"favorites"`
	Hidden      map[string]bool      `json:"hidden"`
	Renames     map[string]string    `json:"renames"`
	CustomGames []Game               `json:"customGames"`
	CustomArt   map[string]bool      `json:"customArt"`
	ArtVersion  map[string]int       `json:"artVersion"`
	ArtLookup   map[string]int       `json:"artLookup"`
	Sessions    []Session            `json:"sessions"`
	LastLaunch  map[string]int64     `json:"lastLaunch"`
	SizeCache   map[string]sizeEntry `json:"sizeCache"`
	// Active sessions checkpoint, so a crash does not lose play time.
	Active map[string]Session `json:"active"`
	// Games still running when the interface handed over to the light watcher (or back): id -> start.
	Handoff map[string]int64 `json:"handoff"`
	// "app" or "game": the user moved an entry between games and apps.
	KindOverride  map[string]string `json:"kindOverride"`
	ArtGen        int               `json:"artGen"`
	HandoffAt     int64             `json:"handoffAt"`
	PrevPowerPlan string            `json:"prevPowerPlan,omitempty"`
	// Clips légers: every processed file (lower-case path), so nothing is compressed twice.
	ClipsDone     map[string]ClipRecord `json:"clipsDone"`
	ClipsBaseline int64                 `json:"clipsBaseline"`
	ClipsSaved    int64                 `json:"clipsSaved"`
	ClipsCount    int                   `json:"clipsCount"`
	ClipsRecent   []ClipRecord          `json:"clipsRecent"`
}

type Store struct {
	frozen bool
	mu     sync.Mutex
	path   string
	D      Data
}

func newStore(dir string) *Store {
	s := &Store{path: filepath.Join(dir, "data.json")}
	s.D = Data{Version: 1, Settings: defaultSettings()}
	if b, err := os.ReadFile(s.path); err == nil {
		var d Data
		d.Settings = defaultSettings()
		if json.Unmarshal(b, &d) == nil {
			s.D = d
		}
	}
	d := &s.D
	if d.Favorites == nil {
		d.Favorites = map[string]bool{}
	}
	if d.Hidden == nil {
		d.Hidden = map[string]bool{}
	}
	if d.Renames == nil {
		d.Renames = map[string]string{}
	}
	if d.CustomArt == nil {
		d.CustomArt = map[string]bool{}
	}
	if d.ArtVersion == nil {
		d.ArtVersion = map[string]int{}
	}
	if d.ArtLookup == nil {
		d.ArtLookup = map[string]int{}
	}
	if d.LastLaunch == nil {
		d.LastLaunch = map[string]int64{}
	}
	if d.SizeCache == nil {
		d.SizeCache = map[string]sizeEntry{}
	}
	if d.Active == nil {
		d.Active = map[string]Session{}
	}
	if d.Settings.PollSeconds <= 0 {
		d.Settings.PollSeconds = 5
	}
	if d.Settings.Accent == "" {
		d.Settings.Accent = "#8b5cf6"
	}
	if d.ClipsDone == nil {
		d.ClipsDone = map[string]ClipRecord{}
	}
	if d.Settings.ClipQuality == "" {
		d.Settings.ClipQuality = "balanced"
	}
	if d.Settings.CardSize == "" {
		d.Settings.CardSize = "m"
	}
	if d.KindOverride == nil {
		d.KindOverride = map[string]string{}
	}
	if d.Handoff == nil {
		d.Handoff = map[string]int64{}
	}
	if d.Version < 2 { // Lumen 2: game mode on by default
		d.Settings.GameMode, d.Settings.ReopenAfterGame = true, true
		d.Version = 2
	}
	// Sessions left open by a crash: close them at their last checkpoint.
	for _, a := range d.Active {
		if a.End-a.Start >= 30 {
			d.Sessions = append(d.Sessions, a)
		}
	}
	d.Active = map[string]Session{}
	return s
}

// saveLocked writes the data file; the caller holds s.mu.
func (s *Store) saveLocked() {
	if s.frozen { // the light watcher owns the data file
		return
	}
	if len(s.D.Sessions) > 20000 {
		s.D.Sessions = s.D.Sessions[len(s.D.Sessions)-20000:]
	}
	b, err := json.Marshal(&s.D)
	if err != nil {
		return
	}
	_ = os.MkdirAll(filepath.Dir(s.path), 0o755)
	tmp := s.path + ".tmp"
	if os.WriteFile(tmp, b, 0o644) == nil {
		_ = os.Rename(tmp, s.path)
	}
}

func (s *Store) Save() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.saveLocked()
}

// Update runs fn under the lock and saves.
func (s *Store) Update(fn func(d *Data)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	fn(&s.D)
	s.saveLocked()
}

func (s *Store) Read(fn func(d *Data)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	fn(&s.D)
}

func (s *Store) Settings() Settings {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.D.Settings
}

// freeze stops this process from writing the data file (another Lumen process took over).
func (s *Store) freeze(on bool) {
	s.mu.Lock()
	s.frozen = on
	s.mu.Unlock()
}
