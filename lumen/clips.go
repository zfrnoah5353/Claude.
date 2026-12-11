package main

// Clips légers: watches the clip folders (Outplayed, NVIDIA, Medal…) and
// re-encodes every finished clip to AV1 (or HEVC) so it takes far less space.
// Never while a game runs, always checked with ffprobe before the original
// goes to the Recycle Bin.

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

const (
	clipTmpTag     = ".lumen-tmp"
	clipKeepSuffix = "_leger"
	clipMinSize    = 512 << 10 // ignore anything under 512 Ko
	clipMaxShort   = 1440      // never above 1440p, never upscaled
	clipMaxFPS     = 60
)

var clipStableFor = 30 * time.Second // size must not move for that long

var clipExt = map[string]bool{".mp4": true, ".mkv": true, ".mov": true}

// ClipRecord remembers one processed file so it is never compressed twice.
type ClipRecord struct {
	Name   string `json:"name"`
	Path   string `json:"path"`
	Size   int64  `json:"size"` // size of the file now at Path
	Before int64  `json:"before"`
	After  int64  `json:"after"`
	At     int64  `json:"at"`
	Enc    string `json:"enc,omitempty"`
	Note   string `json:"note,omitempty"` // "" ok, "light" already small, "kept" original kept, "error: …"
}

type ClipFolder struct {
	Path   string `json:"path"`
	Label  string `json:"label"`
	Exists bool   `json:"exists"`
	Extra  bool   `json:"extra"`
}

type ClipJob struct {
	Name    string  `json:"name"`
	Path    string  `json:"path"`
	Pct     float64 `json:"pct"`
	Size    int64   `json:"size"`
	Started int64   `json:"started"`
}

type ClipStatus struct {
	FFmpeg     string       `json:"ffmpeg"`
	FFError    string       `json:"ffError"`
	Encoder    string       `json:"encoder"`
	EncLabel   string       `json:"encLabel"`
	Folders    []ClipFolder `json:"folders"`
	Queue      int          `json:"queue"`
	Current    *ClipJob     `json:"current"`
	Paused     string       `json:"paused"`
	BulkActive bool         `json:"bulkActive"`
	BulkTotal  int          `json:"bulkTotal"`
	BulkDone   int          `json:"bulkDone"`
	BulkSaved  int64        `json:"bulkSaved"`
	Saved      int64        `json:"saved"`
	Count      int          `json:"count"`
	Recent     []ClipRecord `json:"recent"`
	LastError  string       `json:"lastError"`
}

type clipWatch struct {
	size  int64
	since time.Time
}

type clipManager struct {
	a    *App
	wake chan struct{}

	mu       sync.Mutex
	ff, fp   string
	ffErr    string
	ffAt     time.Time
	enc      *clipEncoder
	encErr   string
	watch    map[string]*clipWatch
	queue    []string
	queued   map[string]bool
	cur      *ClipJob
	cancel   context.CancelFunc
	paused   string
	lastErr  string
	bulk     bool
	bulkSet  map[string]bool
	bulkTot  int
	bulkDone int
	bulkSave int64
}

func newClipManager(a *App) *clipManager {
	return &clipManager{a: a, wake: make(chan struct{}, 1), watch: map[string]*clipWatch{}, queued: map[string]bool{}}
}

func (m *clipManager) poke() {
	select {
	case m.wake <- struct{}{}:
	default:
	}
}

// ---------------------------------------------------------------- folders

var defaultClipDirs = []struct{ rel, label string }{
	{`Overwolf\Outplayed`, "Outplayed"},
	{"NVIDIA", "NVIDIA"},
	{"Medal", "Medal"},
	{"SteelSeries Moments", "SteelSeries Moments"},
	{"Discord Clips", "Discord"},
	{"Captures", "Captures Windows"},
}

func (m *clipManager) folders() []ClipFolder {
	var out []ClipFolder
	seen := map[string]bool{}
	add := func(p, label string, extra bool) {
		k := strings.ToLower(filepath.Clean(p))
		if p == "" || seen[k] {
			return
		}
		seen[k] = true
		st, err := os.Stat(p)
		out = append(out, ClipFolder{Path: p, Label: label, Exists: err == nil && st.IsDir(), Extra: extra})
	}
	if v := videosDir(); v != "" {
		for _, d := range defaultClipDirs {
			add(filepath.Join(v, filepath.FromSlash(strings.ReplaceAll(d.rel, `\`, "/"))), d.label, false)
		}
	}
	for _, p := range m.a.store.Settings().ClipFolders {
		add(p, filepath.Base(p), true)
	}
	return out
}

func isClipCandidate(name string) bool {
	lower := strings.ToLower(name)
	if !clipExt[filepath.Ext(lower)] || strings.Contains(lower, clipTmpTag) {
		return false
	}
	return !strings.HasSuffix(strings.TrimSuffix(lower, filepath.Ext(lower)), clipKeepSuffix)
}

// walk lists the video files of every existing folder (3 levels deep: Outplayed
// and NVIDIA sort clips by game).
func (m *clipManager) walk(fn func(path string, info fs.FileInfo)) {
	for _, f := range m.folders() {
		if !f.Exists {
			continue
		}
		root := filepath.Clean(f.Path)
		depth0 := strings.Count(root, string(filepath.Separator))
		_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return nil
			}
			if d.IsDir() {
				if p != root && (strings.HasPrefix(d.Name(), ".") || strings.Count(p, string(filepath.Separator))-depth0 > 3) {
					return filepath.SkipDir
				}
				return nil
			}
			if strings.Contains(strings.ToLower(d.Name()), clipTmpTag) {
				m.mu.Lock()
				busy := m.cur != nil
				m.mu.Unlock()
				if !busy { // left over by a crash or an interrupted job
					_ = os.Remove(p)
				}
				return nil
			}
			if !isClipCandidate(d.Name()) {
				return nil
			}
			if info, err := d.Info(); err == nil && info.Size() >= clipMinSize {
				fn(p, info)
			}
			return nil
		})
	}
}

func (m *clipManager) isDone(path string, size int64) bool {
	var rec ClipRecord
	var ok bool
	m.a.store.Read(func(d *Data) { rec, ok = d.ClipsDone[strings.ToLower(path)] })
	return ok && rec.Size == size
}

// ---------------------------------------------------------------- ffmpeg

func (m *clipManager) ensureFFmpeg(force bool) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.ff != "" && !force {
		return true
	}
	if !force && time.Since(m.ffAt) < time.Minute {
		return m.ff != ""
	}
	m.ffAt = time.Now()
	ff, fp := findFFmpeg()
	if ff == "" {
		m.ff, m.fp = "", ""
		m.ffErr = "ffmpeg introuvable. Installe-le avec : winget install Gyan.FFmpeg"
		return false
	}
	m.ff, m.fp, m.ffErr = ff, fp, ""
	m.enc, m.encErr = nil, ""
	return true
}

func findFFmpeg() (string, string) {
	pair := func(ff string) (string, string) {
		if ff == "" {
			return "", ""
		}
		fp := filepath.Join(filepath.Dir(ff), "ffprobe"+filepath.Ext(ff))
		if _, err := os.Stat(fp); err != nil {
			if p, err := exec.LookPath("ffprobe"); err == nil {
				fp = p
			} else {
				return "", ""
			}
		}
		return ff, fp
	}
	if p, err := exec.LookPath("ffmpeg"); err == nil {
		if a, b := pair(p); a != "" {
			return a, b
		}
	}
	for _, c := range ffmpegCandidates() {
		if st, err := os.Stat(c); err == nil && !st.IsDir() {
			if a, b := pair(c); a != "" {
				return a, b
			}
		}
	}
	// WinGet keeps each package in its own folder: …\WinGet\Packages\Gyan.FFmpeg_…\ffmpeg-7.1-full_build\bin\ffmpeg.exe
	var found []string
	for _, root := range wingetRoots() {
		depth0 := strings.Count(filepath.Clean(root), string(filepath.Separator))
		_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return nil
			}
			if d.IsDir() {
				if strings.Count(p, string(filepath.Separator))-depth0 > 4 {
					return filepath.SkipDir
				}
				return nil
			}
			if strings.EqualFold(d.Name(), "ffmpeg.exe") {
				found = append(found, p)
			}
			return nil
		})
	}
	sort.Sort(sort.Reverse(sort.StringSlice(found))) // newest version first
	for _, f := range found {
		if a, b := pair(f); a != "" {
			return a, b
		}
	}
	return "", ""
}

type clipEncoder struct {
	Name  string
	Label string
	CUDA  bool
}

var clipEncoders = []clipEncoder{
	{"av1_nvenc", "AV1 · NVIDIA", true},
	{"hevc_nvenc", "HEVC · NVIDIA", true},
	{"av1_qsv", "AV1 · Intel", false},
	{"hevc_qsv", "HEVC · Intel", false},
	{"av1_amf", "AV1 · AMD", false},
	{"hevc_amf", "HEVC · AMD", false},
	{"libsvtav1", "AV1 · processeur", false},
}

// clipCQ: Léger / Équilibré / Beau. AV1 numbers come from the tests on an RTX 4070;
// HEVC needs lower values for the same look; QSV/AMF AV1 use a 0-255 scale.
func clipCQ(enc, quality string) int {
	i, ok := map[string]int{"light": 0, "balanced": 1, "beautiful": 2}[quality]
	if !ok {
		i = 1
	}
	av1 := [3]int{38, 34, 28}
	hevc := [3]int{32, 28, 23}
	switch enc {
	case "hevc_nvenc", "hevc_qsv", "hevc_amf":
		return hevc[i]
	case "av1_qsv", "av1_amf":
		return av1[i] * 4
	}
	return av1[i]
}

func clipVideoArgs(enc, quality string) []string {
	q := strconv.Itoa(clipCQ(enc, quality))
	switch enc {
	case "av1_nvenc":
		return []string{"-c:v", enc, "-preset", "p5", "-tune", "hq", "-rc", "vbr", "-cq", q, "-b:v", "0"}
	case "hevc_nvenc":
		return []string{"-c:v", enc, "-preset", "p5", "-tune", "hq", "-rc", "vbr", "-cq", q, "-b:v", "0", "-tag:v", "hvc1"}
	case "av1_qsv":
		return []string{"-c:v", enc, "-preset", "slower", "-global_quality", q}
	case "hevc_qsv":
		return []string{"-c:v", enc, "-preset", "slower", "-global_quality", q, "-tag:v", "hvc1"}
	case "av1_amf":
		return []string{"-c:v", enc, "-usage", "transcoding", "-quality", "quality", "-rc", "cqp", "-qp_i", q, "-qp_p", q}
	case "hevc_amf":
		return []string{"-c:v", enc, "-usage", "transcoding", "-quality", "quality", "-rc", "cqp", "-qp_i", q, "-qp_p", q, "-tag:v", "hvc1"}
	default:
		return []string{"-c:v", "libsvtav1", "-preset", "8", "-crf", q, "-pix_fmt", "yuv420p"}
	}
}

// encoder returns the first encoder that really works on this PC (tested once
// on a tiny generated clip with the exact settings used for real clips).
func (m *clipManager) encoder() (*clipEncoder, error) {
	m.mu.Lock()
	ff, enc, encErr := m.ff, m.enc, m.encErr
	m.mu.Unlock()
	if enc != nil {
		return enc, nil
	}
	if encErr != "" {
		return nil, errors.New(encErr)
	}
	want := os.Getenv("LUMEN_CLIP_ENCODER") // tests only
	for i := range clipEncoders {
		e := clipEncoders[i]
		if want != "" && e.Name != want {
			continue
		}
		args := []string{"-hide_banner", "-loglevel", "error", "-f", "lavfi", "-i", "testsrc2=s=1280x720:r=30:d=0.4"}
		args = append(args, clipVideoArgs(e.Name, "balanced")...)
		args = append(args, "-f", "null", "-")
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		cmd := exec.CommandContext(ctx, ff, args...)
		hideCmd(cmd)
		err := cmd.Run()
		cancel()
		if err == nil {
			m.mu.Lock()
			m.enc = &e
			m.mu.Unlock()
			return &e, nil
		}
	}
	m.mu.Lock()
	m.encErr = "Aucun encodeur vidéo ne fonctionne avec ce ffmpeg (ni NVIDIA, ni Intel, ni AMD, ni SVT-AV1)."
	m.mu.Unlock()
	return nil, errors.New(m.encErr)
}

// ---------------------------------------------------------------- probe

type probeInfo struct {
	Duration float64
	Width    int
	Height   int
	FPS      float64
	Audio    int
	Video    bool
}

func (m *clipManager) probe(ctx context.Context, path string) (probeInfo, error) {
	var pi probeInfo
	cmd := exec.CommandContext(ctx, m.fp, "-v", "error", "-print_format", "json", "-show_format", "-show_streams", path)
	hideCmd(cmd)
	out, err := cmd.Output()
	if err != nil {
		return pi, fmt.Errorf("ffprobe ne peut pas lire le fichier")
	}
	var r struct {
		Format struct {
			Duration string `json:"duration"`
		} `json:"format"`
		Streams []struct {
			Type   string `json:"codec_type"`
			Width  int    `json:"width"`
			Height int    `json:"height"`
			Avg    string `json:"avg_frame_rate"`
			Real   string `json:"r_frame_rate"`
			Disp   struct {
				Pic int `json:"attached_pic"`
			} `json:"disposition"`
		} `json:"streams"`
	}
	if json.Unmarshal(out, &r) != nil {
		return pi, errors.New("réponse de ffprobe illisible")
	}
	pi.Duration, _ = strconv.ParseFloat(r.Format.Duration, 64)
	for _, s := range r.Streams {
		switch s.Type {
		case "video":
			if pi.Video || s.Disp.Pic == 1 {
				continue
			}
			pi.Video, pi.Width, pi.Height = true, s.Width, s.Height
			pi.FPS = parseRate(s.Avg)
			if pi.FPS <= 0 {
				pi.FPS = parseRate(s.Real)
			}
		case "audio":
			pi.Audio++
		}
	}
	return pi, nil
}

func parseRate(s string) float64 {
	a, b, ok := strings.Cut(s, "/")
	n, _ := strconv.ParseFloat(a, 64)
	if !ok {
		return n
	}
	d, _ := strconv.ParseFloat(b, 64)
	if d == 0 {
		return 0
	}
	return n / d
}

// ---------------------------------------------------------------- loop

func (m *clipManager) loop(ctx context.Context) {
	m.a.store.Update(func(d *Data) {
		if d.ClipsBaseline == 0 { // only clips recorded from now on are "new"
			d.ClipsBaseline = time.Now().Unix()
		}
	})
	t := time.NewTicker(10 * time.Second)
	defer t.Stop()
	for {
		m.tick(ctx)
		select {
		case <-ctx.Done():
			m.stopCurrent()
			return
		case <-t.C:
		case <-m.wake:
		}
	}
}

func (m *clipManager) gameRunning() string {
	for id := range m.a.trk.running() {
		if g, ok := m.a.findGame(id); ok {
			return g.Name
		}
		return "un jeu"
	}
	return ""
}

func (m *clipManager) tick(ctx context.Context) {
	if handedOff.Load() { // the interface is closing for game mode: the watcher takes over
		return
	}
	s := m.a.store.Settings()
	m.mu.Lock()
	bulk := m.bulk
	m.mu.Unlock()
	if !s.ClipsAuto && !bulk {
		m.mu.Lock()
		m.paused = ""
		m.mu.Unlock()
		return
	}
	if !m.ensureFFmpeg(false) {
		return
	}
	var baseline int64
	m.a.store.Read(func(d *Data) { baseline = d.ClipsBaseline })
	now := time.Now()
	seen := map[string]bool{}
	pendingBulk := 0
	m.walk(func(p string, info fs.FileInfo) {
		key := strings.ToLower(p)
		seen[key] = true
		m.mu.Lock()
		inBulk := m.bulkSet[key]
		queued := m.queued[key]
		w := m.watch[key]
		if w == nil || w.size != info.Size() {
			w = &clipWatch{size: info.Size(), since: now}
			m.watch[key] = w
		}
		m.mu.Unlock()
		if queued || (!inBulk && (!s.ClipsAuto || info.ModTime().Unix() < baseline)) {
			return
		}
		if m.isDone(p, info.Size()) {
			return
		}
		if inBulk {
			pendingBulk++
		}
		// Finished = size steady for 30 s (old files: not touched for 10 min) and no
		// program still has it open for writing.
		steady := now.Sub(w.since) >= clipStableFor || now.Sub(info.ModTime()) > 10*time.Minute
		if !steady || fileBusy(p) {
			return
		}
		m.mu.Lock()
		if !m.queued[key] {
			m.queued[key] = true
			m.queue = append(m.queue, p)
		}
		m.mu.Unlock()
	})
	m.mu.Lock()
	for k := range m.watch {
		if !seen[k] {
			delete(m.watch, k)
		}
	}
	if m.bulk && pendingBulk == 0 && len(m.queue) == 0 && m.cur == nil {
		m.bulkDone = m.bulkTot // everything left was finished, deleted or skipped
	}
	m.mu.Unlock()
	m.startNext(ctx)
}

func (m *clipManager) startNext(ctx context.Context) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.cur != nil {
		return
	}
	if len(m.queue) == 0 {
		m.paused = ""
		if m.bulk && m.bulkDone >= m.bulkTot {
			m.bulk, m.bulkSet = false, nil
		}
		return
	}
	if g := m.gameRunning(); g != "" {
		m.paused = g
		return
	}
	m.paused = ""
	p := m.queue[0]
	m.queue = m.queue[1:]
	jctx, cancel := context.WithCancel(ctx)
	m.cur = &ClipJob{Name: filepath.Base(p), Path: p, Started: time.Now().Unix()}
	m.cancel = cancel
	go m.run(jctx, p)
	go m.guard(jctx)
}

// guard stops the encode as soon as a game starts; the clip goes back to the
// front of the queue.
func (m *clipManager) guard(ctx context.Context) {
	t := time.NewTicker(3 * time.Second)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			if g := m.gameRunning(); g != "" {
				m.mu.Lock()
				m.paused = g
				if m.cur != nil {
					m.queue = append([]string{m.cur.Path}, m.queue...)
				}
				c := m.cancel
				m.mu.Unlock()
				if c != nil {
					c()
				}
				return
			}
		}
	}
}

func (m *clipManager) run(ctx context.Context, p string) {
	rec, err := m.process(ctx, p)
	m.mu.Lock()
	key := strings.ToLower(p)
	interrupted := ctx.Err() != nil
	if !interrupted || m.paused == "" { // paused by a game: stays queued (already re-added)
		delete(m.queued, key)
	}
	if m.bulkSet[key] && !interrupted {
		m.bulkDone++
		if rec != nil && rec.Before > rec.After && rec.Note == "" {
			m.bulkSave += rec.Before - rec.After
		}
	}
	if err != nil && !interrupted {
		m.lastErr = filepath.Base(p) + " : " + err.Error()
	}
	m.cur, m.cancel = nil, nil
	m.mu.Unlock()
	if m.a.ctx != nil && rec != nil {
		runtime.EventsEmit(m.a.ctx, "clipdone", rec)
	}
	m.poke()
}

func (m *clipManager) stopCurrent() {
	m.mu.Lock()
	c := m.cancel
	m.mu.Unlock()
	if c != nil {
		c()
	}
}

// ---------------------------------------------------------------- one clip

func (m *clipManager) process(ctx context.Context, src string) (*ClipRecord, error) {
	st, err := os.Stat(src)
	if err != nil {
		return nil, err
	}
	if m.isDone(src, st.Size()) {
		return nil, nil
	}
	s := m.a.store.Settings()
	fail := func(err error) (*ClipRecord, error) {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		rec := ClipRecord{Name: filepath.Base(src), Path: src, Size: st.Size(), Before: st.Size(), After: st.Size(), At: time.Now().Unix(), Note: "error: " + err.Error()}
		m.remember(rec, src)
		return &rec, err
	}
	enc, err := m.encoder()
	if err != nil {
		return nil, err // not the clip's fault: retried later
	}
	in, err := m.probe(ctx, src)
	if err != nil {
		return fail(err)
	}
	if !in.Video || in.Duration <= 0 {
		return fail(errors.New("pas de piste vidéo"))
	}

	ext := filepath.Ext(src)
	base := strings.TrimSuffix(src, ext)
	tmp := base + clipTmpTag + ".mp4"
	defer os.Remove(tmp)

	try := func(cuda bool) error {
		args := []string{"-hide_banner", "-nostdin", "-y", "-loglevel", "error", "-progress", "pipe:1", "-nostats"}
		if cuda {
			args = append(args, "-hwaccel", "cuda", "-hwaccel_output_format", "cuda")
		}
		args = append(args, "-i", src, "-map", "0:v:0", "-map", "0:a?", "-map_metadata", "0")
		args = append(args, clipVideoArgs(enc.Name, s.ClipQuality)...)
		short := min(in.Width, in.Height)
		if short > clipMaxShort {
			size := fmt.Sprintf("-2:%d", clipMaxShort)
			if in.Height > in.Width {
				size = fmt.Sprintf("%d:-2", clipMaxShort)
			}
			if cuda {
				args = append(args, "-vf", "scale_cuda="+size)
			} else {
				args = append(args, "-vf", "scale="+size)
			}
		}
		if in.FPS > clipMaxFPS+0.5 {
			args = append(args, "-r", strconv.Itoa(clipMaxFPS))
		}
		args = append(args, "-c:a", "libopus", "-b:a", "96k", "-movflags", "+faststart", tmp)
		return m.encode(ctx, args, in.Duration)
	}
	err = try(enc.CUDA)
	if err != nil && enc.CUDA && ctx.Err() == nil {
		err = try(false) // the GPU could not decode this file: decode on the CPU, still encode on the GPU
	}
	if err != nil {
		return fail(err)
	}

	// Check the result before touching the original.
	out, err := m.probe(ctx, tmp)
	if err != nil {
		return fail(errors.New("le fichier compressé est illisible"))
	}
	if !out.Video || math.Abs(out.Duration-in.Duration) > 1.0 {
		return fail(fmt.Errorf("durée différente (%.1f s au lieu de %.1f s)", out.Duration, in.Duration))
	}
	if out.Audio != in.Audio {
		return fail(fmt.Errorf("%d pistes audio au lieu de %d", out.Audio, in.Audio))
	}
	if err := m.decodeCheck(ctx, tmp); err != nil {
		return fail(err)
	}
	ost, err := os.Stat(tmp)
	if err != nil {
		return fail(err)
	}
	rec := ClipRecord{Name: filepath.Base(src), Before: st.Size(), After: ost.Size(), At: time.Now().Unix(), Enc: enc.Label}
	if ost.Size() >= st.Size()*9/10 { // less than 10 % saved: not worth it, keep the original
		rec.Path, rec.Size, rec.After, rec.Note = src, st.Size(), st.Size(), "light"
		m.remember(rec, src)
		return &rec, nil
	}

	final := base + ".mp4"
	if s.ClipKeepOriginals {
		final = base + clipKeepSuffix + ".mp4"
	} else {
		if err := recycle(src); err != nil {
			return fail(fmt.Errorf("impossible de mettre l'original à la Corbeille : %v", err))
		}
		if _, err := os.Stat(final); err == nil { // a .mkv original next to an .mp4 with the same name
			final = base + clipKeepSuffix + ".mp4"
		}
	}
	if err := os.Rename(tmp, final); err != nil {
		return fail(err)
	}
	_ = os.Chtimes(final, st.ModTime(), st.ModTime()) // keeps the clip at its place in date-sorted galleries
	rec.Path, rec.Size = final, ost.Size()
	if s.ClipKeepOriginals {
		rec.Note = "kept"
		m.remember(ClipRecord{Name: filepath.Base(src), Path: src, Size: st.Size(), Before: st.Size(), After: st.Size(), At: rec.At, Note: "original"}, src)
	}
	m.remember(rec, final)
	return &rec, nil
}

func (m *clipManager) encode(ctx context.Context, args []string, dur float64) error {
	cmd := exec.CommandContext(ctx, m.ff, args...)
	hideCmd(cmd) // hidden window, low priority
	var stderr strings.Builder
	cmd.Stderr = &stderr
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	sc := bufio.NewScanner(stdout)
	for sc.Scan() {
		k, v, ok := strings.Cut(sc.Text(), "=")
		if !ok || (k != "out_time_us" && k != "out_time_ms") {
			continue
		}
		us, err := strconv.ParseFloat(v, 64)
		if err != nil || dur <= 0 {
			continue
		}
		m.mu.Lock()
		if m.cur != nil {
			m.cur.Pct = math.Max(0, math.Min(99, us/1e6/dur*100))
		}
		m.mu.Unlock()
	}
	if err := cmd.Wait(); err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		msg := strings.TrimSpace(stderr.String())
		if i := strings.LastIndex(msg, "\n"); i >= 0 {
			msg = msg[i+1:]
		}
		if msg == "" {
			msg = err.Error()
		}
		return errors.New("ffmpeg : " + msg)
	}
	return nil
}

// decodeCheck decodes the last seconds of the new file: a broken file fails here.
func (m *clipManager) decodeCheck(ctx context.Context, p string) error {
	cmd := exec.CommandContext(ctx, m.ff, "-hide_banner", "-nostdin", "-v", "error", "-sseof", "-3", "-i", p, "-f", "null", "-")
	hideCmd(cmd)
	out, err := cmd.CombinedOutput()
	if err != nil || strings.TrimSpace(string(out)) != "" {
		return errors.New("le fichier compressé ne se lit pas jusqu'au bout")
	}
	return nil
}

func (m *clipManager) remember(rec ClipRecord, path string) {
	m.a.store.Update(func(d *Data) {
		if d.ClipsDone == nil {
			d.ClipsDone = map[string]ClipRecord{}
		}
		d.ClipsDone[strings.ToLower(path)] = rec
		if rec.Note == "" || rec.Note == "kept" || rec.Note == "light" || strings.HasPrefix(rec.Note, "error") {
			if rec.Note == "" || rec.Note == "kept" {
				d.ClipsSaved += rec.Before - rec.After
				d.ClipsCount++
			}
			d.ClipsRecent = append([]ClipRecord{rec}, d.ClipsRecent...)
			if len(d.ClipsRecent) > 30 {
				d.ClipsRecent = d.ClipsRecent[:30]
			}
		}
	})
}

// ---------------------------------------------------------------- bound API

func (a *App) GetClips() ClipStatus {
	m := a.clips
	st := ClipStatus{Folders: m.folders()}
	a.store.Read(func(d *Data) {
		st.Saved, st.Count = d.ClipsSaved, d.ClipsCount
		st.Recent = append([]ClipRecord(nil), d.ClipsRecent...)
		if len(st.Recent) > 12 {
			st.Recent = st.Recent[:12]
		}
	})
	m.mu.Lock()
	defer m.mu.Unlock()
	st.FFmpeg, st.FFError = m.ff, m.ffErr
	if m.enc != nil {
		st.Encoder, st.EncLabel = m.enc.Name, m.enc.Label
	} else if m.encErr != "" {
		st.FFError = m.encErr
	}
	st.Queue, st.Paused, st.LastError = len(m.queue), m.paused, m.lastErr
	if m.cur != nil {
		c := *m.cur
		st.Current = &c
	}
	st.BulkActive, st.BulkTotal, st.BulkDone, st.BulkSaved = m.bulk, m.bulkTot, m.bulkDone, m.bulkSave
	return st
}

// CompressAllClips queues every clip of the folders that was never compressed.
func (a *App) CompressAllClips() int {
	m := a.clips
	if !m.ensureFFmpeg(true) {
		return -1
	}
	var list []string
	m.walk(func(p string, info fs.FileInfo) {
		if !m.isDone(p, info.Size()) {
			list = append(list, p)
		}
	})
	m.mu.Lock()
	if !m.bulk {
		m.bulkSet, m.bulkTot, m.bulkDone, m.bulkSave = map[string]bool{}, 0, 0, 0
	}
	m.bulk = true
	for _, p := range list {
		if k := strings.ToLower(p); !m.bulkSet[k] {
			m.bulkSet[k] = true
			m.bulkTot++
		}
	}
	if m.bulkTot == 0 {
		m.bulk = false
	}
	m.lastErr = ""
	m.mu.Unlock()
	m.poke()
	return len(list)
}

// CancelClips empties the queue and stops the clip being compressed (its original is untouched).
func (a *App) CancelClips() {
	m := a.clips
	m.mu.Lock()
	m.queue, m.queued = nil, map[string]bool{}
	m.bulk, m.bulkSet = false, nil
	c := m.cancel
	m.mu.Unlock()
	if c != nil {
		c()
	}
}

func (a *App) AddClipFolder() string {
	dir, err := runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{Title: "Dossier de clips à surveiller"})
	if err != nil || dir == "" {
		return ""
	}
	a.store.Update(func(d *Data) {
		for _, p := range d.Settings.ClipFolders {
			if strings.EqualFold(p, dir) {
				return
			}
		}
		d.Settings.ClipFolders = append(d.Settings.ClipFolders, dir)
	})
	a.clips.poke()
	return dir
}

func (a *App) RemoveClipFolder(dir string) {
	a.store.Update(func(d *Data) {
		out := d.Settings.ClipFolders[:0]
		for _, p := range d.Settings.ClipFolders {
			if !strings.EqualFold(p, dir) {
				out = append(out, p)
			}
		}
		d.Settings.ClipFolders = out
	})
}

func (a *App) OpenClipFolder(dir string) {
	for _, f := range a.clips.folders() {
		if strings.EqualFold(f.Path, dir) && f.Exists {
			_ = openPath(dir)
		}
	}
}

func (a *App) RetryFFmpeg() ClipStatus {
	a.clips.ensureFFmpeg(true)
	a.clips.poke()
	return a.GetClips()
}
