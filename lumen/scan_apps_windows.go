//go:build windows

package main

import (
	"os"
	"path/filepath"
	"sort"
	"strings"

	"golang.org/x/sys/windows"
)

// ---------------------------------------------------------------- apps & launchers
//
// Everything you may want to open from Lumen besides the games: the store launchers
// (Steam, Epic Games, CurseForge…), the usual gaming tools, and every program you put
// on your Desktop (your own apps too). Each gets a picture drawn from its icon.

type knownApp struct {
	name  string
	names []string // shortcut names (lower case) that mean this app
	paths []string // where the program usually lives
}

func knownApps() []knownApp {
	pf := envDir("ProgramFiles", `C:\Program Files`)
	pf86 := envDir("ProgramFiles(x86)", `C:\Program Files (x86)`)
	local, roaming := os.Getenv("LOCALAPPDATA"), os.Getenv("APPDATA")
	steam := steamPath()
	return []knownApp{
		{"Steam", []string{"steam"}, []string{filepath.Join(steam, "steam.exe"), filepath.Join(pf86, `Steam\steam.exe`)}},
		{"Epic Games Launcher", []string{"epic games launcher", "epic games"}, []string{filepath.Join(pf86, `Epic Games\Launcher\Portal\Binaries\Win64\EpicGamesLauncher.exe`), filepath.Join(pf86, `Epic Games\Launcher\Portal\Binaries\Win32\EpicGamesLauncher.exe`)}},
		{"Riot Client", []string{"riot client"}, []string{`C:\Riot Games\Riot Client\RiotClientServices.exe`}},
		{"Battle.net", []string{"battle.net"}, []string{filepath.Join(pf86, `Battle.net\Battle.net Launcher.exe`), filepath.Join(pf86, `Battle.net\Battle.net.exe`)}},
		{"EA app", []string{"ea app", "ea"}, []string{filepath.Join(pf, `Electronic Arts\EA Desktop\EA Desktop\EALauncher.exe`), filepath.Join(pf, `Electronic Arts\EA Desktop\EA Desktop\EADesktop.exe`)}},
		{"Ubisoft Connect", []string{"ubisoft connect"}, []string{filepath.Join(pf86, `Ubisoft\Ubisoft Game Launcher\UbisoftConnect.exe`), filepath.Join(pf86, `Ubisoft\Ubisoft Game Launcher\upc.exe`)}},
		{"GOG Galaxy", []string{"gog galaxy"}, []string{filepath.Join(pf86, `GOG Galaxy\GalaxyClient.exe`)}},
		{"Rockstar Games Launcher", []string{"rockstar games launcher"}, []string{filepath.Join(pf, `Rockstar Games\Launcher\Launcher.exe`)}},
		{"CurseForge", []string{"curseforge"}, []string{filepath.Join(local, `Programs\CurseForge Windows\CurseForge.exe`), filepath.Join(pf, `CurseForge Windows\CurseForge.exe`)}},
		{"Modrinth App", []string{"modrinth app", "modrinth"}, []string{filepath.Join(local, `Modrinth App\Modrinth App.exe`), filepath.Join(pf, `Modrinth App\Modrinth App.exe`)}},
		{"Prism Launcher", []string{"prism launcher"}, []string{filepath.Join(local, `Programs\PrismLauncher\prismlauncher.exe`)}},
		{"Lunar Client", []string{"lunar client"}, []string{filepath.Join(local, `Programs\lunarclient\Lunar Client.exe`)}},
		{"Discord", []string{"discord"}, []string{filepath.Join(local, `Discord\Update.exe`)}},
		{"Medal", []string{"medal"}, []string{filepath.Join(local, `Medal\Medal.exe`)}},
		{"Outplayed", []string{"outplayed"}, nil},
		{"Overwolf", []string{"overwolf"}, []string{filepath.Join(pf86, `Overwolf\OverwolfLauncher.exe`)}},
		{"NVIDIA App", []string{"nvidia app"}, []string{filepath.Join(pf, `NVIDIA Corporation\NVIDIA App\CEF\NVIDIA App.exe`)}},
		{"Steelseries GG", []string{"steelseries gg"}, []string{filepath.Join(pf, `SteelSeries\GG\SteelSeriesGG.exe`)}},
		{"Spotify", []string{"spotify"}, []string{filepath.Join(roaming, `Spotify\Spotify.exe`)}},
		{"OBS Studio", []string{"obs studio"}, []string{filepath.Join(pf, `obs-studio\bin\64bit\obs64.exe`)}},
		{"Wallpaper Engine", []string{"wallpaper engine"}, nil},
	}
}

var appSkipWords = []string{"uninstall", "désinstall", "desinstall", "readme", "lisez", "help", "aide", "website", "site web", "manual", "manuel", "support", "release notes", "license", "licence", "safe mode"}

type shortcut struct{ name, path, target, icon string }

func appShortcuts() (desktop, menu []shortcut) {
	read := func(dir string, depth int, url bool) []shortcut {
		var out []shortcut
		root := strings.Count(filepath.Clean(dir), string(filepath.Separator))
		_ = filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
			if err != nil {
				return nil
			}
			if d.IsDir() {
				if strings.Count(p, string(filepath.Separator))-root > depth {
					return filepath.SkipDir
				}
				return nil
			}
			ext := strings.ToLower(filepath.Ext(p))
			name := strings.TrimSpace(strings.TrimSuffix(d.Name(), filepath.Ext(d.Name())))
			switch {
			case ext == ".lnk":
				t := lnkTarget(p)
				out = append(out, shortcut{name: name, path: p, target: t, icon: t})
			case ext == ".url" && url:
				out = append(out, shortcut{name: name, path: p, target: urlFileTarget(p), icon: urlIconFile(p)})
			}
			return nil
		})
		return out
	}
	for _, id := range []*windows.KNOWNFOLDERID{windows.FOLDERID_Desktop, windows.FOLDERID_PublicDesktop} {
		if d, err := windows.KnownFolderPath(id, 0); err == nil {
			desktop = append(desktop, read(d, 0, true)...)
		}
	}
	for _, id := range []*windows.KNOWNFOLDERID{windows.FOLDERID_Programs, windows.FOLDERID_CommonPrograms} {
		if d, err := windows.KnownFolderPath(id, 0); err == nil {
			menu = append(menu, read(d, 2, false)...)
		}
	}
	return
}

// urlIconFile reads IconFile= from an Internet Shortcut.
func urlIconFile(path string) string {
	b, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(string(b), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(strings.ToLower(line), "iconfile=") {
			return line[9:]
		}
	}
	return ""
}

func scanApps(games []Game) (out []Game, info SourceInfo) {
	info = SourceInfo{ID: "apps", Name: "Applis & launchers"}
	defer func() { // a broken shortcut must never take Lumen down
		if recover() != nil {
			out = nil
		}
	}()
	gameNames := map[string]bool{}
	var gameDirs []string
	for _, g := range games {
		gameNames[normName(g.Name)] = true
		if g.InstallDir != "" {
			gameDirs = append(gameDirs, strings.ToLower(filepath.Clean(g.InstallDir))+string(filepath.Separator))
		}
	}
	self, _ := os.Executable()
	self = strings.ToLower(self)
	inGameDir := func(t string) bool {
		t = strings.ToLower(t)
		for _, d := range gameDirs {
			if strings.HasPrefix(t, d) {
				return true
			}
		}
		return false
	}
	skipName := func(n string) bool {
		l := strings.ToLower(n)
		for _, w := range appSkipWords {
			if strings.Contains(l, w) {
				return true
			}
		}
		return n == "" || gameNames[normName(n)] || normName(n) == "lumen"
	}
	seenName, seenTarget := map[string]bool{}, map[string]bool{}
	add := func(name, launch, args, icon, target string) {
		key := normName(name)
		t := strings.ToLower(target)
		if key == "" || seenName[key] || (t != "" && seenTarget[t]) {
			return
		}
		seenName[key] = true
		if t != "" {
			seenTarget[t] = true
		}
		out = append(out, Game{ID: "app:" + key, Name: name, Source: "apps", Exe: launch, Args: args, Icon: icon})
	}
	desktop, menu := appShortcuts()
	known := knownApps()
	match := func(n string) *knownApp {
		l := strings.ToLower(n)
		for i := range known {
			for _, k := range known[i].names {
				if l == k {
					return &known[i]
				}
			}
		}
		return nil
	}
	// 1. the launchers and tools Lumen knows, found through their shortcut or their usual folder
	for _, k := range known {
		if gameNames[normName(k.name)] {
			continue
		}
		done := false
		for _, s := range append(append([]shortcut{}, menu...), desktop...) {
			if m := match(s.name); m != nil && m.name == k.name && !strings.EqualFold(filepath.Ext(s.path), ".url") {
				add(k.name, s.path, "", s.icon, s.target)
				done = true
				break
			}
		}
		if done {
			continue
		}
		for _, p := range k.paths {
			if p != "" && exists(p) && !gameNames[normName(k.name)] {
				args := ""
				icon := p
				if k.name == "Discord" { // Update.exe starts the newest Discord
					args = "--processStart Discord.exe"
					if m, _ := filepath.Glob(filepath.Join(filepath.Dir(p), "app-*", "Discord.exe")); len(m) > 0 {
						sort.Strings(m)
						icon = m[len(m)-1]
					}
				}
				add(k.name, p, args, icon, p)
				break
			}
		}
	}
	// 2. every program on the Desktop (your own apps, tools…), except games already in the library
	for _, s := range desktop {
		if skipName(s.name) {
			continue
		}
		ext := strings.ToLower(filepath.Ext(s.path))
		if ext == ".url" {
			if strings.HasPrefix(strings.ToLower(s.target), "steam://") || strings.HasPrefix(strings.ToLower(s.target), "com.epicgames") {
				continue // store game shortcuts: those are games
			}
			if !strings.Contains(s.target, "://") {
				continue
			}
		} else {
			if s.target == "" || !strings.EqualFold(filepath.Ext(s.target), ".exe") || inGameDir(s.target) || strings.ToLower(s.target) == self {
				continue
			}
		}
		add(s.name, s.path, "", s.icon, s.target)
	}
	sort.Slice(out, func(i, j int) bool { return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name) })
	info.Found, info.Count = len(out) > 0, len(out)
	return out, info
}
