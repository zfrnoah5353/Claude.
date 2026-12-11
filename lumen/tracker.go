package main

import (
	"context"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// Processes that live inside store folders but are not games.
var ignoredProcs = map[string]bool{
	"steam.exe": true, "steamwebhelper.exe": true, "steamservice.exe": true,
	"epicgameslauncher.exe": true, "epicwebhelper.exe": true, "epiconlineservices.exe": true,
	"riotclientservices.exe": true, "riotclientux.exe": true, "riotclientuxrender.exe": true, "riotclientcrashhandler.exe": true,
	"battle.net.exe": true, "agent.exe": true, "blizzarderror.exe": true,
	"galaxyclient.exe": true, "galaxyclient helper.exe": true, "upc.exe": true, "uplaywebcore.exe": true,
	"crashreportclient.exe": true, "unitycrashhandler64.exe": true, "unitycrashhandler32.exe": true,
	"msedgewebview2.exe": true, "lumen.exe": true, "robloxcrashhandler.exe": true,
}

type activeGame struct {
	start   int64
	pids    []uint32
	resumed int64 // handed over by the other Lumen process at this time (0 = seen here)
}

type matcher struct {
	id     string
	source string
	dir    string
	names  []string
	subs   []string
}

type tracker struct {
	app      *App
	mu       sync.Mutex
	paths    map[uint32]string
	active   map[string]*activeGame
	boosted  bool
	prevPlan string
	lastCkpt int64
	wake     chan struct{}
	cancel   context.CancelFunc
	stopped  bool
}

func newTracker(a *App) *tracker {
	return &tracker{app: a, paths: map[uint32]string{}, active: map[string]*activeGame{}, wake: make(chan struct{}, 1)}
}

func (t *tracker) poke() {
	select {
	case t.wake <- struct{}{}:
	default:
	}
}

func (t *tracker) pokeAfter(d time.Duration) { time.AfterFunc(d, t.poke) }

func (t *tracker) settingsChanged() { t.poke() }

func (t *tracker) loop(ctx context.Context) {
	ctx, cancel := context.WithCancel(ctx)
	t.mu.Lock()
	t.cancel = cancel
	t.mu.Unlock()
	t.resume()
	t.tick()
	for {
		s := t.app.store.Settings()
		iv := time.Duration(s.PollSeconds) * time.Second
		t.mu.Lock()
		playing := len(t.active) > 0
		t.mu.Unlock()
		if s.PerfMode && playing && iv < 10*time.Second {
			iv = 10 * time.Second
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(iv):
		case <-t.wake:
		}
		t.tick()
	}
}

// resume picks up the games that were running when the other Lumen process handed over.
func (t *tracker) resume() {
	var hand map[string]int64
	var at int64
	var plan string
	t.app.store.Update(func(d *Data) {
		hand, at = d.Handoff, d.HandoffAt
		d.Handoff, d.HandoffAt = map[string]int64{}, 0
		if len(hand) > 0 {
			plan = d.PrevPowerPlan
		}
	})
	if at == 0 {
		at = time.Now().Unix()
	}
	t.mu.Lock()
	for id, start := range hand {
		if _, ok := t.active[id]; !ok && start > 0 {
			t.active[id] = &activeGame{start: start, resumed: at}
		}
	}
	if plan != "" { // still boosted for the game: put the usual plan back when it ends
		t.prevPlan, t.boosted = plan, true
	}
	t.mu.Unlock()
}

// handoff stops tracking without closing the running sessions: the other Lumen process resumes them.
func (t *tracker) handoff() {
	t.mu.Lock()
	if t.cancel != nil {
		t.cancel()
	}
	t.stopped = true
	hand := map[string]int64{}
	for id, ag := range t.active {
		hand[id] = ag.start
	}
	t.active = map[string]*activeGame{}
	prev := t.prevPlan
	t.prevPlan = ""
	t.mu.Unlock()
	t.app.store.Update(func(d *Data) {
		d.Handoff, d.HandoffAt = hand, time.Now().Unix()
		d.Active = map[string]Session{}
		d.PrevPowerPlan = prev // the watcher puts the power plan back when the game ends
	})
	t.app.store.Save()
}

// playing reports whether a game is running right now.
func (t *tracker) playing() bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	return len(t.active) > 0
}

func (t *tracker) stop() {
	t.mu.Lock()
	if t.cancel != nil {
		t.cancel()
	}
	t.stopped = true
	now := time.Now().Unix()
	var ended []Session
	for id, ag := range t.active {
		ended = append(ended, Session{Game: id, Start: ag.start, End: now})
	}
	t.active = map[string]*activeGame{}
	prev := t.prevPlan
	t.prevPlan = ""
	t.mu.Unlock()
	if prev != "" {
		_ = setPowerScheme(prev)
	}
	t.app.store.Update(func(d *Data) {
		for _, s := range ended {
			if s.End-s.Start >= 30 {
				d.Sessions = append(d.Sessions, s)
			}
		}
		d.Active = map[string]Session{}
		d.PrevPowerPlan = ""
	})
}

func buildMatchers(games []Game) []matcher {
	var ms []matcher
	for _, g := range games {
		m := matcher{id: g.ID, source: g.Source}
		if g.InstallDir != "" {
			m.dir = strings.ToLower(filepath.Clean(g.InstallDir)) + string(filepath.Separator)
		}
		for _, n := range g.ProcNames {
			n = strings.ToLower(n)
			if strings.ContainsAny(n, `\/`) {
				m.subs = append(m.subs, n)
			} else {
				m.names = append(m.names, n)
			}
		}
		if m.dir != "" || len(m.names) > 0 || len(m.subs) > 0 {
			ms = append(ms, m)
		}
	}
	return ms
}

func (t *tracker) tick() {
	procs := snapshotProcs()
	if procs == nil {
		return
	}
	ms := buildMatchers(t.app.gamesSnapshot())
	t.mu.Lock()
	if t.stopped {
		t.mu.Unlock()
		return
	}
	live := make(map[uint32]bool, len(procs))
	for _, p := range procs {
		live[p.PID] = true
		if _, ok := t.paths[p.PID]; !ok {
			t.paths[p.PID] = strings.ToLower(procPath(p.PID))
		}
	}
	for pid := range t.paths {
		if !live[pid] {
			delete(t.paths, pid)
		}
	}
	found := map[string][]uint32{}
	for _, p := range procs {
		if ignoredProcs[p.Name] || p.PID == t.app.selfPID {
			continue
		}
		path := t.paths[p.PID]
		for i := range ms {
			m := &ms[i]
			hit := m.dir != "" && path != "" && strings.HasPrefix(path, m.dir)
			for _, n := range m.names {
				if !hit && p.Name == n {
					hit = true
				}
			}
			for _, s := range m.subs {
				if !hit && path != "" && strings.Contains(path, s) {
					hit = true
				}
			}
			if hit {
				found[m.id] = append(found[m.id], p.PID)
				break
			}
		}
	}
	now := time.Now().Unix()
	srcOf := map[string]string{}
	for _, m := range ms {
		srcOf[m.id] = m.source
	}
	var started []string
	var ended []Session
	for id, pids := range found {
		if ag, ok := t.active[id]; ok {
			ag.pids = pids
		} else {
			t.active[id] = &activeGame{start: now, pids: pids}
			started = append(started, id)
		}
	}
	for id, ag := range t.active {
		if _, ok := found[id]; !ok {
			end := now
			if ag.resumed > 0 && len(ag.pids) == 0 && now-ag.resumed > 30 {
				end = ag.resumed // the game had already closed during the handover
			}
			ended = append(ended, Session{Game: id, Start: ag.start, End: end})
			delete(t.active, id)
		}
	}
	checkpoint := len(t.active) > 0 && now-t.lastCkpt >= 60
	if checkpoint || len(ended) > 0 || len(started) > 0 {
		t.lastCkpt = now
	}
	actives := map[string]Session{}
	for id, ag := range t.active {
		actives[id] = Session{Game: id, Start: ag.start, End: now}
	}
	playing := len(t.active) > 0
	t.mu.Unlock()

	if len(ended) > 0 || checkpoint || len(started) > 0 {
		t.app.store.Update(func(d *Data) {
			for _, s := range ended {
				if s.End-s.Start >= 30 {
					d.Sessions = append(d.Sessions, s)
				}
			}
			d.Active = actives
		})
	}

	s := t.app.store.Settings()
	if len(started) > 0 && s.PerfMode && s.BoostPriority {
		for _, id := range started {
			if srcOf[id] == "riot" { // never touch anti-cheat protected games
				continue
			}
			for _, pid := range found[id] {
				_ = setProcPriority(pid, "high")
			}
		}
	}
	t.applyBoost(playing && s.PerfMode, s)

	if (len(started) > 0 || len(ended) > 0) && t.app.ctx != nil {
		runtime.EventsEmit(t.app.ctx, "running", t.running())
		if len(ended) > 0 {
			t.app.emitState()
		}
	}
}

func (t *tracker) applyBoost(on bool, s Settings) {
	t.mu.Lock()
	if on == t.boosted {
		t.mu.Unlock()
		return
	}
	t.boosted = on
	t.mu.Unlock()
	self := t.app.selfPID
	if on {
		if s.HighPowerPlan && highPerfScheme != "" {
			prev := activePowerScheme()
			if prev != "" && prev != highPerfScheme && setPowerScheme(highPerfScheme) == nil {
				t.mu.Lock()
				t.prevPlan = prev
				t.mu.Unlock()
				t.app.store.Update(func(d *Data) { d.PrevPowerPlan = prev })
			}
		}
		if s.LowerSelf {
			setTreePriority(self, "below")
		}
		if s.TrimOnLaunch {
			trimProcessTree(self)
		}
		return
	}
	t.mu.Lock()
	prev := t.prevPlan
	t.prevPlan = ""
	t.mu.Unlock()
	if prev != "" {
		_ = setPowerScheme(prev)
		t.app.store.Update(func(d *Data) { d.PrevPowerPlan = "" })
	}
	setTreePriority(self, "normal")
}

func (t *tracker) running() map[string]int64 {
	t.mu.Lock()
	defer t.mu.Unlock()
	out := map[string]int64{}
	for id, ag := range t.active {
		out[id] = ag.start
	}
	return out
}

func (t *tracker) gamePIDs() map[uint32]bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	out := map[uint32]bool{}
	for _, ag := range t.active {
		for _, p := range ag.pids {
			out[p] = true
		}
	}
	return out
}

func (t *tracker) isBoosted() bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.boosted
}
