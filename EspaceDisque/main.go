package main

import (
	"fmt"
	"strings"
	"syscall"
	"unsafe"
)

var (
	k32          = syscall.NewLazyDLL("kernel32.dll")
	getDrives    = k32.NewProc("GetLogicalDrives")
	getFreeSpace = k32.NewProc("GetDiskFreeSpaceExW")
	getType      = k32.NewProc("GetDriveTypeW")
)

func gb(b uint64) float64 { return float64(b) / (1024 * 1024 * 1024) }

func main() {
	fmt.Println("=== Espace disque ===")
	fmt.Println()
	mask, _, _ := getDrives.Call()
	for i := 0; i < 26; i++ {
		if mask&(1<<uint(i)) == 0 {
			continue
		}
		root := fmt.Sprintf("%c:\\", 'A'+i)
		p, _ := syscall.UTF16PtrFromString(root)
		t, _, _ := getType.Call(uintptr(unsafe.Pointer(p)))
		if t != 2 && t != 3 { // amovible ou fixe
			continue
		}
		var free, total, totalFree uint64
		r, _, _ := getFreeSpace.Call(uintptr(unsafe.Pointer(p)),
			uintptr(unsafe.Pointer(&free)), uintptr(unsafe.Pointer(&total)), uintptr(unsafe.Pointer(&totalFree)))
		if r == 0 || total == 0 {
			continue
		}
		used := total - totalFree
		pct := float64(used) / float64(total) * 100
		n := int(pct / 5)
		bar := strings.Repeat("#", n) + strings.Repeat("-", 20-n)
		alerte := ""
		if pct >= 90 {
			alerte = "  <-- PRESQUE PLEIN !"
		}
		fmt.Printf("%s  [%s] %5.1f%%  utilise %7.1f Go / %7.1f Go  |  libre : %7.1f Go%s\n",
			root, bar, pct, gb(used), gb(total), gb(totalFree), alerte)
	}
	fmt.Println()
	fmt.Print("Appuie sur Entree pour fermer...")
	fmt.Scanln()
}
