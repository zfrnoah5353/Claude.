// EffacerClipsMedal : trouve les dossiers de clips Medal sur le PC
// et envoie leur contenu à la Corbeille (récupérable) après confirmation.
package main

import (
	"bufio"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"
)

type shFileOp struct {
	hwnd                  uintptr
	wFunc                 uint32
	pFrom                 *uint16
	pTo                   *uint16
	fFlags                uint16
	fAnyOperationsAborted int32
	hNameMappings         uintptr
	lpszProgressTitle     *uint16
}

const (
	foDelete          = 0x3
	fofSilent         = 0x4
	fofNoConfirmation = 0x10
	fofAllowUndo      = 0x40
	fofNoErrorUI      = 0x400
)

var shFileOperationW = syscall.NewLazyDLL("shell32.dll").NewProc("SHFileOperationW")

// toRecycleBin envoie les chemins à la Corbeille.
func toRecycleBin(paths []string) error {
	var buf []uint16
	for _, p := range paths {
		u, err := syscall.UTF16FromString(p)
		if err != nil {
			return err
		}
		buf = append(buf, u...) // inclut le \0 de fin
	}
	buf = append(buf, 0) // double \0 final
	op := shFileOp{
		wFunc:  foDelete,
		pFrom:  &buf[0],
		fFlags: fofAllowUndo | fofNoConfirmation | fofNoErrorUI,
	}
	r, _, _ := shFileOperationW.Call(uintptr(unsafe.Pointer(&op)))
	if r != 0 {
		return fmt.Errorf("code d'erreur Windows 0x%X", r)
	}
	if op.fAnyOperationsAborted != 0 {
		return fmt.Errorf("opération annulée")
	}
	return nil
}

func candidates() []string {
	home := os.Getenv("USERPROFILE")
	var c []string
	if home != "" {
		c = append(c,
			filepath.Join(home, "Videos", "Medal"),
			filepath.Join(home, "Vidéos", "Medal"),
			filepath.Join(home, "OneDrive", "Videos", "Medal"),
			filepath.Join(home, "OneDrive", "Vidéos", "Medal"),
			filepath.Join(home, "Medal"),
			filepath.Join(home, "Documents", "Medal"),
		)
	}
	for d := 'C'; d <= 'Z'; d++ {
		root := string(d) + `:\`
		if _, err := os.Stat(root); err != nil {
			continue
		}
		c = append(c,
			root+"Medal",
			root+`Medal\Clips`,
			root+`Videos\Medal`,
		)
	}
	return c
}

func dirStats(dir string) (files int, size int64) {
	filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		if info, e := d.Info(); e == nil {
			files++
			size += info.Size()
		}
		return nil
	})
	return
}

func human(b int64) string {
	f := float64(b)
	for _, u := range []string{"o", "Ko", "Mo", "Go"} {
		if f < 1024 {
			return fmt.Sprintf("%.1f %s", f, u)
		}
		f /= 1024
	}
	return fmt.Sprintf("%.1f To", f)
}

func main() {
	in := bufio.NewReader(os.Stdin)
	pause := func() {
		fmt.Print("\nAppuie sur Entrée pour fermer...")
		in.ReadString('\n')
	}
	defer pause()

	fmt.Println("=== Effacer mes clips Medal ===")
	fmt.Println("Ferme l'appli Medal avant de continuer (clic droit sur l'icône près de l'horloge > Quitter).")
	fmt.Println()

	seen := map[string]bool{}
	var found []string
	for _, c := range candidates() {
		abs, err := filepath.Abs(c)
		if err != nil {
			continue
		}
		key := strings.ToLower(abs)
		if seen[key] {
			continue
		}
		seen[key] = true
		if st, err := os.Stat(abs); err == nil && st.IsDir() {
			// évite de compter deux fois X:\Medal et X:\Medal\Clips
			dup := false
			for _, f := range found {
				if strings.HasPrefix(key, strings.ToLower(f)+`\`) {
					dup = true
				}
			}
			if !dup {
				found = append(found, abs)
			}
		}
	}

	if len(found) == 0 {
		fmt.Println("Aucun dossier Medal trouvé automatiquement.")
		fmt.Println("Dans Medal : Paramètres > Clips > « Dossier des clips », copie le chemin et colle-le ici")
		fmt.Print("Chemin (ou Entrée pour quitter) : ")
		p, _ := in.ReadString('\n')
		p = strings.Trim(strings.TrimSpace(p), `"`)
		if p == "" {
			return
		}
		if st, err := os.Stat(p); err != nil || !st.IsDir() {
			fmt.Println("Ce dossier n'existe pas.")
			return
		}
		found = append(found, p)
	}

	var targets []string
	var total int64
	totalFiles := 0
	fmt.Println("Dossiers trouvés :")
	for _, dir := range found {
		n, s := dirStats(dir)
		fmt.Printf("  %s  ->  %d fichiers, %s\n", dir, n, human(s))
		total += s
		totalFiles += n
		entries, _ := os.ReadDir(dir)
		for _, e := range entries {
			targets = append(targets, filepath.Join(dir, e.Name()))
		}
	}
	if len(targets) == 0 {
		fmt.Println("\nC'est déjà vide, rien à effacer.")
		return
	}

	fmt.Printf("\nTotal : %d fichiers, %s\n", totalFiles, human(total))
	fmt.Println("Tout le contenu (clips, captures, miniatures...) ira dans la CORBEILLE (récupérable).")
	fmt.Print("Tape OUI pour confirmer : ")
	ans, _ := in.ReadString('\n')
	if strings.ToUpper(strings.TrimSpace(ans)) != "OUI" {
		fmt.Println("Annulé, rien n'a été effacé.")
		return
	}

	if err := toRecycleBin(targets); err != nil {
		fmt.Println("Erreur :", err)
		fmt.Println("Vérifie que Medal est bien fermé puis relance.")
		return
	}
	fmt.Printf("\nTerminé : %s envoyés à la Corbeille.\n", human(total))
	fmt.Println("Pour libérer vraiment l'espace : vide la Corbeille.")
	fmt.Println("Les clips déjà mis en ligne sur medal.tv sont à supprimer sur le site.")
}
