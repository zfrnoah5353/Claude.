package main

import (
	"encoding/binary"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf16"
)

type SourceInfo struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Found bool   `json:"found"`
	Path  string `json:"path"`
	Count int    `json:"count"`
}

type procInfo struct {
	PID  uint32
	PPID uint32
	Name string // lower-case base name
}

type captureRoot struct {
	Label string
	Dir   string
	Deep  bool
}

func exists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}

func isDir(p string) bool {
	st, err := os.Stat(p)
	return err == nil && st.IsDir()
}

// normName turns a title into a comparable key: "Rocket League®" -> "rocketleague".
func normName(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func safeName(s string) string {
	var b strings.Builder
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' {
			b.WriteRune(r)
		} else {
			b.WriteByte('_')
		}
	}
	return b.String()
}

func dirSize(dir string) int64 {
	var total int64
	_ = filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.Type()&fs.ModeSymlink != 0 {
			return nil
		}
		if !d.IsDir() {
			if info, e := d.Info(); e == nil {
				total += info.Size()
			}
		}
		return nil
	})
	return total
}

// lnkTarget reads the local target path of a Windows .lnk shortcut.
func lnkTarget(path string) string {
	b, err := os.ReadFile(path)
	if err != nil || len(b) < 0x4c || binary.LittleEndian.Uint32(b) != 0x4c {
		return ""
	}
	flags := binary.LittleEndian.Uint32(b[0x14:])
	off := 0x4c
	if flags&0x01 != 0 { // HasLinkTargetIDList
		if off+2 > len(b) {
			return ""
		}
		off += 2 + int(binary.LittleEndian.Uint16(b[off:]))
	}
	if flags&0x02 == 0 || off+0x1c > len(b) { // HasLinkInfo
		return ""
	}
	li := b[off:]
	liSize := int(binary.LittleEndian.Uint32(li))
	hdrSize := int(binary.LittleEndian.Uint32(li[4:]))
	if liSize > len(li) || liSize < 0x1c {
		return ""
	}
	li = li[:liSize]
	liFlags := binary.LittleEndian.Uint32(li[8:])
	if liFlags&0x01 == 0 {
		return ""
	}
	if hdrSize >= 0x24 && len(li) >= 0x24 {
		uo := int(binary.LittleEndian.Uint32(li[0x1c:]))
		if uo > 0 && uo < len(li) {
			var u []uint16
			for i := uo; i+1 < len(li); i += 2 {
				c := binary.LittleEndian.Uint16(li[i:])
				if c == 0 {
					break
				}
				u = append(u, c)
			}
			if len(u) > 0 {
				return string(utf16.Decode(u))
			}
		}
	}
	lo := int(binary.LittleEndian.Uint32(li[0x10:]))
	if lo <= 0 || lo >= len(li) {
		return ""
	}
	end := lo
	for end < len(li) && li[end] != 0 {
		end++
	}
	return string(li[lo:end])
}

// urlFileTarget reads URL= from an Internet Shortcut (.url) file.
func urlFileTarget(path string) string {
	b, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(string(b), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(strings.ToUpper(line), "URL=") {
			return line[4:]
		}
	}
	return ""
}
