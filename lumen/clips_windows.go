package main

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

// hideCmd: no console window, below-normal priority (games and Windows go first).
func hideCmd(c *exec.Cmd) {
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000 | 0x00004000} // CREATE_NO_WINDOW | BELOW_NORMAL_PRIORITY_CLASS
}

func videosDir() string {
	if v := os.Getenv("LUMEN_VIDEOS"); v != "" { // tests
		return v
	}
	p, err := knownFolder("videos")
	if err != nil {
		return ""
	}
	return p
}

// fileBusy is true while another program (the clip recorder) still has the file open for writing.
func fileBusy(p string) bool {
	name, err := windows.UTF16PtrFromString(p)
	if err != nil {
		return true
	}
	h, err := windows.CreateFile(name, windows.GENERIC_READ, windows.FILE_SHARE_READ, nil, windows.OPEN_EXISTING, windows.FILE_ATTRIBUTE_NORMAL, 0)
	if err != nil {
		return errors.Is(err, windows.ERROR_SHARING_VIOLATION) || errors.Is(err, windows.ERROR_LOCK_VIOLATION)
	}
	windows.CloseHandle(h)
	return false
}

func ffmpegCandidates() []string {
	local := os.Getenv("LOCALAPPDATA")
	user := os.Getenv("USERPROFILE")
	pf := os.Getenv("ProgramFiles")
	return []string{
		filepath.Join(local, `Microsoft\WinGet\Links\ffmpeg.exe`),
		filepath.Join(user, `scoop\shims\ffmpeg.exe`),
		`C:\ProgramData\chocolatey\bin\ffmpeg.exe`,
		filepath.Join(pf, `ffmpeg\bin\ffmpeg.exe`),
		`C:\ffmpeg\bin\ffmpeg.exe`,
	}
}

func wingetRoots() []string {
	return []string{
		filepath.Join(os.Getenv("LOCALAPPDATA"), `Microsoft\WinGet\Packages`),
		filepath.Join(os.Getenv("ProgramFiles"), `WinGet\Packages`),
	}
}

// recycle sends a file to the Recycle Bin (never a permanent delete).
func recycle(p string) error {
	abs, err := filepath.Abs(p)
	if err != nil {
		return err
	}
	from, err := windows.UTF16FromString(abs)
	if err != nil {
		return err
	}
	from = append(from, 0) // the list ends with two NULs
	type shFileOp struct {
		Hwnd                 uintptr
		Func                 uint32
		From                 *uint16
		To                   *uint16
		Flags                uint16
		AnyOperationsAborted int32
		NameMappings         uintptr
		ProgressTitle        *uint16
	}
	const (
		foDelete        = 3
		fofSilent       = 0x0004
		fofNoConfirm    = 0x0010
		fofAllowUndo    = 0x0040
		fofNoErrorUI    = 0x0400
		fofWantNukeWarn = 0x4000
	)
	op := shFileOp{Func: foDelete, From: &from[0], Flags: fofAllowUndo | fofNoConfirm | fofSilent | fofNoErrorUI | fofWantNukeWarn}
	r, _, _ := windows.NewLazySystemDLL("shell32.dll").NewProc("SHFileOperationW").Call(uintptr(unsafe.Pointer(&op)))
	if r != 0 {
		return errors.New("la Corbeille a refusé le fichier (code " + strconv.Itoa(int(r)) + ")")
	}
	if op.AnyOperationsAborted != 0 {
		return errors.New("opération annulée")
	}
	if _, err := os.Stat(abs); err == nil {
		return errors.New("le fichier est toujours là")
	}
	return nil
}
