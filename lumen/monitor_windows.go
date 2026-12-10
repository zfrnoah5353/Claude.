//go:build windows

package main

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"io/fs"
	"os"
	"path/filepath"
	goruntime "runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

var (
	modpdh               = windows.NewLazySystemDLL("pdh.dll")
	pdhOpenQuery         = modpdh.NewProc("PdhOpenQueryW")
	pdhAddEnglishCounter = modpdh.NewProc("PdhAddEnglishCounterW")
	pdhCollect           = modpdh.NewProc("PdhCollectQueryData")
	pdhGetArray          = modpdh.NewProc("PdhGetFormattedCounterArrayW")

	moduser32           = windows.NewLazySystemDLL("user32.dll")
	procGetWindow       = moduser32.NewProc("GetWindow")
	procGetWindowLong   = moduser32.NewProc("GetWindowLongPtrW")
	procGetWindowTextLn = moduser32.NewProc("GetWindowTextLengthW")
	procPostMessage     = moduser32.NewProc("PostMessageW")
	procEnumDisplayDev  = moduser32.NewProc("EnumDisplayDevicesW")
	procGetIconInfo     = moduser32.NewProc("GetIconInfo")
	procDestroyIcon     = moduser32.NewProc("DestroyIcon")
	procGetDC           = moduser32.NewProc("GetDC")
	procReleaseDC       = moduser32.NewProc("ReleaseDC")

	modgdi32         = windows.NewLazySystemDLL("gdi32.dll")
	procGetDIBits    = modgdi32.NewProc("GetDIBits")
	procGetObject    = modgdi32.NewProc("GetObjectW")
	procDeleteObject = modgdi32.NewProc("DeleteObject")

	modshell32         = windows.NewLazySystemDLL("shell32.dll")
	procExtractIconEx  = modshell32.NewProc("ExtractIconExW")
	procQueryRecycle   = modshell32.NewProc("SHQueryRecycleBinW")
	procEmptyRecycle   = modshell32.NewProc("SHEmptyRecycleBinW")
	moddwm             = windows.NewLazySystemDLL("dwmapi.dll")
	procDwmGetAttr     = moddwm.NewProc("DwmGetWindowAttribute")
	procGetSystemTimes = modkernel32.NewProc("GetSystemTimes")
	procGetTickCount64 = modkernel32.NewProc("GetTickCount64")
)

// ---------------------------------------------------------------- PDH

type pdhItem struct {
	name   *uint16
	status uint32
	_      uint32
	value  float64
}

type pdhValue struct {
	name  string
	value float64
}

type pdhQuery struct {
	q        uintptr
	counters map[string]uintptr
}

func newPdh(paths map[string]string) *pdhQuery {
	p := &pdhQuery{counters: map[string]uintptr{}}
	if pdhOpenQuery.Find() != nil {
		return p
	}
	if r, _, _ := pdhOpenQuery.Call(0, 0, uintptr(unsafe.Pointer(&p.q))); r != 0 {
		p.q = 0
		return p
	}
	for k, path := range paths {
		var c uintptr
		pp, _ := windows.UTF16PtrFromString(path)
		if r, _, _ := pdhAddEnglishCounter.Call(p.q, uintptr(unsafe.Pointer(pp)), 0, uintptr(unsafe.Pointer(&c))); r == 0 {
			p.counters[k] = c
		}
	}
	pdhCollect.Call(p.q)
	return p
}

func (p *pdhQuery) collect() {
	if p.q != 0 {
		pdhCollect.Call(p.q)
	}
}

func (p *pdhQuery) values(key string) []pdhValue {
	c, ok := p.counters[key]
	if !ok {
		return nil
	}
	var size, count uint32
	r, _, _ := pdhGetArray.Call(c, 0x200, uintptr(unsafe.Pointer(&size)), uintptr(unsafe.Pointer(&count)), 0)
	if uint32(r) != 0x800007D2 || size == 0 {
		return nil
	}
	buf := make([]byte, size+64)
	r, _, _ = pdhGetArray.Call(c, 0x200, uintptr(unsafe.Pointer(&size)), uintptr(unsafe.Pointer(&count)), uintptr(unsafe.Pointer(&buf[0])))
	if r != 0 || count == 0 {
		return nil
	}
	items := unsafe.Slice((*pdhItem)(unsafe.Pointer(&buf[0])), count)
	out := make([]pdhValue, 0, count)
	for _, it := range items {
		if it.status <= 1 {
			out = append(out, pdhValue{name: windows.UTF16PtrToString(it.name), value: it.value})
		}
	}
	goruntime.KeepAlive(buf)
	return out
}

func (p *pdhQuery) sum(key string, filter func(string) bool) (float64, bool) {
	vals := p.values(key)
	if vals == nil {
		return 0, false
	}
	var s float64
	for _, v := range vals {
		if filter == nil || filter(v.name) {
			s += v.value
		}
	}
	return s, true
}

// ---------------------------------------------------------------- NVIDIA

type nvml struct {
	ok    bool
	devs  []uintptr
	names []string
	procs map[string]*windows.LazyProc
}

func loadNVML() *nvml {
	n := &nvml{procs: map[string]*windows.LazyProc{}}
	dll := windows.NewLazySystemDLL("nvml.dll")
	if dll.Load() != nil {
		dll = windows.NewLazyDLL(filepath.Join(envDir("ProgramFiles", `C:\Program Files`), "NVIDIA Corporation", "NVSMI", "nvml.dll"))
		if dll.Load() != nil {
			return n
		}
	}
	for _, f := range []string{"nvmlInit_v2", "nvmlDeviceGetCount_v2", "nvmlDeviceGetHandleByIndex_v2", "nvmlDeviceGetName",
		"nvmlDeviceGetTemperature", "nvmlDeviceGetUtilizationRates", "nvmlDeviceGetMemoryInfo", "nvmlDeviceGetFanSpeed",
		"nvmlDeviceGetPowerUsage", "nvmlDeviceGetClockInfo"} {
		p := dll.NewProc(f)
		if p.Find() != nil {
			return n
		}
		n.procs[f] = p
	}
	if r, _, _ := n.procs["nvmlInit_v2"].Call(); r != 0 {
		return n
	}
	var count uint32
	if r, _, _ := n.procs["nvmlDeviceGetCount_v2"].Call(uintptr(unsafe.Pointer(&count))); r != 0 {
		return n
	}
	for i := uint32(0); i < count; i++ {
		var d uintptr
		if r, _, _ := n.procs["nvmlDeviceGetHandleByIndex_v2"].Call(uintptr(i), uintptr(unsafe.Pointer(&d))); r != 0 {
			continue
		}
		name := make([]byte, 96)
		n.procs["nvmlDeviceGetName"].Call(d, uintptr(unsafe.Pointer(&name[0])), 96)
		n.devs = append(n.devs, d)
		n.names = append(n.names, strings.TrimRight(string(name), "\x00"))
	}
	n.ok = len(n.devs) > 0
	return n
}

func (n *nvml) read() []GPUInfo {
	var out []GPUInfo
	for i, d := range n.devs {
		g := GPUInfo{Name: n.names[i], Temp: -1, Util: -1, Fan: -1, Power: -1}
		var t, fan, mw, clk uint32
		if r, _, _ := n.procs["nvmlDeviceGetTemperature"].Call(d, 0, uintptr(unsafe.Pointer(&t))); r == 0 {
			g.Temp = int(t)
		}
		var util struct{ gpu, mem uint32 }
		if r, _, _ := n.procs["nvmlDeviceGetUtilizationRates"].Call(d, uintptr(unsafe.Pointer(&util))); r == 0 {
			g.Util = float64(util.gpu)
		}
		var mem struct{ total, free, used uint64 }
		if r, _, _ := n.procs["nvmlDeviceGetMemoryInfo"].Call(d, uintptr(unsafe.Pointer(&mem))); r == 0 {
			g.MemUsed, g.MemTotal = mem.used, mem.total
		}
		if r, _, _ := n.procs["nvmlDeviceGetFanSpeed"].Call(d, uintptr(unsafe.Pointer(&fan))); r == 0 {
			g.Fan = int(fan)
		}
		if r, _, _ := n.procs["nvmlDeviceGetPowerUsage"].Call(d, uintptr(unsafe.Pointer(&mw))); r == 0 {
			g.Power = float64(mw) / 1000
		}
		if r, _, _ := n.procs["nvmlDeviceGetClockInfo"].Call(d, 0, uintptr(unsafe.Pointer(&clk))); r == 0 {
			g.Clock = int(clk)
		}
		out = append(out, g)
	}
	return out
}

// ---------------------------------------------------------------- monitor

type platformMonitor struct {
	mu       sync.Mutex
	pdh      *pdhQuery
	nv       *nvml
	nvOnce   sync.Once
	static   sync.Once
	osName   string
	cpuName  string
	gpuNames []string
	prevIdle uint64
	prevAll  uint64
	state    *monitorState
}

func newPlatformMonitor(s *monitorState) *platformMonitor { return &platformMonitor{state: s} }

func ftU64(f windows.Filetime) uint64 { return uint64(f.HighDateTime)<<32 | uint64(f.LowDateTime) }

func (m *platformMonitor) loadStatic() {
	m.static.Do(func() {
		k := `SOFTWARE\Microsoft\Windows NT\CurrentVersion`
		name := regString(registry.LOCAL_MACHINE, k, "ProductName")
		build, _ := strconv.Atoi(regString(registry.LOCAL_MACHINE, k, "CurrentBuildNumber"))
		if build >= 22000 {
			name = strings.Replace(name, "Windows 10", "Windows 11", 1)
		}
		if v := regString(registry.LOCAL_MACHINE, k, "DisplayVersion"); v != "" {
			name += " " + v
		}
		m.osName = strings.TrimSpace(name)
		m.cpuName = strings.Join(strings.Fields(regString(registry.LOCAL_MACHINE, `HARDWARE\DESCRIPTION\System\CentralProcessor\0`, "ProcessorNameString")), " ")
		type displayDevice struct {
			cb           uint32
			DeviceName   [32]uint16
			DeviceString [128]uint16
			StateFlags   uint32
			DeviceID     [128]uint16
			DeviceKey    [128]uint16
		}
		seen := map[string]bool{}
		for i := uint32(0); i < 16; i++ {
			var dd displayDevice
			dd.cb = uint32(unsafe.Sizeof(dd))
			if r, _, _ := procEnumDisplayDev.Call(0, uintptr(i), uintptr(unsafe.Pointer(&dd)), 0); r == 0 {
				break
			}
			s := windows.UTF16ToString(dd.DeviceString[:])
			if s != "" && !seen[s] && !strings.Contains(s, "Basic") && !strings.Contains(s, "Virtual") {
				seen[s] = true
				m.gpuNames = append(m.gpuNames, s)
			}
		}
		m.pdh = newPdh(map[string]string{
			"cpu":     `\Processor Information(_Total)\% Processor Utility`,
			"cpuPerf": `\Processor Information(_Total)\% Processor Performance`,
			"cpuFreq": `\Processor Information(_Total)\Processor Frequency`,
			"gpu":     `\GPU Engine(*)\Utilization Percentage`,
			"vram":    `\GPU Adapter Memory(*)\Dedicated Usage`,
			"thermal": `\Thermal Zone Information(*)\Temperature`,
			"netIn":   `\Network Interface(*)\Bytes Received/sec`,
			"netOut":  `\Network Interface(*)\Bytes Sent/sec`,
		})
	})
}

func (m *platformMonitor) stats() SysStats {
	m.loadStatic()
	m.nvOnce.Do(func() { m.nv = loadNVML() })
	m.mu.Lock()
	defer m.mu.Unlock()
	st := SysStats{OS: m.osName, CPUName: m.cpuName, Threads: goruntime.NumCPU(), GPUUtil: -1}
	m.pdh.collect()

	// CPU: same figure as the Task Manager when available.
	if v, ok := m.pdh.sum("cpu", nil); ok {
		st.CPU = min(100, v)
	} else {
		var idle, kern, user windows.Filetime
		procGetSystemTimes.Call(uintptr(unsafe.Pointer(&idle)), uintptr(unsafe.Pointer(&kern)), uintptr(unsafe.Pointer(&user)))
		i, all := ftU64(idle), ftU64(kern)+ftU64(user)
		if m.prevAll > 0 && all > m.prevAll {
			st.CPU = 100 * (1 - float64(i-m.prevIdle)/float64(all-m.prevAll))
		}
		m.prevIdle, m.prevAll = i, all
	}
	if f, ok := m.pdh.sum("cpuFreq", nil); ok && f > 0 {
		perf, _ := m.pdh.sum("cpuPerf", nil)
		if perf <= 0 {
			perf = 100
		}
		st.CPUFreq = f * perf / 100 / 1000
	}
	t, av, _ := systemMemory()
	st.RAMTotal, st.RAMUsed = t, t-av

	if v, ok := m.pdh.sum("gpu", func(n string) bool { return strings.HasSuffix(strings.ToLower(n), "engtype_3d") }); ok {
		st.GPUUtil = min(100, v)
	}
	if v, ok := m.pdh.sum("vram", nil); ok {
		st.VRAMUsed = uint64(v)
	}
	if m.nv != nil && m.nv.ok {
		st.GPUs = m.nv.read()
	}
	for _, name := range m.gpuNames {
		dup := false
		for _, g := range st.GPUs {
			if strings.Contains(name, strings.TrimPrefix(g.Name, "NVIDIA ")) || strings.Contains(g.Name, name) {
				dup = true
			}
		}
		if !dup {
			st.GPUs = append(st.GPUs, GPUInfo{Name: name, Temp: -1, Util: -1, Fan: -1, Power: -1})
		}
	}
	for i, v := range m.pdh.values("thermal") {
		c := v.value - 273.15
		if c > 5 && c < 125 {
			label := "Capteur carte mère"
			if i > 0 {
				label += fmt.Sprintf(" %d", i+1)
			}
			st.Temps = append(st.Temps, TempInfo{Label: label, C: c})
		}
	}
	st.NetDown, _ = m.pdh.sum("netIn", nil)
	st.NetUp, _ = m.pdh.sum("netOut", nil)
	if r, _, _ := procGetTickCount64.Call(); r > 0 {
		st.Uptime = int64(r / 1000)
	}
	if mask, err := windows.GetLogicalDrives(); err == nil {
		for i := 0; i < 26; i++ {
			if mask&(1<<i) == 0 {
				continue
			}
			root := string(rune('A'+i)) + `:\`
			rp, _ := windows.UTF16PtrFromString(root)
			if windows.GetDriveType(rp) != windows.DRIVE_FIXED {
				continue
			}
			var free, total, tfree uint64
			if windows.GetDiskFreeSpaceEx(rp, &free, &total, &tfree) != nil {
				continue
			}
			lbl := make([]uint16, 64)
			_ = windows.GetVolumeInformation(rp, &lbl[0], 64, nil, nil, nil, nil, 0)
			st.Disks = append(st.Disks, DiskInfo{Root: root[:2], Label: windows.UTF16ToString(lbl), Total: total, Free: tfree})
		}
	}
	st.Procs = len(snapshotProcs())
	return st
}

// ---------------------------------------------------------------- processes

var (
	enumMu   sync.Mutex
	enumWins map[uint32][]uintptr
	enumCb   = windows.NewCallback(func(hwnd uintptr, _ uintptr) uintptr {
		if !windows.IsWindowVisible(windows.HWND(hwnd)) {
			return 1
		}
		if owner, _, _ := procGetWindow.Call(hwnd, 4); owner != 0 {
			return 1
		}
		gwlExStyle := -20
		if ex, _, _ := procGetWindowLong.Call(hwnd, uintptr(gwlExStyle)); ex&0x80 != 0 {
			return 1
		}
		if n, _, _ := procGetWindowTextLn.Call(hwnd); n == 0 {
			return 1
		}
		var cloaked uint32
		procDwmGetAttr.Call(hwnd, 14, uintptr(unsafe.Pointer(&cloaked)), 4)
		if cloaked != 0 {
			return 1
		}
		var pid uint32
		_, _ = windows.GetWindowThreadProcessId(windows.HWND(hwnd), &pid)
		enumWins[pid] = append(enumWins[pid], hwnd)
		return 1
	})
)

func visibleWindows() map[uint32][]uintptr {
	enumMu.Lock()
	defer enumMu.Unlock()
	enumWins = map[uint32][]uintptr{}
	_ = windows.EnumWindows(enumCb, nil)
	out := enumWins
	enumWins = nil
	return out
}

func fileDescription(path string) string {
	size, err := windows.GetFileVersionInfoSize(path, nil)
	if err != nil || size == 0 {
		return ""
	}
	buf := make([]byte, size)
	if windows.GetFileVersionInfo(path, 0, size, unsafe.Pointer(&buf[0])) != nil {
		return ""
	}
	var langs []string
	var p unsafe.Pointer
	var l uint32
	if windows.VerQueryValue(unsafe.Pointer(&buf[0]), `\VarFileInfo\Translation`, unsafe.Pointer(&p), &l) == nil && l >= 4 {
		tr := unsafe.Slice((*uint16)(p), l/2)
		for i := 0; i+1 < len(tr); i += 2 {
			langs = append(langs, fmt.Sprintf("%04x%04x", tr[i], tr[i+1]))
		}
	}
	langs = append(langs, "040904b0", "040904e4", "040c04b0")
	for _, lang := range langs {
		var sp unsafe.Pointer
		var sl uint32
		if windows.VerQueryValue(unsafe.Pointer(&buf[0]), `\StringFileInfo\`+lang+`\FileDescription`, unsafe.Pointer(&sp), &sl) == nil && sl > 1 {
			s := strings.TrimSpace(windows.UTF16ToString(unsafe.Slice((*uint16)(sp), sl)))
			if s != "" {
				return s
			}
		}
	}
	return ""
}

func (m *platformMonitor) describe(path string) string {
	key := strings.ToLower(path)
	s := m.state
	s.mu.Lock()
	d, ok := s.desc[key]
	s.mu.Unlock()
	if ok {
		return d
	}
	d = fileDescription(path)
	s.mu.Lock()
	s.desc[key] = d
	s.mu.Unlock()
	return d
}

func procTicks(h windows.Handle) uint64 {
	var c, e, k, u windows.Filetime
	if windows.GetProcessTimes(h, &c, &e, &k, &u) != nil {
		return 0
	}
	return ftU64(k) + ftU64(u)
}

func (m *platformMonitor) processes(self uint32, games map[uint32]bool, runningSrc map[string]bool) []ProcGroup {
	procs := snapshotProcs()
	wins := visibleWindows()
	selfTree := map[uint32]bool{}
	for _, p := range descendants(self, procs) {
		selfTree[p] = true
	}
	sysRoot := strings.ToLower(envDir("SystemRoot", `C:\Windows`)) + `\`
	now := time.Now()
	ncpu := float64(goruntime.NumCPU())
	groups := map[string]*ProcGroup{}
	s := m.state
	s.mu.Lock()
	prev := s.prevCPU
	s.mu.Unlock()
	next := make(map[uint32]cpuSample, len(procs))

	for _, p := range procs {
		if p.PID == 0 || p.PID == 4 && p.Name == "system" {
			continue
		}
		var ram uint64
		var cpu float64
		path := ""
		if h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, p.PID); err == nil {
			ram = workingSet(h)
			ticks := procTicks(h)
			if pv, ok := prev[p.PID]; ok && ticks >= pv.ticks {
				wall := now.Sub(pv.at).Seconds() * 1e7
				if wall > 0 {
					cpu = float64(ticks-pv.ticks) / wall / ncpu * 100
				}
			}
			next[p.PID] = cpuSample{ticks: ticks, at: now}
			buf := make([]uint16, 1024)
			n := uint32(len(buf))
			if windows.QueryFullProcessImageName(h, 0, &buf[0], &n) == nil {
				path = windows.UTF16ToString(buf[:n])
			}
			windows.CloseHandle(h)
		}
		key, display := p.Name, ""
		if f, ok := familyOf[p.Name]; ok {
			key, display = f[0], f[1]
		}
		if p.Name == "agent.exe" && strings.Contains(strings.ToLower(path), "battle.net") {
			key, display = "battlenet", "Battle.net"
		}
		if selfTree[p.PID] {
			key, display = "lumen", "Lumen"
		}
		if games[p.PID] {
			key = "game:" + p.Name
		}
		g := groups[key]
		if g == nil {
			g = &ProcGroup{Key: key, Exe: p.Name, Name: display}
			groups[key] = g
		}
		if g.Path == "" && path != "" {
			g.Path = path
		}
		g.PIDs = append(g.PIDs, p.PID)
		g.RAM += ram
		g.CPU += cpu
		if len(wins[p.PID]) > 0 {
			g.Windowed = true
		}
		if games[p.PID] {
			g.Kind = "game"
		}
	}
	s.mu.Lock()
	s.prevCPU = next
	s.mu.Unlock()

	out := make([]ProcGroup, 0, len(groups))
	for _, g := range groups {
		lp := strings.ToLower(g.Path)
		if g.Name == "" && g.Path != "" {
			g.Name = m.describe(g.Path)
		}
		if g.Name == "" {
			g.Name = displayFromExe(g.Exe)
		}
		g.Killable = true
		switch {
		case g.Key == "lumen":
			g.Kind, g.Killable, g.Tip = "self", false, "C'est moi !"
		case g.Kind == "game":
			g.Tip = "Jeu en cours"
		case systemNames[g.Exe] || g.Path == "" || strings.HasPrefix(lp, sysRoot):
			g.Kind, g.Killable, g.Tip = "system", false, "Processus Windows — nécessaire"
		case launcherKeys[g.Key] != "":
			g.Kind = "launcher"
			if !runningSrc[launcherKeys[g.Key]] && g.RAM >= 120<<20 {
				g.Suggest = true
				g.Tip = "Launcher en arrière-plan — il se relance tout seul quand tu lances un de ses jeux"
			} else {
				g.Tip = "Launcher de jeux"
			}
		case browserNames[g.Exe]:
			g.Kind, g.Tip = "browser", "Navigateur — ferme-le si tu n'en as pas besoin pendant le jeu"
		case bloatTips[g.Exe] != "" || bloatKeyTips[g.Key] != "":
			tip := bloatTips[g.Exe]
			if tip == "" {
				tip = bloatKeyTips[g.Key]
			}
			g.Kind, g.Suggest, g.Tip = "bloat", true, tip+" — inutile pendant le jeu"
		case driverNames[g.Exe] || strings.Contains(lp, `\nvidia`) || strings.Contains(lp, `\amd\`) || strings.Contains(lp, `\realtek\`) || strings.Contains(lp, `\intel\`):
			g.Kind, g.Tip = "driver", "Pilote / utilitaire matériel — mieux vaut le laisser"
		case g.Windowed:
			g.Kind, g.Tip = "app", "Application ouverte"
		default:
			g.Kind, g.Tip = "background", "Tourne en arrière-plan sans fenêtre"
		}
		g.CPU = min(100, g.CPU)
		if g.Path != "" {
			m.state.allow(g.Path)
		}
		out = append(out, *g)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].RAM > out[j].RAM })
	return out
}

func (m *platformMonitor) kill(groups []ProcGroup) KillResult {
	var res KillResult
	wins := visibleWindows()
	// Ask windowed apps to close properly first.
	asked := false
	for _, g := range groups {
		for _, pid := range g.PIDs {
			for _, hwnd := range wins[pid] {
				procPostMessage.Call(hwnd, 0x0010, 0, 0) // WM_CLOSE
				asked = true
			}
		}
	}
	if asked {
		time.Sleep(1500 * time.Millisecond)
	}
	for _, g := range groups {
		ok := false
		for _, pid := range g.PIDs {
			h, err := windows.OpenProcess(windows.PROCESS_TERMINATE|windows.SYNCHRONIZE, false, pid)
			if err != nil {
				if err == windows.ERROR_INVALID_PARAMETER { // already gone
					ok = true
				}
				continue
			}
			if e, _ := windows.WaitForSingleObject(h, 0); e == windows.WAIT_OBJECT_0 {
				ok = true
			} else if windows.TerminateProcess(h, 1) == nil {
				ok = true
			}
			windows.CloseHandle(h)
		}
		if ok {
			res.Closed++
			res.Freed += g.RAM
		} else {
			res.Failed++
		}
	}
	if res.Failed > 0 && res.Closed == 0 {
		res.Err = "Accès refusé — relance Lumen en administrateur pour fermer ce programme"
	}
	return res
}

// ---------------------------------------------------------------- icons

type iconInfo struct {
	FIcon    int32
	XHotspot uint32
	YHotspot uint32
	HbmMask  uintptr
	HbmColor uintptr
}

type bitmapT struct {
	Type, Width, Height, WidthBytes int32
	Planes, BitsPixel               uint16
	Bits                            uintptr
}

type bitmapInfo struct {
	Size          uint32
	Width, Height int32
	Planes        uint16
	BitCount      uint16
	Compression   uint32
	SizeImage     uint32
	XPels, YPels  int32
	ClrUsed       uint32
	ClrImportant  uint32
	Colors        [4]uint32
}

func (m *platformMonitor) icon(path string) []byte {
	goruntime.LockOSThread()
	defer goruntime.UnlockOSThread()
	p, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return nil
	}
	var large uintptr
	if n, _, _ := procExtractIconEx.Call(uintptr(unsafe.Pointer(p)), 0, uintptr(unsafe.Pointer(&large)), 0, 1); n == 0 || large == 0 {
		return nil
	}
	defer procDestroyIcon.Call(large)
	var ii iconInfo
	if r, _, _ := procGetIconInfo.Call(large, uintptr(unsafe.Pointer(&ii))); r == 0 {
		return nil
	}
	defer procDeleteObject.Call(ii.HbmMask)
	if ii.HbmColor == 0 {
		return nil
	}
	defer procDeleteObject.Call(ii.HbmColor)
	var bm bitmapT
	procGetObject.Call(ii.HbmColor, unsafe.Sizeof(bm), uintptr(unsafe.Pointer(&bm)))
	w, h := int(bm.Width), int(bm.Height)
	if w <= 0 || h <= 0 || w > 256 || h > 256 {
		return nil
	}
	dc, _, _ := procGetDC.Call(0)
	defer procReleaseDC.Call(0, dc)
	read := func(hbm uintptr) []byte {
		bi := bitmapInfo{Size: 40, Width: int32(w), Height: -int32(h), Planes: 1, BitCount: 32}
		pix := make([]byte, w*h*4)
		if r, _, _ := procGetDIBits.Call(dc, hbm, 0, uintptr(h), uintptr(unsafe.Pointer(&pix[0])), uintptr(unsafe.Pointer(&bi)), 0); r == 0 {
			return nil
		}
		return pix
	}
	pix := read(ii.HbmColor)
	if pix == nil {
		return nil
	}
	hasAlpha := false
	for i := 3; i < len(pix); i += 4 {
		if pix[i] != 0 {
			hasAlpha = true
			break
		}
	}
	if !hasAlpha {
		mask := read(ii.HbmMask)
		for i := 0; i < w*h; i++ {
			if mask == nil || mask[i*4] == 0 {
				pix[i*4+3] = 255
			}
		}
	}
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for i := 0; i < w*h; i++ {
		img.Pix[i*4], img.Pix[i*4+1], img.Pix[i*4+2], img.Pix[i*4+3] = pix[i*4+2], pix[i*4+1], pix[i*4], pix[i*4+3]
	}
	var out bytes.Buffer
	if png.Encode(&out, img) != nil {
		return nil
	}
	return out.Bytes()
}

// ---------------------------------------------------------------- startup apps

type startupLoc struct {
	id, label  string
	root       registry.Key
	runKey     string
	approved   string
	folder     string
	approvedRt registry.Key
}

const approvedBase = `Software\Microsoft\Windows\CurrentVersion\Explorer\StartupApproved\`

func startupLocs() []startupLoc {
	appdata := os.Getenv("APPDATA")
	pd := envDir("ProgramData", `C:\ProgramData`)
	return []startupLoc{
		{id: "hkcu", label: "Utilisateur", root: registry.CURRENT_USER, runKey: `Software\Microsoft\Windows\CurrentVersion\Run`, approved: approvedBase + "Run", approvedRt: registry.CURRENT_USER},
		{id: "hklm", label: "Tous les utilisateurs", root: registry.LOCAL_MACHINE, runKey: `SOFTWARE\Microsoft\Windows\CurrentVersion\Run`, approved: approvedBase + "Run", approvedRt: registry.LOCAL_MACHINE},
		{id: "hklm32", label: "Tous les utilisateurs", root: registry.LOCAL_MACHINE, runKey: `SOFTWARE\WOW6432Node\Microsoft\Windows\CurrentVersion\Run`, approved: approvedBase + "Run32", approvedRt: registry.LOCAL_MACHINE},
		{id: "fuser", label: "Dossier Démarrage", folder: filepath.Join(appdata, `Microsoft\Windows\Start Menu\Programs\Startup`), approved: approvedBase + "StartupFolder", approvedRt: registry.CURRENT_USER},
		{id: "fall", label: "Dossier Démarrage (tous)", folder: filepath.Join(pd, `Microsoft\Windows\Start Menu\Programs\StartUp`), approved: approvedBase + "StartupFolder", approvedRt: registry.LOCAL_MACHINE},
	}
}

func approvedEnabled(root registry.Key, key, name string) bool {
	k, err := registry.OpenKey(root, key, registry.QUERY_VALUE)
	if err != nil {
		return true
	}
	defer k.Close()
	b, _, err := k.GetBinaryValue(name)
	if err != nil || len(b) == 0 {
		return true
	}
	return b[0]&1 == 0
}

func exeFromCommand(cmd string) string {
	cmd = strings.TrimSpace(cmd)
	var p string
	if strings.HasPrefix(cmd, `"`) {
		if i := strings.Index(cmd[1:], `"`); i >= 0 {
			p = cmd[1 : i+1]
		}
	} else if i := strings.Index(strings.ToLower(cmd), ".exe"); i >= 0 {
		p = cmd[:i+4]
	} else {
		p = strings.Fields(cmd + " ")[0]
	}
	if s, err := registry.ExpandString(p); err == nil {
		p = s
	}
	return p
}

func (m *platformMonitor) startupItems() []StartupItem {
	var out []StartupItem
	for _, loc := range startupLocs() {
		if loc.folder != "" {
			entries, _ := os.ReadDir(loc.folder)
			for _, e := range entries {
				if e.IsDir() || strings.EqualFold(e.Name(), "desktop.ini") {
					continue
				}
				full := filepath.Join(loc.folder, e.Name())
				target := full
				if strings.EqualFold(filepath.Ext(full), ".lnk") {
					if t := lnkTarget(full); t != "" {
						target = t
					}
				}
				it := StartupItem{ID: loc.id + "|" + e.Name(), Entry: e.Name(), Command: target, Path: target, Location: loc.label,
					Enabled: approvedEnabled(loc.approvedRt, loc.approved, e.Name())}
				out = append(out, it)
			}
			continue
		}
		k, err := registry.OpenKey(loc.root, loc.runKey, registry.QUERY_VALUE)
		if err != nil {
			continue
		}
		names, _ := k.ReadValueNames(-1)
		for _, n := range names {
			cmd, _, err := k.GetStringValue(n)
			if err != nil || cmd == "" {
				continue
			}
			out = append(out, StartupItem{ID: loc.id + "|" + n, Entry: n, Command: cmd, Path: exeFromCommand(cmd), Location: loc.label,
				Enabled: approvedEnabled(loc.approvedRt, loc.approved, n)})
		}
		k.Close()
	}
	for i := range out {
		it := &out[i]
		if strings.EqualFold(filepath.Ext(it.Path), ".exe") && exists(it.Path) {
			it.Name = m.describe(it.Path)
		}
		if it.Name == "" {
			it.Name = strings.TrimSuffix(it.Entry, filepath.Ext(it.Entry))
		}
	}
	sort.Slice(out, func(i, j int) bool { return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name) })
	return out
}

func (m *platformMonitor) setStartup(id string, enabled bool) error {
	locID, name, ok := strings.Cut(id, "|")
	if !ok {
		return fmt.Errorf("élément inconnu")
	}
	for _, loc := range startupLocs() {
		if loc.id != locID {
			continue
		}
		k, _, err := registry.CreateKey(loc.approvedRt, loc.approved, registry.SET_VALUE)
		if err != nil {
			return fmt.Errorf("accès refusé — relance Lumen en administrateur pour modifier ce programme")
		}
		defer k.Close()
		data := make([]byte, 12)
		data[0] = 2
		if !enabled {
			data[0] = 3
			ft := windows.NsecToFiletime(time.Now().UnixNano())
			*(*uint32)(unsafe.Pointer(&data[4])) = ft.LowDateTime
			*(*uint32)(unsafe.Pointer(&data[8])) = ft.HighDateTime
		}
		if err := k.SetBinaryValue(name, data); err != nil {
			return fmt.Errorf("accès refusé — relance Lumen en administrateur pour modifier ce programme")
		}
		return nil
	}
	return fmt.Errorf("élément inconnu")
}

// ---------------------------------------------------------------- cleanup

func cleanDirs(id string) []string {
	local := os.Getenv("LOCALAPPDATA")
	switch id {
	case "temp":
		return []string{os.TempDir(), filepath.Join(envDir("SystemRoot", `C:\Windows`), "Temp")}
	case "crash":
		return []string{filepath.Join(local, "CrashDumps"), filepath.Join(local, `Microsoft\Windows\WER\ReportArchive`), filepath.Join(local, `Microsoft\Windows\WER\ReportQueue`)}
	case "dx":
		return []string{filepath.Join(local, "D3DSCache"), filepath.Join(local, `NVIDIA\DXCache`), filepath.Join(local, `AMD\DxCache`)}
	}
	return nil
}

func walkSize(dirs []string, minAge time.Duration) (int64, int) {
	var size int64
	var n int
	cut := time.Now().Add(-minAge)
	for _, d := range dirs {
		_ = filepath.WalkDir(d, func(p string, e fs.DirEntry, err error) error {
			if err != nil || e.IsDir() {
				return nil
			}
			if info, err := e.Info(); err == nil && info.ModTime().Before(cut) {
				size += info.Size()
				n++
			}
			return nil
		})
	}
	return size, n
}

type recycleInfo struct {
	cbSize   uint32
	_        uint32
	size     int64
	numItems int64
}

func (m *platformMonitor) cleanupInfo() []CleanItem {
	ts, tn := walkSize(cleanDirs("temp"), time.Hour)
	cs, cn := walkSize(cleanDirs("crash"), 0)
	ds, dn := walkSize(cleanDirs("dx"), 0)
	ri := recycleInfo{cbSize: uint32(unsafe.Sizeof(recycleInfo{}))}
	procQueryRecycle.Call(0, uintptr(unsafe.Pointer(&ri)))
	return []CleanItem{
		{ID: "temp", Name: "Fichiers temporaires", Desc: "Fichiers laissés par Windows et les programmes (plus d'une heure).", Size: ts, Count: tn},
		{ID: "recycle", Name: "Corbeille", Desc: "Vide la corbeille de tous les disques.", Size: ri.size, Count: int(ri.numItems)},
		{ID: "crash", Name: "Rapports de plantage", Desc: "Rapports d'erreurs Windows et fichiers de crash des jeux.", Size: cs, Count: cn},
		{ID: "dx", Name: "Cache des shaders", Desc: "À vider seulement si un jeu a des bugs graphiques : il sera reconstruit (premiers lancements plus lents).", Size: ds, Count: dn},
	}
}

func (m *platformMonitor) clean(id string) int64 {
	if id == "recycle" {
		ri := recycleInfo{cbSize: uint32(unsafe.Sizeof(recycleInfo{}))}
		procQueryRecycle.Call(0, uintptr(unsafe.Pointer(&ri)))
		procEmptyRecycle.Call(0, 0, 0x7)
		return ri.size
	}
	minAge := time.Duration(0)
	if id == "temp" {
		minAge = time.Hour
	}
	cut := time.Now().Add(-minAge)
	var freed int64
	for _, d := range cleanDirs(id) {
		if !isDir(d) {
			continue
		}
		var dirs []string
		_ = filepath.WalkDir(d, func(p string, e fs.DirEntry, err error) error {
			if err != nil {
				return nil
			}
			if e.IsDir() {
				if p != d {
					dirs = append(dirs, p)
				}
				return nil
			}
			if info, err := e.Info(); err == nil && info.ModTime().Before(cut) {
				if os.Remove(p) == nil {
					freed += info.Size()
				}
			}
			return nil
		})
		for i := len(dirs) - 1; i >= 0; i-- {
			_ = os.Remove(dirs[i]) // only removes empty folders
		}
	}
	return freed
}
