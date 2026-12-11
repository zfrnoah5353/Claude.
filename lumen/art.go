package main

import (
	"bytes"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/color"
	_ "image/gif"
	"image/jpeg"
	"image/png"
	"io"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	_ "golang.org/x/image/bmp"
	"golang.org/x/image/draw"
	_ "golang.org/x/image/webp"
)

var artKinds = map[string]string{"cover": ".jpg", "hero": ".jpg", "logo": ".png", "blur": ".jpg"}

const (
	coverW, coverH = 360, 540
	heroMaxW       = 1920
	logoMaxW       = 800
)

type ArtManager struct {
	app       *App
	dir       string
	customDir string
	thumbDir  string
	client    *http.Client
	mu        sync.Mutex
	locks     map[string]*sync.Mutex
	sem       chan struct{}
}

func newArtManager(a *App) *ArtManager {
	m := &ArtManager{
		app:       a,
		dir:       filepath.Join(a.cacheDir, "art"),
		customDir: filepath.Join(a.dataDir, "custom-art"),
		thumbDir:  filepath.Join(a.cacheDir, "thumbs"),
		client:    &http.Client{Timeout: 12 * time.Second},
		locks:     map[string]*sync.Mutex{},
		sem:       make(chan struct{}, 6),
	}
	for _, d := range []string{m.dir, m.customDir, m.thumbDir} {
		_ = os.MkdirAll(d, 0o755)
	}
	return m
}

func (m *ArtManager) lock(key string) *sync.Mutex {
	m.mu.Lock()
	defer m.mu.Unlock()
	l, ok := m.locks[key]
	if !ok {
		l = &sync.Mutex{}
		m.locks[key] = l
	}
	return l
}

func (m *ArtManager) file(dir, id, kind string) string {
	return filepath.Join(dir, safeName(id)+"_"+kind+artKinds[kind])
}

// Get returns a local file for the art, fetching and resizing it if needed.
func (m *ArtManager) Get(g Game, kind string) string {
	if c := m.file(m.customDir, g.ID, kind); exists(c) {
		return c
	}
	p := m.file(m.dir, g.ID, kind)
	if exists(p) {
		return p
	}
	l := m.lock(g.ID + "|" + kind)
	l.Lock()
	defer l.Unlock()
	if exists(p) {
		return p
	}
	miss := p + ".miss"
	if st, err := os.Stat(miss); err == nil && time.Since(st.ModTime()) < 72*time.Hour {
		return ""
	}
	var img image.Image
	if kind == "blur" {
		src := m.Get(g, "hero")
		if src == "" {
			src = m.Get(g, "cover")
		}
		if src != "" {
			if s, err := decodeFile(src); err == nil {
				img = makeBlur(s)
			}
		}
	} else if src := m.fetch(g, kind); src != nil {
		img = processArt(src, kind)
	}
	if img == nil {
		_ = os.WriteFile(miss, nil, 0o644)
		return ""
	}
	if err := saveImage(p, img, kind); err != nil {
		return ""
	}
	return p
}

func (m *ArtManager) SetCustom(g Game, kind, src string) error {
	if _, ok := artKinds[kind]; !ok || kind == "blur" {
		return errors.New("type d'image inconnu")
	}
	img, err := decodeFile(src)
	if err != nil {
		return err
	}
	if err := saveImage(m.file(m.customDir, g.ID, kind), processArt(img, kind), kind); err != nil {
		return err
	}
	_ = os.Remove(m.file(m.dir, g.ID, "blur"))
	_ = os.Remove(m.file(m.dir, g.ID, "blur") + ".miss")
	return nil
}

func (m *ArtManager) Reset(id string) {
	for k := range artKinds {
		_ = os.Remove(m.file(m.customDir, id, k))
		_ = os.Remove(m.file(m.dir, id, k))
		_ = os.Remove(m.file(m.dir, id, k) + ".miss")
	}
}

func (m *ArtManager) ClearCache() {
	_ = os.RemoveAll(m.dir)
	_ = os.RemoveAll(m.thumbDir)
	_ = os.MkdirAll(m.dir, 0o755)
	_ = os.MkdirAll(m.thumbDir, 0o755)
}

func (m *ArtManager) ClearMisses() {
	files, _ := filepath.Glob(filepath.Join(m.dir, "*.miss"))
	for _, f := range files {
		_ = os.Remove(f)
	}
}

// ---------------------------------------------------------------- sources

func (m *ArtManager) fetch(g Game, kind string) image.Image {
	img := m.fetchStore(g, kind)
	if img == nil { // no store image: draw one from the app's own icon
		img = iconArtFor(g, kind)
	}
	return img
}

func (m *ArtManager) fetchStore(g Game, kind string) image.Image {
	s := m.app.store.Settings()
	if u := g.ArtURLs[kind]; u != "" && s.OnlineArt { // e.g. Epic Games store images
		if img := m.download(u, nil); img != nil {
			return img
		}
	}
	if g.Source == "apps" && g.SteamAppID == 0 { // launchers and tools: never borrow a game's art by name
		return nil
	}
	appid := g.SteamAppID
	if appid == 0 && s.OnlineArt {
		appid = m.lookupSteam(g.Name)
	}
	if appid > 0 {
		if img := m.localSteam(appid, kind); img != nil {
			return img
		}
		if s.OnlineArt {
			for _, u := range steamURLs(appid, kind) {
				if img := m.download(u, nil); img != nil {
					return img
				}
			}
		}
	}
	if s.OnlineArt && s.SteamGridDBKey != "" {
		if img := m.steamGridDB(g.Name, kind, s.SteamGridDBKey); img != nil {
			return img
		}
	}
	if appid > 0 && kind == "cover" {
		header := m.localSteam(appid, "header")
		if header == nil && s.OnlineArt {
			for _, u := range steamURLs(appid, "header") {
				if header = m.download(u, nil); header != nil {
					break
				}
			}
		}
		if header != nil {
			return composeCover(header)
		}
	}
	return nil
}

var steamFiles = map[string][]string{
	"cover":  {"library_600x900.jpg", "library_600x900_2x.jpg"},
	"hero":   {"library_hero.jpg"},
	"logo":   {"logo.png"},
	"header": {"header.jpg"},
}

func steamURLs(appid int, kind string) []string {
	var out []string
	for _, f := range steamFiles[kind][:1] {
		out = append(out,
			fmt.Sprintf("https://shared.cloudflare.steamstatic.com/store_item_assets/steam/apps/%d/%s", appid, f),
			fmt.Sprintf("https://cdn.cloudflare.steamstatic.com/steam/apps/%d/%s", appid, f),
			fmt.Sprintf("https://steamcdn-a.akamaihd.net/steam/apps/%d/%s", appid, f),
		)
	}
	return out
}

func (m *ArtManager) localSteam(appid int, kind string) image.Image {
	m.app.mu.RLock()
	steam := m.app.steamPath
	m.app.mu.RUnlock()
	if steam == "" {
		return nil
	}
	cache := filepath.Join(steam, "appcache", "librarycache")
	names := steamFiles[kind]
	for _, n := range names {
		if img, err := decodeFile(filepath.Join(cache, fmt.Sprintf("%d_%s", appid, n))); err == nil {
			return img
		}
	}
	// Newer Steam clients: librarycache/<appid>/[<hash>/]file
	root := filepath.Join(cache, fmt.Sprint(appid))
	var found string
	_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil || found != "" {
			return nil
		}
		if d.IsDir() {
			if strings.Count(strings.TrimPrefix(p, root), string(filepath.Separator)) > 2 {
				return filepath.SkipDir
			}
			return nil
		}
		for _, n := range names {
			if strings.EqualFold(d.Name(), n) {
				found = p
			}
		}
		return nil
	})
	if found != "" {
		if img, err := decodeFile(found); err == nil {
			return img
		}
	}
	return nil
}

func (m *ArtManager) get(u string, hdr map[string]string) ([]byte, error) {
	req, err := http.NewRequest("GET", u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) LumenLauncher/"+appVersion)
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	m.sem <- struct{}{}
	defer func() { <-m.sem }()
	resp, err := m.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("http %d", resp.StatusCode)
	}
	return io.ReadAll(io.LimitReader(resp.Body, 20<<20))
}

func (m *ArtManager) download(u string, hdr map[string]string) image.Image {
	b, err := m.get(u, hdr)
	if err != nil {
		return nil
	}
	img, _, err := image.Decode(bytes.NewReader(b))
	if err != nil {
		return nil
	}
	return img
}

// lookupSteam finds the Steam app id of a non-Steam game by exact name, to
// borrow its artwork. Results (and misses) are cached.
func (m *ArtManager) lookupSteam(name string) int {
	key := normName(name)
	if key == "" {
		return 0
	}
	var id int
	var ok bool
	m.app.store.Read(func(d *Data) { id, ok = d.ArtLookup[key] })
	if ok {
		if id < 0 {
			return 0
		}
		return id
	}
	l := m.lock("lookup|" + key)
	l.Lock()
	defer l.Unlock()
	m.app.store.Read(func(d *Data) { id, ok = d.ArtLookup[key] })
	if ok {
		return max(id, 0)
	}
	b, err := m.get("https://store.steampowered.com/api/storesearch/?l=english&cc=US&term="+url.QueryEscape(name), nil)
	if err != nil {
		return 0 // network problem: try again later
	}
	var res struct {
		Items []struct {
			ID   int    `json:"id"`
			Name string `json:"name"`
		} `json:"items"`
	}
	id = -1
	if json.Unmarshal(b, &res) == nil {
		for _, it := range res.Items {
			if normName(it.Name) == key {
				id = it.ID
				break
			}
		}
	}
	m.app.store.Update(func(d *Data) { d.ArtLookup[key] = id })
	return max(id, 0)
}

func (m *ArtManager) steamGridDB(name, kind, key string) image.Image {
	hdr := map[string]string{"Authorization": "Bearer " + key}
	nk := "sgdb:" + normName(name)
	var id int
	var ok bool
	m.app.store.Read(func(d *Data) { id, ok = d.ArtLookup[nk] })
	if !ok {
		b, err := m.get("https://www.steamgriddb.com/api/v2/search/autocomplete/"+url.PathEscape(name), hdr)
		if err != nil {
			return nil
		}
		var res struct {
			Data []struct {
				ID int `json:"id"`
			} `json:"data"`
		}
		id = -1
		if json.Unmarshal(b, &res) == nil && len(res.Data) > 0 {
			id = res.Data[0].ID
		}
		m.app.store.Update(func(d *Data) { d.ArtLookup[nk] = id })
	}
	if id <= 0 {
		return nil
	}
	ep := map[string]string{
		"cover": "grids/game/%d?dimensions=600x900,342x482,660x930",
		"hero":  "heroes/game/%d",
		"logo":  "logos/game/%d",
	}[kind]
	if ep == "" {
		return nil
	}
	b, err := m.get("https://www.steamgriddb.com/api/v2/"+fmt.Sprintf(ep, id), hdr)
	if err != nil {
		return nil
	}
	var res struct {
		Data []struct {
			URL string `json:"url"`
		} `json:"data"`
	}
	if json.Unmarshal(b, &res) != nil {
		return nil
	}
	for _, d := range res.Data[:min(3, len(res.Data))] {
		if img := m.download(d.URL, nil); img != nil {
			return img
		}
	}
	return nil
}

// ---------------------------------------------------------------- images

func decodeFile(p string) (image.Image, error) {
	f, err := os.Open(p)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	img, _, err := image.Decode(f)
	return img, err
}

func saveImage(p string, img image.Image, kind string) error {
	var buf bytes.Buffer
	var err error
	if artKinds[kind] == ".png" {
		err = (&png.Encoder{CompressionLevel: png.BestSpeed}).Encode(&buf, img)
	} else {
		err = jpeg.Encode(&buf, img, &jpeg.Options{Quality: 86})
	}
	if err != nil {
		return err
	}
	_ = os.MkdirAll(filepath.Dir(p), 0o755)
	tmp := p + ".tmp"
	if err := os.WriteFile(tmp, buf.Bytes(), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, p)
}

func processArt(src image.Image, kind string) image.Image {
	switch kind {
	case "cover":
		return fitCrop(src, coverW, coverH, draw.CatmullRom)
	case "hero":
		return scaleMaxW(src, heroMaxW)
	case "logo":
		return scaleMaxW(src, logoMaxW)
	}
	return src
}

func scaleMaxW(src image.Image, maxW int) image.Image {
	return scaleMaxWith(src, maxW, draw.CatmullRom)
}

func scaleMaxWith(src image.Image, maxW int, s draw.Scaler) image.Image {
	b := src.Bounds()
	if b.Dx() <= maxW {
		return src
	}
	h := b.Dy() * maxW / b.Dx()
	dst := image.NewRGBA(image.Rect(0, 0, maxW, h))
	s.Scale(dst, dst.Bounds(), src, b, draw.Src, nil)
	return dst
}

// fitCrop scales src to cover w×h and crops the center.
func fitCrop(src image.Image, w, h int, s draw.Scaler) *image.RGBA {
	b := src.Bounds()
	sw, sh := b.Dx(), b.Dy()
	var r image.Rectangle
	if sw*h > sh*w { // too wide
		cw := sh * w / h
		x := b.Min.X + (sw-cw)/2
		r = image.Rect(x, b.Min.Y, x+cw, b.Max.Y)
	} else {
		ch := sw * h / w
		y := b.Min.Y + (sh-ch)/2
		r = image.Rect(b.Min.X, y, b.Max.X, y+ch)
	}
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	s.Scale(dst, dst.Bounds(), src, r, draw.Src, nil)
	return dst
}

// makeBlur returns a tiny pre-blurred picture. The UI stretches it to fill
// the window, which costs nothing compared to a live CSS blur.
func makeBlur(src image.Image) image.Image {
	img := fitCrop(src, 160, 90, draw.ApproxBiLinear)
	for i := 0; i < 3; i++ {
		boxBlur(img, 5)
	}
	return img
}

func boxBlur(img *image.RGBA, r int) {
	w, h := img.Rect.Dx(), img.Rect.Dy()
	tmp := make([]uint8, len(img.Pix))
	pass := func(src, dst []uint8, horiz bool) {
		n, lines := w, h
		if !horiz {
			n, lines = h, w
		}
		for l := 0; l < lines; l++ {
			idx := func(i int) int {
				if i < 0 {
					i = 0
				}
				if i >= n {
					i = n - 1
				}
				if horiz {
					return l*img.Stride + i*4
				}
				return i*img.Stride + l*4
			}
			for c := 0; c < 3; c++ {
				sum := 0
				for i := -r; i <= r; i++ {
					sum += int(src[idx(i)+c])
				}
				for i := 0; i < n; i++ {
					dst[idx(i)+c] = uint8(sum / (2*r + 1))
					sum += int(src[idx(i+r+1)+c]) - int(src[idx(i-r)+c])
				}
			}
			for i := 0; i < n; i++ {
				dst[idx(i)+3] = 255
			}
		}
	}
	pass(img.Pix, tmp, true)
	pass(tmp, img.Pix, false)
}

// composeCover builds a portrait cover out of a wide Steam header.
func composeCover(header image.Image) image.Image {
	bg := fitCrop(header, coverW, coverH, draw.ApproxBiLinear)
	small := fitCrop(bg, coverW/6, coverH/6, draw.ApproxBiLinear)
	for i := 0; i < 2; i++ {
		boxBlur(small, 3)
	}
	draw.BiLinear.Scale(bg, bg.Bounds(), small, small.Bounds(), draw.Src, nil)
	shade := image.NewUniform(color.RGBA{0, 0, 0, 110})
	draw.Draw(bg, bg.Bounds(), shade, image.Point{}, draw.Over)
	hb := header.Bounds()
	fh := hb.Dy() * coverW / hb.Dx()
	y := (coverH - fh) / 2
	draw.CatmullRom.Scale(bg, image.Rect(0, y, coverW, y+fh), header, hb, draw.Src, nil)
	return bg
}

// ---------------------------------------------------------------- captures

type Capture struct {
	Path   string `json:"path"`
	Name   string `json:"name"`
	Source string `json:"source"`
	Time   int64  `json:"time"`
	Size   int64  `json:"size"`
	Video  bool   `json:"video"`
}

var imageExt = map[string]bool{".png": true, ".jpg": true, ".jpeg": true, ".webp": true, ".bmp": true}
var videoExt = map[string]bool{".mp4": true, ".webm": true, ".mov": true, ".mkv": true}

func (a *App) ListCaptures() []Capture {
	a.waitScan()
	a.mu.RLock()
	roots := append([]captureRoot(nil), a.roots...)
	a.mu.RUnlock()
	seen := map[string]bool{}
	var out []Capture
	addDir := func(label, dir string) {
		entries, err := os.ReadDir(dir)
		if err != nil {
			return
		}
		for _, e := range entries {
			if e.IsDir() {
				continue
			}
			ext := strings.ToLower(filepath.Ext(e.Name()))
			if (!imageExt[ext] && !videoExt[ext]) || strings.Contains(strings.ToLower(e.Name()), clipTmpTag) {
				continue
			}
			p := filepath.Join(dir, e.Name())
			if seen[strings.ToLower(p)] {
				continue
			}
			seen[strings.ToLower(p)] = true
			info, err := e.Info()
			if err != nil {
				continue
			}
			out = append(out, Capture{Path: p, Name: e.Name(), Source: label, Time: info.ModTime().Unix(), Size: info.Size(), Video: videoExt[ext]})
		}
	}
	for _, r := range roots {
		if !r.Deep {
			addDir(r.Label, r.Dir)
			continue
		}
		subs, _ := os.ReadDir(r.Dir)
		for _, s := range subs {
			if s.IsDir() && !strings.EqualFold(s.Name(), "Captures") {
				addDir(r.Label, filepath.Join(r.Dir, s.Name()))
			}
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Time > out[j].Time })
	if len(out) > 240 {
		out = out[:240]
	}
	return out
}

func (a *App) allowedFile(p string) bool {
	if p == "" || !filepath.IsAbs(p) {
		return false
	}
	ext := strings.ToLower(filepath.Ext(p))
	if !imageExt[ext] && !videoExt[ext] {
		return false
	}
	clean := strings.ToLower(filepath.Clean(p))
	a.mu.RLock()
	defer a.mu.RUnlock()
	for _, r := range a.roots {
		root := strings.ToLower(filepath.Clean(r.Dir)) + string(filepath.Separator)
		if strings.HasPrefix(clean, root) {
			return true
		}
	}
	return false
}

func (a *App) serveThumb(w http.ResponseWriter, r *http.Request) {
	p := r.URL.Query().Get("p")
	if !a.allowedFile(p) || videoExt[strings.ToLower(filepath.Ext(p))] {
		http.NotFound(w, r)
		return
	}
	st, err := os.Stat(p)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	h := sha1.Sum([]byte(fmt.Sprintf("%s|%d|%d", p, st.ModTime().UnixNano(), st.Size())))
	tp := filepath.Join(a.art.thumbDir, hex.EncodeToString(h[:])+".jpg")
	if !exists(tp) {
		l := a.art.lock("thumb|" + tp)
		l.Lock()
		if !exists(tp) {
			img, err := decodeFile(p)
			if err != nil {
				l.Unlock()
				http.NotFound(w, r)
				return
			}
			_ = saveImage(tp, scaleMaxWith(img, 480, draw.ApproxBiLinear), "cover")
		}
		l.Unlock()
	}
	w.Header().Set("Cache-Control", "max-age=31536000, immutable")
	http.ServeFile(w, r, tp)
}
