// AnalyseEspace : montre ce qui prend de la place sur le PC.
// Ne supprime RIEN, il lit seulement et écrit un rapport sur le Bureau.
package main

import (
	"bufio"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

const maxDepth = 3

var (
	k32          = syscall.NewLazyDLL("kernel32.dll")
	getFreeSpace = k32.NewProc("GetDiskFreeSpaceExW")
	getDriveType = k32.NewProc("GetDriveTypeW")
)

func human(b int64) string {
	f := float64(b)
	for _, u := range []string{"o", "Ko", "Mo", "Go"} {
		if f < 1024 {
			return fmt.Sprintf("%.1f %s", f, u)
		}
		f /= 1024
	}
	return fmt.Sprintf("%.2f To", f)
}

func diskSpace(root string) (free, total int64, ok bool) {
	p, _ := syscall.UTF16PtrFromString(root)
	var avail, tot, fr uint64
	r, _, _ := getFreeSpace.Call(uintptr(unsafe.Pointer(p)),
		uintptr(unsafe.Pointer(&avail)), uintptr(unsafe.Pointer(&tot)), uintptr(unsafe.Pointer(&fr)))
	return int64(fr), int64(tot), r != 0
}

func fixedDrives() []string {
	var out []string
	for d := 'C'; d <= 'Z'; d++ {
		root := string(d) + `:\`
		p, _ := syscall.UTF16PtrFromString(root)
		t, _, _ := getDriveType.Call(uintptr(unsafe.Pointer(p)))
		if t == 3 { // DRIVE_FIXED
			out = append(out, root)
		}
	}
	return out
}

type fileInfo struct {
	path string
	size int64
}

type scan struct {
	dirs  map[string]int64 // taille cumulée des dossiers jusqu'à maxDepth
	files []fileInfo       // gros fichiers (> 500 Mo)
	count int
}

func (s *scan) walk(root string) {
	last := time.Now()
	filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			if d != nil && d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if d.IsDir() || !d.Type().IsRegular() {
			return nil
		}
		info, e := d.Info()
		if e != nil {
			return nil
		}
		sz := info.Size()
		s.count++
		if sz > 500<<20 {
			s.files = append(s.files, fileInfo{p, sz})
		}
		rel := strings.TrimPrefix(filepath.Dir(p), root)
		parts := []string{}
		if rel != "" {
			parts = strings.Split(rel, `\`)
		}
		s.dirs[root] += sz
		cur := strings.TrimSuffix(root, `\`)
		for i := 0; i < len(parts) && i < maxDepth; i++ {
			cur += `\` + parts[i]
			s.dirs[cur] += sz
		}
		if time.Since(last) > time.Second {
			last = time.Now()
			fmt.Printf("\r  %d fichiers analysés...   ", s.count)
		}
		return nil
	})
	fmt.Printf("\r  %d fichiers analysés.          \n", s.count)
}

func children(dirs map[string]int64, parent string) []fileInfo {
	parent = strings.TrimSuffix(parent, `\`)
	var out []fileInfo
	for k, v := range dirs {
		if filepath.Dir(k) == parent || (strings.HasSuffix(filepath.Dir(k), `\`) && strings.TrimSuffix(filepath.Dir(k), `\`) == parent) {
			if k != parent && k != parent+`\` {
				out = append(out, fileInfo{k, v})
			}
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].size > out[j].size })
	return out
}

func dirSize(p string) int64 {
	var n int64
	filepath.WalkDir(p, func(_ string, d fs.DirEntry, err error) error {
		if err == nil && d.Type().IsRegular() {
			if i, e := d.Info(); e == nil {
				n += i.Size()
			}
		}
		return nil
	})
	return n
}

func main() {
	in := bufio.NewReader(os.Stdin)
	defer func() {
		fmt.Print("\nAppuie sur Entrée pour fermer...")
		in.ReadString('\n')
	}()

	var rep strings.Builder
	out := func(format string, a ...any) {
		s := fmt.Sprintf(format, a...)
		fmt.Print(s)
		rep.WriteString(strings.ReplaceAll(s, "\n", "\r\n"))
	}

	fmt.Println("=== Analyse de l'espace disque (ne supprime rien) ===")
	fmt.Print("Ça peut prendre quelques minutes...\n\n")

	drives := fixedDrives()
	s := &scan{dirs: map[string]int64{}}

	out("=== DISQUES ===\n")
	for _, d := range drives {
		if free, total, ok := diskSpace(d); ok {
			out("  %s  %s utilisés sur %s  (libre : %s)\n", d, human(total-free), human(total), human(free))
		}
	}
	for _, d := range drives {
		fmt.Printf("\nAnalyse de %s\n", d)
		s.walk(d)
	}

	out("\n=== CE QUI PREND LE PLUS DE PLACE (par dossier) ===\n")
	for _, d := range drives {
		out("\n[%s]\n", d)
		for i, c1 := range children(s.dirs, d) {
			if i >= 10 || c1.size < 1<<30 {
				break
			}
			out("  %10s  %s\n", human(c1.size), c1.path)
			for j, c2 := range children(s.dirs, c1.path) {
				if j >= 6 || c2.size < 500<<20 {
					break
				}
				out("      %10s  %s\n", human(c2.size), c2.path)
				for k, c3 := range children(s.dirs, c2.path) {
					if k >= 4 || c3.size < 500<<20 {
						break
					}
					out("          %10s  %s\n", human(c3.size), c3.path)
				}
			}
		}
	}

	out("\n=== PLUS GROS FICHIERS ===\n")
	sort.Slice(s.files, func(i, j int) bool { return s.files[i].size > s.files[j].size })
	for i, f := range s.files {
		if i >= 25 {
			break
		}
		out("  %10s  %s\n", human(f.size), f.path)
	}

	out("\n=== TRUCS QU'ON PEUT SOUVENT VIDER ===\n")
	home := os.Getenv("USERPROFILE")
	local := os.Getenv("LOCALAPPDATA")
	hogs := []struct{ name, path string }{
		{"Fichiers temporaires", os.Getenv("TEMP")},
		{"Temp Windows", `C:\Windows\Temp`},
		{"Ancien Windows (Windows.old)", `C:\Windows.old`},
		{"Mises à jour Windows téléchargées", `C:\Windows\SoftwareDistribution\Download`},
		{"Téléchargements", filepath.Join(home, "Downloads")},
		{"Vidéos", filepath.Join(home, "Videos")},
		{"Cache shaders NVIDIA", filepath.Join(local, "NVIDIA", "DXCache")},
		{"Cache shaders AMD", filepath.Join(local, "AMD", "DxCache")},
		{"Cache DirectX", filepath.Join(local, "D3DSCache")},
		{"Rapports de plantage", filepath.Join(local, "CrashDumps")},
		{"Cache Discord", filepath.Join(os.Getenv("APPDATA"), "discord", "Cache")},
	}
	for _, d := range drives {
		hogs = append(hogs, struct{ name, path string }{"Corbeille " + d, d + `$Recycle.Bin`})
		hogs = append(hogs, struct{ name, path string }{"Clips Medal " + d, d + `Medal`})
	}
	hogs = append(hogs, struct{ name, path string }{"Clips Medal (Vidéos)", filepath.Join(home, "Videos", "Medal")})
	for _, h := range hogs {
		if h.path == "" {
			continue
		}
		if st, err := os.Stat(h.path); err == nil && st.IsDir() {
			if n := dirSize(h.path); n > 100<<20 {
				out("  %10s  %-35s %s\n", human(n), h.name, h.path)
			}
		}
	}
	for _, f := range []string{`C:\hiberfil.sys`, `C:\pagefile.sys`} {
		if st, err := os.Stat(f); err == nil {
			out("  %10s  %-35s %s (fichier système)\n", human(st.Size()), filepath.Base(f), f)
		}
	}
	out("\nAstuce : les jeux (Steam, Epic, Riot...) se désinstallent depuis leur launcher.\n")

	desk := filepath.Join(home, "Desktop")
	if _, err := os.Stat(desk); err != nil {
		desk = home
	}
	reportPath := filepath.Join(desk, "RapportEspace.txt")
	if err := os.WriteFile(reportPath, []byte("\ufeff"+rep.String()), 0644); err == nil {
		fmt.Println("\nRapport enregistré :", reportPath)
		exec.Command("notepad.exe", reportPath).Start()
	}
}
