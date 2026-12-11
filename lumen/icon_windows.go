//go:build windows

package main

import (
	"image"
	goruntime "runtime"
	"unsafe"

	"golang.org/x/sys/windows"
)

var procPrivateExtractIcons = moduser32.NewProc("PrivateExtractIconsW")

// loadIcon returns the largest icon (up to 256 px) of an .exe, .dll or .ico file.
func loadIcon(path string) image.Image {
	goruntime.LockOSThread()
	defer goruntime.UnlockOSThread()
	p, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return nil
	}
	for _, size := range []int{256, 128, 96, 64, 48} {
		var h uintptr
		var id uint32
		n, _, _ := procPrivateExtractIcons.Call(uintptr(unsafe.Pointer(p)), 0, uintptr(size), uintptr(size),
			uintptr(unsafe.Pointer(&h)), uintptr(unsafe.Pointer(&id)), 1, 0)
		if n == 0 || n == 0xFFFFFFFF || h == 0 {
			continue
		}
		img := hiconImage(h)
		procDestroyIcon.Call(h)
		if img != nil && !blankIcon(img) {
			return img
		}
	}
	return nil
}

func hiconImage(h uintptr) *image.NRGBA {
	var ii iconInfo
	if r, _, _ := procGetIconInfo.Call(h, uintptr(unsafe.Pointer(&ii))); r == 0 {
		return nil
	}
	defer procDeleteObject.Call(ii.HbmMask)
	if ii.HbmColor == 0 {
		return nil
	}
	defer procDeleteObject.Call(ii.HbmColor)
	var bm bitmapT
	procGetObject.Call(ii.HbmColor, unsafe.Sizeof(bm), uintptr(unsafe.Pointer(&bm)))
	w, hh := int(bm.Width), int(bm.Height)
	if w <= 0 || hh <= 0 || w > 512 || hh > 512 {
		return nil
	}
	dc, _, _ := procGetDC.Call(0)
	defer procReleaseDC.Call(0, dc)
	read := func(hbm uintptr) []byte {
		bi := bitmapInfo{Size: 40, Width: int32(w), Height: -int32(hh), Planes: 1, BitCount: 32}
		pix := make([]byte, w*hh*4)
		if r, _, _ := procGetDIBits.Call(dc, hbm, 0, uintptr(hh), uintptr(unsafe.Pointer(&pix[0])), uintptr(unsafe.Pointer(&bi)), 0); r == 0 {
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
		for i := 0; i < w*hh; i++ {
			if mask == nil || mask[i*4] == 0 {
				pix[i*4+3] = 255
			}
		}
	}
	img := image.NewNRGBA(image.Rect(0, 0, w, hh))
	for i := 0; i < w*hh; i++ {
		img.Pix[i*4], img.Pix[i*4+1], img.Pix[i*4+2], img.Pix[i*4+3] = pix[i*4+2], pix[i*4+1], pix[i*4], pix[i*4+3]
	}
	return img
}
