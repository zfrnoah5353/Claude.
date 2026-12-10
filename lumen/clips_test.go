package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	goruntime "runtime"
	"strconv"
	"strings"
	"testing"
	"time"
)

// TestClips runs the real pipeline with the ffmpeg of this machine:
// encoder fallback, 1440p/60 fps limits, every audio track kept, ffprobe check,
// original to the trash, never twice.
func TestClips(t *testing.T) {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("ffmpeg absent")
	}
	root := t.TempDir()
	vids := filepath.Join(root, "Videos")
	medal := filepath.Join(vids, "Medal", "Valorant")
	_ = os.MkdirAll(medal, 0o755)
	trash := filepath.Join(root, "trash")
	t.Setenv("LUMEN_VIDEOS", vids)
	t.Setenv("LUMEN_TRASH", trash)

	gen := func(name, size string, fps, secs, tracks int) string {
		p := filepath.Join(medal, name)
		args := []string{"-hide_banner", "-loglevel", "error", "-y", "-f", "lavfi", "-i", "testsrc2=s=" + size + ":r=" + itoa(fps) + ":d=" + itoa(secs)}
		for i := 0; i < tracks; i++ {
			args = append(args, "-f", "lavfi", "-i", "sine=frequency="+itoa(300+200*i)+":duration="+itoa(secs))
		}
		args = append(args, "-map", "0:v")
		for i := 0; i < tracks; i++ {
			args = append(args, "-map", itoa(i+1)+":a")
		}
		args = append(args, "-c:v", "libx264", "-preset", "ultrafast", "-b:v", "40M", "-c:a", "aac", p)
		if out, err := exec.Command("ffmpeg", args...).CombinedOutput(); err != nil {
			t.Fatalf("génération %s : %v %s", name, err, out)
		}
		return p
	}
	big := gen("outplayed_4k.mp4", "3200x1800", 90, 3, 3)
	small := gen("petit.mkv", "1280x720", 30, 3, 1)

	a := &App{dataDir: root, cacheDir: root, selfPID: uint32(os.Getpid()), scanned: make(chan struct{})}
	a.store = newStore(root)
	a.trk = newTracker(a)
	m := newClipManager(a)
	a.clips = m
	if !m.ensureFFmpeg(true) {
		t.Fatal("ffmpeg non trouvé")
	}
	enc, err := m.encoder()
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("encodeur retenu : %s", enc.Label)

	ctx := context.Background()
	start := time.Now()
	rec, err := m.process(ctx, big)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("%s : %d -> %d octets (%.0f %%) en %v", rec.Name, rec.Before, rec.After, 100-float64(rec.After)*100/float64(rec.Before), time.Since(start).Round(time.Millisecond))
	in, _ := m.probe(ctx, rec.Path)
	if in.Width != 2560 || in.Height != 1440 {
		t.Errorf("taille %dx%d, attendu 2560x1440", in.Width, in.Height)
	}
	if in.FPS > 60.5 || in.FPS < 59 {
		t.Errorf("fps %.2f, attendu 60", in.FPS)
	}
	if in.Audio != 3 {
		t.Errorf("%d pistes audio, attendu 3", in.Audio)
	}
	if rec.Path != big {
		t.Errorf("le clip compressé doit garder le nom d'origine : %s", rec.Path)
	}
	if files, _ := os.ReadDir(trash); goruntime.GOOS != "windows" && len(files) != 1 {
		t.Errorf("l'original doit être dans la corbeille (%d fichiers)", len(files))
	}

	// MKV 720p30: not upscaled, fps untouched, becomes .mp4
	rec2, err := m.process(ctx, small)
	if err != nil {
		t.Fatal(err)
	}
	in2, _ := m.probe(ctx, rec2.Path)
	if in2.Height != 720 || in2.FPS > 30.5 || in2.Audio != 1 || !strings.HasSuffix(rec2.Path, "petit.mp4") {
		t.Errorf("petit clip : %+v %s", in2, rec2.Path)
	}

	// Never twice: the walker must not see anything left to do.
	var todo []string
	m.walk(func(p string, info os.FileInfo) {
		if !m.isDone(p, info.Size()) {
			todo = append(todo, p)
		}
	})
	if len(todo) != 0 {
		t.Errorf("à refaire alors que déjà compressé : %v", todo)
	}
	if n := a.CompressAllClips(); n != 0 {
		t.Errorf("CompressAllClips devrait trouver 0 clip, trouvé %d", n)
	}

	// Keep originals: a "_leger" copy, the original stays, both remembered.
	a.store.Update(func(d *Data) { d.Settings.ClipKeepOriginals = true })
	keep := gen("garder.mp4", "1920x1080", 60, 2, 2)
	rec3, err := m.process(ctx, keep)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(rec3.Path, "garder_leger.mp4") {
		t.Errorf("copie attendue garder_leger.mp4 : %s", rec3.Path)
	}
	if _, err := os.Stat(keep); err != nil {
		t.Error("l'original devait rester")
	}
	if st, _ := os.Stat(keep); !m.isDone(keep, st.Size()) {
		t.Error("l'original gardé doit être marqué comme fait")
	}

	var saved int64
	var count int
	a.store.Read(func(d *Data) { saved, count = d.ClipsSaved, d.ClipsCount })
	t.Logf("total : %d clips, %d octets gagnés", count, saved)
	if count != 3 || saved <= 0 {
		t.Errorf("stats %d clips / %d octets", count, saved)
	}
	if st := a.GetClips(); len(st.Folders) != 6 || !st.Folders[2].Exists {
		t.Errorf("dossiers : %+v", st.Folders)
	}
}

func itoa(n int) string { return strconv.Itoa(n) }

// TestClipsAuto: a new clip is picked up only once it stopped growing, never
// while a game runs, and old clips wait for the "compress all" button.
func TestClipsAuto(t *testing.T) {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("ffmpeg absent")
	}
	root := t.TempDir()
	vids := filepath.Join(root, "Videos")
	dir := filepath.Join(vids, "Captures")
	_ = os.MkdirAll(dir, 0o755)
	t.Setenv("LUMEN_VIDEOS", vids)
	t.Setenv("LUMEN_TRASH", filepath.Join(root, "trash"))
	clipStableFor = 2 * time.Second

	mk := func(name string) string {
		p := filepath.Join(dir, name)
		out, err := exec.Command("ffmpeg", "-hide_banner", "-loglevel", "error", "-y", "-f", "lavfi", "-i", "testsrc2=s=1280x720:r=30:d=2", "-f", "lavfi", "-i", "sine=duration=2",
			"-c:v", "libx264", "-preset", "ultrafast", "-b:v", "20M", "-c:a", "aac", p).CombinedOutput()
		if err != nil {
			t.Fatalf("%v %s", err, out)
		}
		return p
	}
	old := mk("ancien.mp4")
	past := time.Now().Add(-time.Hour)
	_ = os.Chtimes(old, past, past)

	a := &App{dataDir: root, cacheDir: root, selfPID: uint32(os.Getpid()), scanned: make(chan struct{})}
	a.store = newStore(root)
	a.trk = newTracker(a)
	a.clips = newClipManager(a)
	m := a.clips
	a.store.Update(func(d *Data) { d.ClipsBaseline = time.Now().Add(-time.Minute).Unix() })
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	fresh := mk("nouveau.mp4")
	// a game is running: the clip is queued, nothing is encoded
	a.trk.active["steam:1"] = &activeGame{start: time.Now().Unix()}
	m.tick(ctx) // first sighting
	time.Sleep(2200 * time.Millisecond)
	m.tick(ctx) // steady now -> queued, but paused
	st := a.GetClips()
	if st.Queue != 1 || st.Current != nil || st.Paused == "" {
		t.Fatalf("pendant le jeu : file %d, en cours %v, pause %q", st.Queue, st.Current, st.Paused)
	}
	delete(a.trk.active, "steam:1")
	m.tick(ctx)
	waitIdle(t, m)
	if !isDoneFile(m, fresh) {
		t.Fatal("le nouveau clip n'a pas été compressé après la fin du jeu")
	}
	if isDoneFile(m, old) {
		t.Fatal("un ancien clip ne doit partir qu'avec le bouton")
	}
	// the button takes the old one, with progress numbers
	if n := a.CompressAllClips(); n != 1 {
		t.Fatalf("CompressAllClips : %d au lieu de 1", n)
	}
	m.tick(ctx)
	waitIdle(t, m)
	m.tick(ctx)
	st = a.GetClips()
	if !isDoneFile(m, old) || st.BulkDone != 1 || st.BulkSaved <= 0 || st.BulkActive {
		t.Fatalf("après le bouton : %+v", st)
	}
	t.Logf("bouton : %d/%d, %d octets gagnés, total %d clips", st.BulkDone, st.BulkTotal, st.BulkSaved, st.Count)
}

func waitIdle(t *testing.T, m *clipManager) {
	for i := 0; i < 600; i++ {
		m.mu.Lock()
		busy := m.cur != nil || len(m.queue) > 0
		m.mu.Unlock()
		if !busy {
			return
		}
		if i%10 == 0 {
			m.startNext(context.Background())
		}
		time.Sleep(100 * time.Millisecond)
	}
	t.Fatal("délai dépassé")
}

func isDoneFile(m *clipManager, p string) bool {
	st, err := os.Stat(p)
	return err == nil && m.isDone(p, st.Size())
}
