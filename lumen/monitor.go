package main

import (
	"net/http"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type GPUInfo struct {
	Name     string  `json:"name"`
	Temp     int     `json:"temp"` // °C, -1 = unknown
	Util     float64 `json:"util"` // %, -1 = unknown
	MemUsed  uint64  `json:"memUsed"`
	MemTotal uint64  `json:"memTotal"`
	Fan      int     `json:"fan"`   // %, -1 = unknown
	Power    float64 `json:"power"` // W, -1 = unknown
	Clock    int     `json:"clock"` // MHz
}

type TempInfo struct {
	Label string  `json:"label"`
	C     float64 `json:"c"`
}

type DiskInfo struct {
	Root  string `json:"root"`
	Label string `json:"label"`
	Total uint64 `json:"total"`
	Free  uint64 `json:"free"`
}

type SysStats struct {
	CPU      float64    `json:"cpu"`
	CPUFreq  float64    `json:"cpuFreq"` // GHz
	CPUName  string     `json:"cpuName"`
	Threads  int        `json:"threads"`
	RAMTotal uint64     `json:"ramTotal"`
	RAMUsed  uint64     `json:"ramUsed"`
	GPUs     []GPUInfo  `json:"gpus"`
	GPUUtil  float64    `json:"gpuUtil"` // all vendors, -1 = unknown
	VRAMUsed uint64     `json:"vramUsed"`
	Temps    []TempInfo `json:"temps"`
	Disks    []DiskInfo `json:"disks"`
	NetDown  float64    `json:"netDown"`
	NetUp    float64    `json:"netUp"`
	Uptime   int64      `json:"uptime"`
	OS       string     `json:"os"`
	Procs    int        `json:"procs"`
}

type ProcGroup struct {
	Key      string   `json:"key"`
	Name     string   `json:"name"`
	Exe      string   `json:"exe"`
	Path     string   `json:"path"`
	PIDs     []uint32 `json:"pids"`
	RAM      uint64   `json:"ram"`
	CPU      float64  `json:"cpu"`
	Windowed bool     `json:"windowed"`
	Kind     string   `json:"kind"` // self, game, system, launcher, browser, bloat, driver, app, background
	Tip      string   `json:"tip"`
	Killable bool     `json:"killable"`
	Suggest  bool     `json:"suggest"`
}

type KillResult struct {
	Closed int    `json:"closed"`
	Failed int    `json:"failed"`
	Freed  uint64 `json:"freed"`
	Err    string `json:"err"`
}

type StartupItem struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Entry    string `json:"entry"`
	Command  string `json:"command"`
	Path     string `json:"path"`
	Location string `json:"location"`
	Enabled  bool   `json:"enabled"`
}

type CleanItem struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Desc  string `json:"desc"`
	Size  int64  `json:"size"`
	Count int    `json:"count"`
}

// Programs that are almost never needed while playing.
var bloatTips = map[string]string{
	"onedrive.exe":              "Synchronisation OneDrive",
	"ms-teams.exe":              "Microsoft Teams en arrière-plan",
	"msteams.exe":               "Microsoft Teams en arrière-plan",
	"teams.exe":                 "Microsoft Teams en arrière-plan",
	"skype.exe":                 "Skype en arrière-plan",
	"phoneexperiencehost.exe":   "Lien avec le téléphone",
	"yourphone.exe":             "Lien avec le téléphone",
	"widgets.exe":               "Widgets Windows",
	"widgetservice.exe":         "Widgets Windows",
	"cortana.exe":               "Cortana",
	"adobecollabsync.exe":       "Synchronisation Adobe",
	"creative cloud.exe":        "Adobe Creative Cloud",
	"adobe desktop service.exe": "Adobe Creative Cloud",
	"ccxprocess.exe":            "Adobe Creative Cloud",
	"coresync.exe":              "Adobe Creative Cloud",
	"adobeipcbroker.exe":        "Adobe Creative Cloud",
	"acrotray.exe":              "Adobe Acrobat",
	"ccleaner.exe":              "CCleaner en arrière-plan",
	"ccleaner64.exe":            "CCleaner en arrière-plan",
	"dropbox.exe":               "Synchronisation Dropbox",
	"googledrivefs.exe":         "Synchronisation Google Drive",
	"microsoft.photos.exe":      "Photos Windows en arrière-plan",
	"gamebar.exe":               "Xbox Game Bar",
	"gamebarftserver.exe":       "Xbox Game Bar",
	"xboxpcapp.exe":             "Appli Xbox",
	"googleupdate.exe":          "Mise à jour Google",
	"msedgeupdate.exe":          "Mise à jour Edge",
	"jusched.exe":               "Mise à jour Java",
	"itunes helper.exe":         "iTunes en arrière-plan",
	"ituneshelper.exe":          "iTunes en arrière-plan",
	"spotifywebhelper.exe":      "Spotify en arrière-plan",
}

var bloatKeyTips = map[string]string{
	"teams": "Microsoft Teams en arrière-plan", "onedrive": "Synchronisation OneDrive",
	"widgets": "Widgets Windows", "gamebar": "Xbox Game Bar",
}

var familyOf = map[string][2]string{
	"steam.exe": {"steam", "Steam"}, "steamwebhelper.exe": {"steam", "Steam"},
	"epicgameslauncher.exe": {"epic", "Epic Games Launcher"}, "epicwebhelper.exe": {"epic", "Epic Games Launcher"},
	"epiconlineservicesuserhelper.exe": {"epic", "Epic Games Launcher"},
	"riotclientservices.exe":           {"riot", "Riot Client"}, "riotclientux.exe": {"riot", "Riot Client"},
	"riotclientuxrender.exe": {"riot", "Riot Client"}, "riotclientcrashhandler.exe": {"riot", "Riot Client"},
	"battle.net.exe": {"battlenet", "Battle.net"},
	"upc.exe":        {"ubisoft", "Ubisoft Connect"}, "uplaywebcore.exe": {"ubisoft", "Ubisoft Connect"}, "ubisoftconnect.exe": {"ubisoft", "Ubisoft Connect"},
	"galaxyclient.exe": {"gog", "GOG Galaxy"}, "galaxyclient helper.exe": {"gog", "GOG Galaxy"}, "gog galaxy notifications renderer.exe": {"gog", "GOG Galaxy"},
	"eadesktop.exe": {"ea", "EA app"}, "eabackgroundservice.exe": {"ea", "EA app"}, "origin.exe": {"ea", "EA app"},
	"ms-teams.exe": {"teams", "Microsoft Teams"}, "msteams.exe": {"teams", "Microsoft Teams"}, "teams.exe": {"teams", "Microsoft Teams"},
	"onedrive.exe": {"onedrive", "OneDrive"}, "onedrive.sync.service.exe": {"onedrive", "OneDrive"},
	"widgets.exe": {"widgets", "Widgets Windows"}, "widgetservice.exe": {"widgets", "Widgets Windows"},
	"gamebar.exe": {"gamebar", "Xbox Game Bar"}, "gamebarftserver.exe": {"gamebar", "Xbox Game Bar"},
}

var launcherKeys = map[string]string{"steam": "steam", "epic": "epic", "riot": "riot", "battlenet": "battlenet", "ubisoft": "ubisoft", "gog": "gog", "ea": "ea"}

var browserNames = map[string]bool{"chrome.exe": true, "msedge.exe": true, "firefox.exe": true, "opera.exe": true, "brave.exe": true, "vivaldi.exe": true, "operagx.exe": true}

var systemNames = map[string]bool{
	"system": true, "[system process]": true, "registry": true, "idle": true, "secure system": true, "memory compression": true,
	"smss.exe": true, "csrss.exe": true, "wininit.exe": true, "winlogon.exe": true, "services.exe": true, "lsass.exe": true, "lsaiso.exe": true,
	"svchost.exe": true, "dwm.exe": true, "fontdrvhost.exe": true, "sihost.exe": true, "ctfmon.exe": true, "audiodg.exe": true,
	"spoolsv.exe": true, "msmpeng.exe": true, "nissrv.exe": true, "mpdefendercoreservice.exe": true, "securityhealthservice.exe": true,
	"securityhealthsystray.exe": true, "explorer.exe": true, "taskhostw.exe": true, "runtimebroker.exe": true, "searchhost.exe": true,
	"searchindexer.exe": true, "searchapp.exe": true, "startmenuexperiencehost.exe": true, "shellexperiencehost.exe": true,
	"textinputhost.exe": true, "applicationframehost.exe": true, "dllhost.exe": true, "conhost.exe": true, "wudfhost.exe": true,
	"smartscreen.exe": true, "lockapp.exe": true, "wmiprvse.exe": true, "dashost.exe": true, "vmmem": true, "vmmemwsl": true,
	"taskmgr.exe": true, "sgrmbroker.exe": true, "unsecapp.exe": true, "useroobebroker.exe": true, "shellhost.exe": true,
}

var driverNames = map[string]bool{
	"nvcontainer.exe": true, "nvdisplay.container.exe": true, "nvidia share.exe": true, "nvidia web helper.exe": true,
	"nvidia overlay.exe": true, "nvsphelper64.exe": true, "nvidia app.exe": false, "amdrsserv.exe": true, "atieclxx.exe": true,
	"amdow.exe": true, "rtkauduservice64.exe": true, "igfxem.exe": true, "lghub_agent.exe": true, "lghub_system_tray.exe": true,
	"razer synapse service process.exe": true, "icue.exe": true, "armourycrate.service.exe": true, "audiodg.exe": true,
	"nahimicsvc64.exe": true, "wavessvc64.exe": true,
}

// monitorState holds what is shared between monitor calls.
type monitorState struct {
	mu       sync.Mutex
	prevCPU  map[uint32]cpuSample
	desc     map[string]string
	icons    map[string][]byte
	allowed  map[string]bool
	platform *platformMonitor
}

type cpuSample struct {
	ticks uint64
	at    time.Time
}

func newMonitorState() *monitorState {
	return &monitorState{prevCPU: map[uint32]cpuSample{}, desc: map[string]string{}, icons: map[string][]byte{}, allowed: map[string]bool{}}
}

func (m *monitorState) allow(path string) {
	if path == "" {
		return
	}
	m.mu.Lock()
	m.allowed[strings.ToLower(path)] = true
	m.mu.Unlock()
}

func displayFromExe(name string) string {
	n := strings.TrimSuffix(name, filepath.Ext(name))
	if n == "" {
		return name
	}
	return strings.ToUpper(n[:1]) + n[1:]
}

// ---------------------------------------------------------------- bound API

func (a *App) GetSysStats() SysStats { return a.mon.platform.stats() }

func (a *App) runningSources() map[string]bool {
	out := map[string]bool{}
	for id := range a.trk.running() {
		if g, ok := a.findGame(id); ok {
			out[g.Source] = true
		}
	}
	return out
}

func (a *App) GetProcesses() []ProcGroup {
	return a.mon.platform.processes(a.selfPID, a.trk.gamePIDs(), a.runningSources())
}

func (a *App) KillProcess(key string) KillResult {
	for _, g := range a.GetProcesses() {
		if g.Key == key {
			if !g.Killable {
				return KillResult{Err: "Ce processus est protégé"}
			}
			return a.mon.platform.kill([]ProcGroup{g})
		}
	}
	return KillResult{Err: "Processus introuvable (déjà fermé ?)"}
}

// KillSuggested closes every program flagged as unnecessary.
func (a *App) KillSuggested() KillResult {
	return a.killSuggested(false)
}

func (a *App) killSuggested(bloatOnly bool) KillResult {
	var todo []ProcGroup
	for _, g := range a.GetProcesses() {
		if g.Suggest && g.Killable && (!bloatOnly || g.Kind == "bloat") {
			todo = append(todo, g)
		}
	}
	if len(todo) == 0 {
		return KillResult{}
	}
	return a.mon.platform.kill(todo)
}

func (a *App) RevealProcess(key string) {
	for _, g := range a.GetProcesses() {
		if g.Key == key && g.Path != "" {
			_ = revealFile(g.Path)
		}
	}
}

func (a *App) GetStartupItems() []StartupItem {
	items := a.mon.platform.startupItems()
	for _, it := range items {
		a.mon.allow(it.Path)
	}
	return items
}

func (a *App) SetStartupItem(id string, enabled bool) string {
	if err := a.mon.platform.setStartup(id, enabled); err != nil {
		return err.Error()
	}
	return ""
}

func (a *App) GetCleanup() []CleanItem { return a.mon.platform.cleanupInfo() }
func (a *App) Clean(id string) int64   { return a.mon.platform.clean(id) }

func (a *App) serveIcon(w http.ResponseWriter, r *http.Request) {
	p := r.URL.Query().Get("p")
	a.mon.mu.Lock()
	ok := a.mon.allowed[strings.ToLower(p)]
	b, cached := a.mon.icons[strings.ToLower(p)]
	a.mon.mu.Unlock()
	if !ok {
		http.NotFound(w, r)
		return
	}
	if !cached {
		b = a.mon.platform.icon(p)
		a.mon.mu.Lock()
		if len(a.mon.icons) > 600 {
			a.mon.icons = map[string][]byte{}
		}
		a.mon.icons[strings.ToLower(p)] = b
		a.mon.mu.Unlock()
	}
	if len(b) == 0 {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Cache-Control", "max-age=86400")
	_, _ = w.Write(b)
}
