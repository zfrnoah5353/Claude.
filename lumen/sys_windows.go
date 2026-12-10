//go:build windows

package main

import (
	"bytes"
	"errors"
	"image"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

const platformName = "windows"

var (
	modkernel32          = windows.NewLazySystemDLL("kernel32.dll")
	procGetProcessMemory = modkernel32.NewProc("K32GetProcessMemoryInfo")
	procEmptyWorkingSet  = modkernel32.NewProc("K32EmptyWorkingSet")
	procGlobalMemStatus  = modkernel32.NewProc("GlobalMemoryStatusEx")
)

type processMemoryCounters struct {
	CB                         uint32
	PageFaultCount             uint32
	PeakWorkingSetSize         uintptr
	WorkingSetSize             uintptr
	QuotaPeakPagedPoolUsage    uintptr
	QuotaPagedPoolUsage        uintptr
	QuotaPeakNonPagedPoolUsage uintptr
	QuotaNonPagedPoolUsage     uintptr
	PagefileUsage              uintptr
	PeakPagefileUsage          uintptr
	PrivateUsage               uintptr
}

type memoryStatusEx struct {
	Length               uint32
	MemoryLoad           uint32
	TotalPhys            uint64
	AvailPhys            uint64
	TotalPageFile        uint64
	AvailPageFile        uint64
	TotalVirtual         uint64
	AvailVirtual         uint64
	AvailExtendedVirtual uint64
}

func shellExec(file, args, dir string) error {
	verb, _ := windows.UTF16PtrFromString("open")
	f, err := windows.UTF16PtrFromString(file)
	if err != nil {
		return err
	}
	var a, d *uint16
	if args != "" {
		a, _ = windows.UTF16PtrFromString(args)
	}
	if dir != "" {
		d, _ = windows.UTF16PtrFromString(dir)
	}
	return windows.ShellExecute(0, verb, f, a, d, windows.SW_SHOWNORMAL)
}

func launchGame(g Game) error {
	if g.URI != "" {
		return shellExec(g.URI, "", "")
	}
	if g.Exe == "" {
		return errors.New("aucun exécutable")
	}
	dir := g.WorkDir
	if dir == "" && !strings.Contains(g.Exe, "://") {
		dir = filepath.Dir(g.Exe)
	}
	return shellExec(g.Exe, g.Args, dir)
}

func openPath(p string) error { return shellExec(p, "", "") }

func revealFile(p string) error {
	cmd := exec.Command("explorer.exe", "/select,", p)
	return cmd.Start()
}

func hiddenCmd(name string, args ...string) *exec.Cmd {
	c := exec.Command(name, args...)
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
	return c
}

// ---------------------------------------------------------------- processes

func snapshotProcs() []procInfo {
	h, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return nil
	}
	defer windows.CloseHandle(h)
	var e windows.ProcessEntry32
	e.Size = uint32(unsafe.Sizeof(e))
	var out []procInfo
	for err = windows.Process32First(h, &e); err == nil; err = windows.Process32Next(h, &e) {
		out = append(out, procInfo{PID: e.ProcessID, PPID: e.ParentProcessID, Name: strings.ToLower(windows.UTF16ToString(e.ExeFile[:]))})
	}
	return out
}

func procPath(pid uint32) string {
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		return ""
	}
	defer windows.CloseHandle(h)
	buf := make([]uint16, 1024)
	n := uint32(len(buf))
	if windows.QueryFullProcessImageName(h, 0, &buf[0], &n) != nil {
		return ""
	}
	return windows.UTF16ToString(buf[:n])
}

func descendants(root uint32, procs []procInfo) []uint32 {
	children := map[uint32][]uint32{}
	for _, p := range procs {
		if p.PID != p.PPID {
			children[p.PPID] = append(children[p.PPID], p.PID)
		}
	}
	out := []uint32{root}
	seen := map[uint32]bool{root: true}
	for i := 0; i < len(out); i++ {
		for _, c := range children[out[i]] {
			if !seen[c] {
				seen[c] = true
				out = append(out, c)
			}
		}
	}
	return out
}

func workingSet(h windows.Handle) uint64 {
	var c processMemoryCounters
	c.CB = uint32(unsafe.Sizeof(c))
	r, _, _ := procGetProcessMemory.Call(uintptr(h), uintptr(unsafe.Pointer(&c)), uintptr(c.CB))
	if r == 0 {
		return 0
	}
	return uint64(c.WorkingSetSize)
}

func processTreeMemory(root uint32) (uint64, int) {
	pids := descendants(root, snapshotProcs())
	var total uint64
	for _, pid := range pids {
		h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
		if err != nil {
			continue
		}
		total += workingSet(h)
		windows.CloseHandle(h)
	}
	return total, len(pids)
}

func trimPIDs(pids []uint32) int64 {
	var freed int64
	for _, pid := range pids {
		h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION|windows.PROCESS_SET_QUOTA, false, pid)
		if err != nil {
			continue
		}
		before := workingSet(h)
		procEmptyWorkingSet.Call(uintptr(h))
		after := workingSet(h)
		windows.CloseHandle(h)
		if before > after {
			freed += int64(before - after)
		}
	}
	return freed
}

func trimProcessTree(root uint32) int64 {
	return trimPIDs(descendants(root, snapshotProcs()))
}

var neverTrim = map[string]bool{
	"system": true, "registry": true, "smss.exe": true, "csrss.exe": true, "wininit.exe": true,
	"winlogon.exe": true, "services.exe": true, "lsass.exe": true, "dwm.exe": true,
	"audiodg.exe": true, "memory compression": true, "fontdrvhost.exe": true,
}

// trimAll empties the working set of every process we may touch, except
// games and system-critical processes.
func trimAll(exclude map[uint32]bool) int64 {
	var pids []uint32
	for _, p := range snapshotProcs() {
		if p.PID == 0 || exclude[p.PID] || neverTrim[p.Name] {
			continue
		}
		pids = append(pids, p.PID)
	}
	return trimPIDs(pids)
}

func systemMemory() (total, avail uint64, load uint32) {
	var m memoryStatusEx
	m.Length = uint32(unsafe.Sizeof(m))
	r, _, _ := procGlobalMemStatus.Call(uintptr(unsafe.Pointer(&m)))
	if r == 0 {
		return 0, 0, 0
	}
	return m.TotalPhys, m.AvailPhys, m.MemoryLoad
}

func priorityClass(cls string) uint32 {
	switch cls {
	case "high":
		return windows.HIGH_PRIORITY_CLASS
	case "above":
		return windows.ABOVE_NORMAL_PRIORITY_CLASS
	case "below":
		return windows.BELOW_NORMAL_PRIORITY_CLASS
	case "idle":
		return windows.IDLE_PRIORITY_CLASS
	}
	return windows.NORMAL_PRIORITY_CLASS
}

func setProcPriority(pid uint32, cls string) error {
	h, err := windows.OpenProcess(windows.PROCESS_SET_INFORMATION, false, pid)
	if err != nil {
		return err
	}
	defer windows.CloseHandle(h)
	return windows.SetPriorityClass(h, priorityClass(cls))
}

func setTreePriority(root uint32, cls string) {
	for _, pid := range descendants(root, snapshotProcs()) {
		_ = setProcPriority(pid, cls)
	}
}

// ---------------------------------------------------------------- power plan

const highPerfScheme = "8c5e7fda-e8bf-4a96-9a85-a6e23a8c635c"

var guidRe = regexp.MustCompile(`[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}`)

func activePowerScheme() string {
	out, err := hiddenCmd("powercfg", "/getactivescheme").Output()
	if err != nil {
		return ""
	}
	return strings.ToLower(guidRe.FindString(string(out)))
}

func setPowerScheme(guid string) error {
	if guid == "" {
		return nil
	}
	return hiddenCmd("powercfg", "/setactive", guid).Run()
}

// ---------------------------------------------------------------- system

func setAutostart(on bool) error {
	k, _, err := registry.CreateKey(registry.CURRENT_USER, `Software\Microsoft\Windows\CurrentVersion\Run`, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer k.Close()
	if !on {
		err = k.DeleteValue("Lumen")
		if errors.Is(err, registry.ErrNotExist) || errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	return k.SetStringValue("Lumen", `"`+exe+`" --autostart`)
}

func knownFolder(name string) (string, error) {
	id := windows.FOLDERID_Pictures
	if name == "videos" {
		id = windows.FOLDERID_Videos
	}
	return windows.KnownFolderPath(id, 0)
}

// ---------------------------------------------------------------- screen capture (tour)

func captureScreen() ([]byte, error) {
	user32 := windows.NewLazySystemDLL("user32.dll")
	gdi32 := windows.NewLazySystemDLL("gdi32.dll")
	getDC, releaseDC := user32.NewProc("GetDC"), user32.NewProc("ReleaseDC")
	metrics := user32.NewProc("GetSystemMetrics")
	createDC, createBmp := gdi32.NewProc("CreateCompatibleDC"), gdi32.NewProc("CreateCompatibleBitmap")
	selectObj, bitBlt, delDC := gdi32.NewProc("SelectObject"), gdi32.NewProc("BitBlt"), gdi32.NewProc("DeleteDC")
	getDIBits, delObj := gdi32.NewProc("GetDIBits"), gdi32.NewProc("DeleteObject")

	w, _, _ := metrics.Call(0)
	h, _, _ := metrics.Call(1)
	if w == 0 || h == 0 {
		return nil, errors.New("écran introuvable")
	}
	screen, _, _ := getDC.Call(0)
	defer releaseDC.Call(0, screen)
	mem, _, _ := createDC.Call(screen)
	defer delDC.Call(mem)
	bmp, _, _ := createBmp.Call(screen, w, h)
	defer delObj.Call(bmp)
	old, _, _ := selectObj.Call(mem, bmp)
	bitBlt.Call(mem, 0, 0, w, h, screen, 0, 0, 0x00CC0020|0x40000000)
	selectObj.Call(mem, old)
	type bih struct {
		Size          uint32
		Width, Height int32
		Planes, Bits  uint16
		Compression   uint32
		SizeImage     uint32
		X, Y          int32
		Used, Imp     uint32
		Colors        [4]uint32
	}
	bi := bih{Size: 40, Width: int32(w), Height: -int32(h), Planes: 1, Bits: 32}
	pix := make([]byte, int(w)*int(h)*4)
	if r, _, _ := getDIBits.Call(screen, bmp, 0, h, uintptr(unsafe.Pointer(&pix[0])), uintptr(unsafe.Pointer(&bi)), 0); r == 0 {
		return nil, errors.New("GetDIBits a échoué")
	}
	img := image.NewRGBA(image.Rect(0, 0, int(w), int(h)))
	for i := 0; i < len(pix); i += 4 {
		img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = pix[i+2], pix[i+1], pix[i], 255
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
