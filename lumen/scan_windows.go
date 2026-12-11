//go:build windows

package main

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"golang.org/x/sys/windows/registry"
)

func regString(root registry.Key, path, name string) string {
	k, err := registry.OpenKey(root, path, registry.QUERY_VALUE)
	if err != nil {
		return ""
	}
	defer k.Close()
	v, _, err := k.GetStringValue(name)
	if err != nil {
		return ""
	}
	return v
}

func regSubkeys(root registry.Key, path string) []string {
	k, err := registry.OpenKey(root, path, registry.ENUMERATE_SUB_KEYS)
	if err != nil {
		return nil
	}
	defer k.Close()
	names, _ := k.ReadSubKeyNames(-1)
	return names
}

func envDir(name, fallback string) string {
	if v := os.Getenv(name); v != "" {
		return v
	}
	return fallback
}

func scanAll() scanResult {
	var r scanResult
	add := func(games []Game, info SourceInfo) {
		info.Count = len(games)
		info.Found = info.Found || len(games) > 0
		r.Games = append(r.Games, games...)
		r.Sources = append(r.Sources, info)
	}
	sg, si, sp := scanSteam()
	r.SteamPath = sp
	add(sg, si)
	add(scanEpic())
	add(scanRiot())
	add(scanRoblox())
	add(scanBattleNet())
	add(scanGOG())
	add(scanUbisoft())
	add(scanMinecraft())
	add(scanApps(r.Games))
	return r
}

// ---------------------------------------------------------------- Steam

var steamToolIDs = map[int]bool{
	228980: true, 1070560: true, 1391110: true, 1628350: true, 1493710: true,
	2180100: true, 1826330: true, 1161040: true, 2348590: true, 2805730: true,
	961940: true, 1054830: true, 1113280: true, 1245040: true, 1420170: true,
	1580130: true, 1887720: true, 2230260: true, 858280: true, 930400: true,
}

func isSteamTool(id int, name string) bool {
	if steamToolIDs[id] {
		return true
	}
	l := strings.ToLower(name)
	return strings.Contains(l, "redistributable") || strings.HasPrefix(l, "proton ") ||
		strings.Contains(l, "steam linux runtime") || strings.HasPrefix(l, "steamworks") ||
		strings.Contains(l, "dedicated server") || l == "steamvr" || strings.Contains(l, " sdk")
}

func steamPath() string {
	p := regString(registry.CURRENT_USER, `Software\Valve\Steam`, "SteamPath")
	if p == "" {
		p = regString(registry.LOCAL_MACHINE, `SOFTWARE\WOW6432Node\Valve\Steam`, "InstallPath")
	}
	if p == "" {
		p = filepath.Join(envDir("ProgramFiles(x86)", `C:\Program Files (x86)`), "Steam")
	}
	return filepath.Clean(filepath.FromSlash(p))
}

type steamUse struct{ playtime, last int64 }

func steamLocalConfig(steam string) map[int]steamUse {
	out := map[int]steamUse{}
	files, _ := filepath.Glob(filepath.Join(steam, "userdata", "*", "config", "localconfig.vdf"))
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		apps := parseVDF(string(b)).Get("UserLocalConfigStore").Get("Software").Get("Valve").Get("Steam").Get("apps")
		for _, k := range apps.Keys() {
			id, err := strconv.Atoi(k)
			if err != nil {
				continue
			}
			a := apps.Get(k)
			pt, _ := strconv.ParseInt(a.Str("Playtime"), 10, 64)
			lp, _ := strconv.ParseInt(a.Str("LastPlayed"), 10, 64)
			cur := out[id]
			if pt*60 > cur.playtime {
				cur.playtime = pt * 60
			}
			if lp > cur.last {
				cur.last = lp
			}
			out[id] = cur
		}
	}
	return out
}

func scanSteam() ([]Game, SourceInfo, string) {
	info := SourceInfo{ID: "steam", Name: "Steam"}
	steam := steamPath()
	if !isDir(steam) {
		return nil, info, ""
	}
	info.Found, info.Path = true, steam
	libs := []string{steam}
	if b, err := os.ReadFile(filepath.Join(steam, "steamapps", "libraryfolders.vdf")); err == nil {
		lf := parseVDF(string(b)).Get("libraryfolders")
		for _, k := range lf.Keys() {
			p := lf.Get(k).Str("path")
			if p == "" {
				p = lf.Str(k)
			}
			if p != "" && strings.ContainsAny(p, `:\/`) {
				libs = append(libs, filepath.Clean(filepath.FromSlash(p)))
			}
		}
	}
	use := steamLocalConfig(steam)
	seenLib := map[string]bool{}
	seenApp := map[int]bool{}
	var games []Game
	for _, lib := range libs {
		key := strings.ToLower(lib)
		if seenLib[key] {
			continue
		}
		seenLib[key] = true
		manifests, _ := filepath.Glob(filepath.Join(lib, "steamapps", "appmanifest_*.acf"))
		for _, m := range manifests {
			b, err := os.ReadFile(m)
			if err != nil {
				continue
			}
			st := parseVDF(string(b)).Get("AppState")
			id, _ := strconv.Atoi(st.Str("appid"))
			name := st.Str("name")
			if id == 0 || name == "" || seenApp[id] || isSteamTool(id, name) {
				continue
			}
			flags, _ := strconv.Atoi(st.Str("StateFlags"))
			if flags != 0 && flags&4 == 0 {
				continue
			}
			seenApp[id] = true
			size, _ := strconv.ParseInt(st.Str("SizeOnDisk"), 10, 64)
			dir := filepath.Join(lib, "steamapps", "common", st.Str("installdir"))
			u := use[id]
			games = append(games, Game{
				ID: fmt.Sprintf("steam:%d", id), Name: name, Source: "steam",
				InstallDir: dir, URI: fmt.Sprintf("steam://rungameid/%d", id),
				Size: size, SteamAppID: id,
				ImportedPlaytime: u.playtime, ImportedLastPlayed: u.last,
			})
		}
	}
	return games, info, steam
}

// ---------------------------------------------------------------- Epic

type epicManifest struct {
	DisplayName          string
	InstallLocation      string
	LaunchExecutable     string
	CatalogNamespace     string
	CatalogItemId        string
	AppName              string
	MainGameAppName      string
	InstallSize          int64
	BIsIncompleteInstall bool `json:"bIsIncompleteInstall"`
	AppCategories        []string
}

func scanEpic() ([]Game, SourceInfo) {
	info := SourceInfo{ID: "epic", Name: "Epic Games"}
	dir := regString(registry.LOCAL_MACHINE, `SOFTWARE\WOW6432Node\Epic Games\EpicGamesLauncher`, "AppDataPath")
	if dir != "" {
		dir = filepath.Join(dir, "Manifests")
	} else {
		dir = filepath.Join(envDir("ProgramData", `C:\ProgramData`), "Epic", "EpicGamesLauncher", "Data", "Manifests")
	}
	if !isDir(dir) {
		return nil, info
	}
	info.Found, info.Path = true, dir
	images := epicCatalogImages(filepath.Join(filepath.Dir(dir), "Catalog", "catcache.bin"))
	files, _ := filepath.Glob(filepath.Join(dir, "*.item"))
	var games []Game
	seen := map[string]bool{}
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		var m epicManifest
		if json.Unmarshal(b, &m) != nil || m.AppName == "" || m.BIsIncompleteInstall {
			continue
		}
		if m.MainGameAppName != "" && m.MainGameAppName != m.AppName {
			continue // DLC
		}
		skip := false
		for _, c := range m.AppCategories {
			if c == "engines" || c == "plugins" || c == "digitalextras" {
				skip = true
			}
		}
		if skip || seen[m.AppName] || !isDir(m.InstallLocation) {
			continue
		}
		seen[m.AppName] = true
		uri := fmt.Sprintf("com.epicgames.launcher://apps/%s%%3A%s%%3A%s?action=launch&silent=true",
			m.CatalogNamespace, m.CatalogItemId, m.AppName)
		g := Game{
			ID: "epic:" + m.AppName, Name: m.DisplayName, Source: "epic",
			InstallDir: filepath.Clean(m.InstallLocation), URI: uri, Size: m.InstallSize,
			ArtURLs: images[m.CatalogItemId],
		}
		if m.LaunchExecutable != "" {
			g.Icon = filepath.Join(m.InstallLocation, filepath.FromSlash(m.LaunchExecutable))
		}
		games = append(games, g)
	}
	return games, info
}

// epicCatalogImages reads the launcher's catalog cache (base64 JSON): catalog item id -> store images.
func epicCatalogImages(path string) map[string]map[string]string {
	out := map[string]map[string]string{}
	raw, err := os.ReadFile(path)
	if err != nil {
		return out
	}
	b, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(raw)))
	if err != nil {
		return out
	}
	var items []struct {
		ID        string `json:"id"`
		KeyImages []struct {
			Type string `json:"type"`
			URL  string `json:"url"`
		} `json:"keyImages"`
	}
	if json.Unmarshal(b, &items) != nil {
		return out
	}
	pick := map[string][]string{
		"cover": {"DieselGameBoxTall", "OfferImageTall", "DieselStoreFrontTall"},
		"hero":  {"DieselGameBox", "OfferImageWide", "DieselStoreFrontWide", "Featured"},
		"logo":  {"DieselGameBoxLogo"},
	}
	for _, it := range items {
		have := map[string]string{}
		for _, k := range it.KeyImages {
			if strings.HasPrefix(k.URL, "https://") && have[k.Type] == "" {
				have[k.Type] = k.URL
			}
		}
		m := map[string]string{}
		for kind, types := range pick {
			for _, t := range types {
				if u := have[t]; u != "" {
					m[kind] = u
					break
				}
			}
		}
		if len(m) > 0 {
			out[it.ID] = m
		}
	}
	return out
}

// ---------------------------------------------------------------- Riot

var riotNames = map[string]struct {
	name  string
	procs []string
}{
	"valorant":          {"VALORANT", []string{"valorant-win64-shipping.exe"}},
	"league_of_legends": {"League of Legends", []string{"league of legends.exe"}},
	"bacon":             {"Legends of Runeterra", []string{"lor.exe"}},
	"lion":              {"2XKO", nil},
}

var riotPathRe = regexp.MustCompile(`product_install_full_path:\s*"?([^"\r\n]+)"?`)

func scanRiot() ([]Game, SourceInfo) {
	info := SourceInfo{ID: "riot", Name: "Riot Games"}
	base := filepath.Join(envDir("ProgramData", `C:\ProgramData`), "Riot Games")
	var client string
	if b, err := os.ReadFile(filepath.Join(base, "RiotClientInstalls.json")); err == nil {
		var m map[string]interface{}
		if json.Unmarshal(b, &m) == nil {
			for _, k := range []string{"rc_default", "rc_live", "rc_beta"} {
				if s, ok := m[k].(string); ok && exists(s) {
					client = filepath.Clean(filepath.FromSlash(s))
					break
				}
			}
		}
	}
	if client == "" {
		return nil, info
	}
	info.Found, info.Path = true, filepath.Dir(client)
	dirs, _ := os.ReadDir(filepath.Join(base, "Metadata"))
	var games []Game
	for _, d := range dirs {
		if !d.IsDir() {
			continue
		}
		full := d.Name()
		product, patch, ok := strings.Cut(full, ".")
		if !ok || product == "riot_client" {
			continue
		}
		b, err := os.ReadFile(filepath.Join(base, "Metadata", full, full+".product_settings.yaml"))
		if err != nil {
			continue
		}
		mm := riotPathRe.FindStringSubmatch(string(b))
		if mm == nil {
			continue
		}
		dir := filepath.Clean(filepath.FromSlash(strings.TrimSpace(mm[1])))
		if !isDir(dir) {
			continue
		}
		meta, known := riotNames[product]
		name := meta.name
		if !known {
			name = strings.ReplaceAll(product, "_", " ")
		}
		if patch != "live" {
			name += " (" + patch + ")"
		}
		games = append(games, Game{
			ID: "riot:" + full, Name: name, Source: "riot", InstallDir: dir,
			Exe: client, Args: fmt.Sprintf("--launch-product=%s --launch-patchline=%s", product, patch),
			ProcNames: meta.procs, Icon: filepath.Join(base, "Metadata", full, full+".ico"),
		})
	}
	return games, info
}

// ---------------------------------------------------------------- Roblox

func scanRoblox() ([]Game, SourceInfo) {
	info := SourceInfo{ID: "roblox", Name: "Roblox"}
	local := os.Getenv("LOCALAPPDATA")
	var cands []string
	for _, d := range []string{
		filepath.Join(local, "Roblox", "Versions"),
		filepath.Join(local, "Bloxstrap", "Versions"),
		filepath.Join(local, "Fishstrap", "Versions"),
		filepath.Join(envDir("ProgramFiles(x86)", `C:\Program Files (x86)`), "Roblox", "Versions"),
		filepath.Join(envDir("ProgramFiles", `C:\Program Files`), "Roblox", "Versions"),
	} {
		m, _ := filepath.Glob(filepath.Join(d, "*", "RobloxPlayerBeta.exe"))
		cands = append(cands, m...)
	}
	var best string
	var bestT int64
	for _, c := range cands {
		if st, err := os.Stat(c); err == nil && st.ModTime().Unix() > bestT {
			best, bestT = c, st.ModTime().Unix()
		}
	}
	g := Game{ID: "roblox", Name: "Roblox", Source: "roblox", ProcNames: []string{"robloxplayerbeta.exe"}}
	switch {
	case best != "":
		g.Exe = best
		info.Path = filepath.Dir(filepath.Dir(best))
	case regString(registry.CURRENT_USER, `Software\Classes\roblox-player\shell\open\command`, "") != "":
		g.URI = "roblox-player:"
	default:
		return nil, info
	}
	info.Found = true
	return []Game{g}, info
}

// ---------------------------------------------------------------- Battle.net

var bnetCodes = []struct{ prefix, code string }{
	{"Overwatch", "Pro"}, {"World of Warcraft", "WoW"}, {"Diablo IV", "Fen"},
	{"Diablo III", "D3"}, {"Diablo II", "OSI"}, {"Diablo Immortal", "ANBS"},
	{"Hearthstone", "WTCG"}, {"Heroes of the Storm", "Hero"}, {"StarCraft II", "S2"},
	{"StarCraft", "S1"}, {"Warcraft III", "W3"}, {"Call of Duty", "Auks"},
	{"Crash Bandicoot", "WLBY"},
}

func uninstallEntries() []map[string]string {
	var out []map[string]string
	for _, root := range []struct {
		k registry.Key
		p string
	}{
		{registry.LOCAL_MACHINE, `SOFTWARE\WOW6432Node\Microsoft\Windows\CurrentVersion\Uninstall`},
		{registry.LOCAL_MACHINE, `SOFTWARE\Microsoft\Windows\CurrentVersion\Uninstall`},
		{registry.CURRENT_USER, `Software\Microsoft\Windows\CurrentVersion\Uninstall`},
	} {
		for _, sk := range regSubkeys(root.k, root.p) {
			k, err := registry.OpenKey(root.k, root.p+`\`+sk, registry.QUERY_VALUE)
			if err != nil {
				continue
			}
			e := map[string]string{"key": sk}
			for _, n := range []string{"DisplayName", "Publisher", "InstallLocation", "DisplayIcon"} {
				e[n], _, _ = k.GetStringValue(n)
			}
			k.Close()
			out = append(out, e)
		}
	}
	return out
}

func scanBattleNet() ([]Game, SourceInfo) {
	info := SourceInfo{ID: "battlenet", Name: "Battle.net"}
	entries := uninstallEntries()
	client := filepath.Join(envDir("ProgramFiles(x86)", `C:\Program Files (x86)`), "Battle.net", "Battle.net.exe")
	for _, e := range entries {
		if e["DisplayName"] == "Battle.net" && e["InstallLocation"] != "" {
			if c := filepath.Join(e["InstallLocation"], "Battle.net.exe"); exists(c) {
				client = c
			}
		}
	}
	if !exists(client) {
		return nil, info
	}
	info.Found, info.Path = true, filepath.Dir(client)
	var games []Game
	seen := map[string]bool{}
	for _, e := range entries {
		name := e["DisplayName"]
		if !strings.Contains(e["Publisher"], "Blizzard") || name == "" || name == "Battle.net" || seen[name] {
			continue
		}
		dir := e["InstallLocation"]
		if dir == "" || !isDir(dir) {
			continue
		}
		seen[name] = true
		g := Game{ID: "bnet:" + normName(name), Name: name, Source: "battlenet", InstallDir: filepath.Clean(dir), Exe: client}
		for _, c := range bnetCodes {
			if strings.HasPrefix(name, c.prefix) {
				g.Args = fmt.Sprintf(`--exec="launch %s"`, c.code)
				break
			}
		}
		games = append(games, g)
	}
	return games, info
}

// ---------------------------------------------------------------- GOG

func scanGOG() ([]Game, SourceInfo) {
	info := SourceInfo{ID: "gog", Name: "GOG Galaxy"}
	base := `SOFTWARE\WOW6432Node\GOG.com\Games`
	var games []Game
	for _, id := range regSubkeys(registry.LOCAL_MACHINE, base) {
		k, err := registry.OpenKey(registry.LOCAL_MACHINE, base+`\`+id, registry.QUERY_VALUE)
		if err != nil {
			continue
		}
		get := func(n string) string { v, _, _ := k.GetStringValue(n); return v }
		name, exe, path, wd, dep := get("gameName"), get("exe"), get("path"), get("workingDir"), get("dependsOn")
		k.Close()
		if name == "" || exe == "" || dep != "" || !exists(exe) {
			continue
		}
		if wd == "" {
			wd = filepath.Dir(exe)
		}
		games = append(games, Game{ID: "gog:" + id, Name: name, Source: "gog", InstallDir: filepath.Clean(path), Exe: exe, WorkDir: wd})
	}
	if len(games) > 0 {
		info.Found = true
	}
	return games, info
}

// ---------------------------------------------------------------- Ubisoft

func scanUbisoft() ([]Game, SourceInfo) {
	info := SourceInfo{ID: "ubisoft", Name: "Ubisoft Connect"}
	base := `SOFTWARE\WOW6432Node\Ubisoft\Launcher\Installs`
	var games []Game
	for _, id := range regSubkeys(registry.LOCAL_MACHINE, base) {
		dir := regString(registry.LOCAL_MACHINE, base+`\`+id, "InstallDir")
		if dir == "" {
			continue
		}
		dir = filepath.Clean(filepath.FromSlash(dir))
		if !isDir(dir) {
			continue
		}
		games = append(games, Game{ID: "ubi:" + id, Name: filepath.Base(dir), Source: "ubisoft",
			InstallDir: dir, URI: "uplay://launch/" + id + "/0"})
	}
	if len(games) > 0 {
		info.Found = true
	}
	return games, info
}

// ---------------------------------------------------------------- Minecraft

func scanMinecraft() ([]Game, SourceInfo) {
	info := SourceInfo{ID: "minecraft", Name: "Minecraft"}
	for _, p := range []string{
		`C:\XboxGames\Minecraft Launcher\Content\Minecraft.exe`,
		filepath.Join(envDir("ProgramFiles(x86)", `C:\Program Files (x86)`), "Minecraft Launcher", "MinecraftLauncher.exe"),
		filepath.Join(envDir("ProgramFiles", `C:\Program Files`), "Minecraft Launcher", "MinecraftLauncher.exe"),
	} {
		if exists(p) {
			info.Found, info.Path = true, filepath.Dir(p)
			return []Game{{ID: "minecraft", Name: "Minecraft", Source: "minecraft", Exe: p,
				ProcNames: []string{`\runtime\java-runtime`, "minecraft.windows.exe"}}}, info
		}
	}
	return nil, info
}

// ---------------------------------------------------------------- captures

func captureRoots(steam string) []captureRoot {
	var roots []captureRoot
	if p, err := knownFolder("pictures"); err == nil {
		roots = append(roots, captureRoot{Label: "Captures Windows", Dir: filepath.Join(p, "Screenshots")})
	}
	if v, err := knownFolder("videos"); err == nil {
		roots = append(roots, captureRoot{Label: "Xbox Game Bar", Dir: filepath.Join(v, "Captures")})
		roots = append(roots, captureRoot{Label: "NVIDIA", Dir: v, Deep: true})
	}
	if steam != "" {
		dirs, _ := filepath.Glob(filepath.Join(steam, "userdata", "*", "760", "remote", "*", "screenshots"))
		sort.Strings(dirs)
		for _, d := range dirs {
			roots = append(roots, captureRoot{Label: "Steam", Dir: d})
		}
	}
	return roots
}
