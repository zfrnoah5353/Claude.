package main

import (
	"context"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"html"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// ---------------------------------------------------------------- game page details (Steam store, cached)

type Shot struct {
	Thumb string `json:"thumb"`
	Full  string `json:"full"`
}

type GameDetails struct {
	AppID      int      `json:"appId"`
	About      string   `json:"about"`
	Developers []string `json:"developers"`
	Publishers []string `json:"publishers"`
	Release    string   `json:"release"`
	Genres     []string `json:"genres"`
	Shots      []Shot   `json:"shots"`
	Website    string   `json:"website"`
	Metacritic int      `json:"metacritic"`
	At         int64    `json:"at"`
}

var tagRe = regexp.MustCompile(`<[^>]*>`)

func cleanText(s string) string {
	s = tagRe.ReplaceAllString(s, " ")
	s = html.UnescapeString(s)
	return strings.Join(strings.Fields(s), " ")
}

// GetDetails returns the description, credits and screenshots of a game.
// Steam games use their own id; other games borrow the Steam page of the same name.
func (a *App) GetDetails(id string) GameDetails {
	g, ok := a.findGame(id)
	if !ok || g.Source == "apps" {
		return GameDetails{}
	}
	dir := filepath.Join(a.cacheDir, "details")
	_ = os.MkdirAll(dir, 0o755)
	p := filepath.Join(dir, safeName(id)+".json")
	var cached GameDetails
	if b, err := os.ReadFile(p); err == nil && json.Unmarshal(b, &cached) == nil {
		if time.Since(time.Unix(cached.At, 0)) < 14*24*time.Hour {
			return cached
		}
	}
	s := a.store.Settings()
	if !s.OnlineArt {
		return cached
	}
	appid := g.SteamAppID
	if appid == 0 {
		appid = a.art.lookupSteam(g.Name)
	}
	if appid <= 0 {
		d := GameDetails{At: time.Now().Unix()}
		if b, err := json.Marshal(d); err == nil {
			_ = os.WriteFile(p, b, 0o644)
		}
		return d
	}
	d, err := a.fetchDetails(appid)
	if err != nil {
		if cached.AppID != 0 {
			return cached
		}
		return GameDetails{AppID: appid}
	}
	if b, err := json.Marshal(d); err == nil {
		_ = os.WriteFile(p, b, 0o644)
	}
	return d
}

func (a *App) fetchDetails(appid int) (GameDetails, error) {
	u := fmt.Sprintf("https://store.steampowered.com/api/appdetails?appids=%d&l=french&cc=FR", appid)
	b, err := a.art.get(u, nil)
	if err != nil {
		return GameDetails{}, err
	}
	var raw map[string]struct {
		Success bool `json:"success"`
		Data    struct {
			Short       string   `json:"short_description"`
			Developers  []string `json:"developers"`
			Publishers  []string `json:"publishers"`
			Website     string   `json:"website"`
			ReleaseDate struct {
				Date string `json:"date"`
			} `json:"release_date"`
			Genres []struct {
				Description string `json:"description"`
			} `json:"genres"`
			Screenshots []struct {
				Thumb string `json:"path_thumbnail"`
				Full  string `json:"path_full"`
			} `json:"screenshots"`
			Metacritic struct {
				Score int `json:"score"`
			} `json:"metacritic"`
		} `json:"data"`
	}
	if err := json.Unmarshal(b, &raw); err != nil {
		return GameDetails{}, err
	}
	r, ok := raw[fmt.Sprint(appid)]
	if !ok || !r.Success {
		return GameDetails{AppID: appid, At: time.Now().Unix()}, nil
	}
	d := GameDetails{
		AppID: appid, About: cleanText(r.Data.Short), Developers: r.Data.Developers, Publishers: r.Data.Publishers,
		Release: r.Data.ReleaseDate.Date, Website: r.Data.Website, Metacritic: r.Data.Metacritic.Score, At: time.Now().Unix(),
	}
	for _, gn := range r.Data.Genres {
		if len(d.Genres) < 4 {
			d.Genres = append(d.Genres, gn.Description)
		}
	}
	for _, sc := range r.Data.Screenshots {
		if len(d.Shots) < 12 {
			d.Shots = append(d.Shots, Shot{Thumb: sc.Thumb, Full: sc.Full})
		}
	}
	return d, nil
}

// steamImageURL accepts only images from Steam's own servers.
func steamImageURL(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" {
		return false
	}
	h := strings.ToLower(u.Hostname())
	for _, ok := range []string{".steamstatic.com", ".akamaihd.net", ".steampowered.com"} {
		if strings.HasSuffix(h, ok) {
			return true
		}
	}
	return false
}

// SetWallpaper uses a store screenshot as the game's background image.
func (a *App) SetWallpaper(id, src string) bool {
	g, ok := a.findGame(id)
	if !ok || !steamImageURL(src) {
		return false
	}
	img := a.art.download(src, nil)
	if img == nil {
		runtime.EventsEmit(a.ctx, "toast", "Image indisponible, réessaie plus tard")
		return false
	}
	if err := saveImage(a.art.file(a.art.customDir, g.ID, "hero"), processArt(img, "hero"), "hero"); err != nil {
		return false
	}
	_ = os.Remove(a.art.file(a.art.dir, g.ID, "blur"))
	a.store.Update(func(d *Data) {
		d.CustomArt[id+"|hero"] = true
		d.ArtVersion[id]++
	})
	a.emitState()
	return true
}

// ResetWallpaper goes back to the official background image.
func (a *App) ResetWallpaper(id string) {
	_ = os.Remove(a.art.file(a.art.customDir, id, "hero"))
	_ = os.Remove(a.art.file(a.art.dir, id, "blur"))
	a.store.Update(func(d *Data) {
		delete(d.CustomArt, id+"|hero")
		d.ArtVersion[id]++
	})
	a.emitState()
}

// ---------------------------------------------------------------- video thumbnails (ffmpeg, if installed)

func (a *App) serveVideoThumb(w http.ResponseWriter, r *http.Request) {
	p := r.URL.Query().Get("p")
	if !a.allowedFile(p) || !videoExt[strings.ToLower(filepath.Ext(p))] {
		http.NotFound(w, r)
		return
	}
	st, err := os.Stat(p)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	h := sha1.Sum([]byte(fmt.Sprintf("v|%s|%d|%d", p, st.ModTime().UnixNano(), st.Size())))
	tp := filepath.Join(a.art.thumbDir, hex.EncodeToString(h[:])+".jpg")
	if !exists(tp) {
		if !a.clips.ensureFFmpeg(false) {
			http.NotFound(w, r)
			return
		}
		a.clips.mu.Lock()
		ff := a.clips.ff
		a.clips.mu.Unlock()
		l := a.art.lock("vthumb|" + tp)
		l.Lock()
		if !exists(tp) {
			a.art.sem <- struct{}{}
			ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
			for _, ss := range []string{"2", "0"} {
				cmd := exec.CommandContext(ctx, ff, "-hide_banner", "-nostdin", "-v", "error", "-y", "-ss", ss, "-i", p,
					"-frames:v", "1", "-vf", "scale=480:-2", "-q:v", "4", tp)
				hideCmd(cmd)
				if cmd.Run() == nil && exists(tp) {
					break
				}
			}
			cancel()
			<-a.art.sem
		}
		l.Unlock()
		if !exists(tp) {
			http.NotFound(w, r)
			return
		}
	}
	w.Header().Set("Cache-Control", "max-age=31536000, immutable")
	http.ServeFile(w, r, tp)
}
