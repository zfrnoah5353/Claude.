package main

import (
	"image"
	"os"
	"testing"
)

func TestVDF(t *testing.T) {
	v := parseVDF(`"libraryfolders"
{
	"0"
	{
		"path"		"C:\\Program Files (x86)\\Steam"
		"apps" { "730" "123" }
	}
	"1" { "path" "D:\\SteamLibrary" }
}`)
	lf := v.Get("libraryfolders")
	if got := lf.Get("0").Str("path"); got != `C:\Program Files (x86)\Steam` {
		t.Fatalf("path = %q", got)
	}
	if len(lf.Keys()) != 2 || lf.Get("1").Str("PATH") != `D:\SteamLibrary` {
		t.Fatal("keys", lf.Keys())
	}
	m := parseVDF(`"AppState" { "appid" "730" "name" "Counter-Strike 2" "StateFlags" "4" "installdir" "Counter-Strike Global Offensive" "SizeOnDisk" "35000000000" }`)
	if m.Get("AppState").Str("name") != "Counter-Strike 2" {
		t.Fatal("appstate")
	}
	lc := parseVDF(`"UserLocalConfigStore" { "Software" { "Valve" { "Steam" { "apps" { "730" { "LastPlayed" "1700000000" "Playtime" "600" } } } } } }`)
	if lc.Get("UserLocalConfigStore").Get("Software").Get("Valve").Get("Steam").Get("Apps").Get("730").Str("Playtime") != "600" {
		t.Fatal("localconfig")
	}
}

func TestMatchers(t *testing.T) {
	ms := buildMatchers([]Game{{ID: "a", InstallDir: "/games/X"}, {ID: "r", ProcNames: []string{"RobloxPlayerBeta.exe", `\runtime\java`}}})
	if len(ms) != 2 || ms[0].dir != "/games/x/" || ms[1].names[0] != "robloxplayerbeta.exe" || ms[1].subs[0] != `\runtime\java` {
		t.Fatalf("%+v", ms)
	}
	if safeInstallDir(`/home`) != "" || safeInstallDir(`/games/Foo`) == "" {
		t.Fatal("safeInstallDir")
	}
}

func TestArtOnline(t *testing.T) {
	if os.Getenv("LUMEN_NET") == "" {
		t.Skip("set LUMEN_NET=1")
	}
	dir := t.TempDir()
	if d := os.Getenv("LUMEN_KEEP"); d != "" {
		dir = d
	}
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("XDG_CACHE_HOME", dir)
	a := NewApp()
	g := Game{ID: "steam:1145350", Name: "Hades II", SteamAppID: 1145350}
	for _, k := range []string{"cover", "hero", "logo", "blur"} {
		p := a.art.Get(g, k)
		if p == "" {
			t.Fatalf("no %s", k)
		}
		f, _ := os.Open(p)
		cfg, _, err := image.DecodeConfig(f)
		f.Close()
		st, _ := os.Stat(p)
		t.Logf("%s %dx%d %d bytes err=%v", k, cfg.Width, cfg.Height, st.Size(), err)
	}
	// Non-Steam game: artwork borrowed through the store search.
	if id := a.art.lookupSteam("Hollow Knight"); id != 367520 {
		t.Fatalf("lookup = %d", id)
	}
	if id := a.art.lookupSteam("VALORANT"); id != 0 {
		t.Logf("VALORANT lookup = %d", id)
	}
	// Header-only fallback composes a portrait cover.
	g2 := Game{ID: "x", Name: "zz", SteamAppID: 10}
	t.Logf("old game cover: %q", a.art.Get(g2, "cover"))
}

func TestLnkTargetBroken(t *testing.T) {
	dir := t.TempDir()
	for i, b := range [][]byte{nil, {1, 2, 3}, append(append([]byte{0x4c, 0, 0, 0}, make([]byte, 0x10)...), append([]byte{0x02, 0, 0, 0}, make([]byte, 0x34)...)...)} {
		p := dir + "/x" + string(rune('a'+i)) + ".lnk"
		_ = os.WriteFile(p, b, 0o644)
		_ = lnkTarget(p) // must not panic
	}
	b := make([]byte, 0x4c+8)
	b[0] = 0x4c
	b[0x14] = 0x02 // HasLinkInfo, LinkInfo too small
	b[0x4c] = 8
	_ = os.WriteFile(dir+"/small.lnk", b, 0o644)
	if lnkTarget(dir+"/small.lnk") != "" {
		t.Fatal("tiny LinkInfo should give no target")
	}
}
