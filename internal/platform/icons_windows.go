//go:build windows

package platform

import (
	"errors"
	"image"
	"unsafe"
)

var (
	procGetIconInfo = user32.NewProc("GetIconInfo")
	procDestroyIcon = user32.NewProc("DestroyIcon")
)

type shFileInfoW struct {
	HIcon         uintptr
	IIcon         int32
	DwAttributes  uint32
	SzDisplayName [260]uint16
	SzTypeName    [80]uint16
}

type iconInfo struct {
	FIcon    int32
	XHotspot uint32
	YHotspot uint32
	HbmMask  uintptr
	HbmColor uintptr
}

type bitmap struct {
	BmType       int32
	BmWidth      int32
	BmHeight     int32
	BmWidthBytes int32
	BmPlanes     uint16
	BmBitsPixel  uint16
	BmBits       uintptr
}

const (
	shgfiIcon      = 0x000000100
	shgfiLargeIcon = 0x000000000
	biRGB          = 0
)

// ExtractFileIcon returns the shell icon for a file, shortcut or executable.
// It asks the shell for a large icon and converts the HICON to RGBA pixels.
func ExtractFileIcon(path string, large bool) (*image.RGBA, error) {
	if path == "" {
		return nil, errors.New("empty icon path")
	}
	var sfi shFileInfoW
	flags := uintptr(shgfiIcon)
	if large {
		flags |= shgfiLargeIcon
	}
	p := u16Ptr(path)
	if p == nil {
		return nil, errors.New("invalid path")
	}
	r, _, _ := procSHGetFileInfoW.Call(uintptr(unsafe.Pointer(p)), 0, uintptr(unsafe.Pointer(&sfi)),
		unsafe.Sizeof(sfi), flags)
	if r == 0 || sfi.HIcon == 0 {
		return nil, errors.New("no shell icon available")
	}
	defer procDestroyIcon.Call(sfi.HIcon)
	return hiconToRGBA(sfi.HIcon)
}

func hiconToRGBA(hicon uintptr) (*image.RGBA, error) {
	var ii iconInfo
	r, _, _ := procGetIconInfo.Call(hicon, uintptr(unsafe.Pointer(&ii)))
	if r == 0 {
		return nil, errors.New("GetIconInfo failed")
	}
	if ii.HbmColor != 0 {
		defer procDeleteObject.Call(ii.HbmColor)
	}
	if ii.HbmMask != 0 {
		defer procDeleteObject.Call(ii.HbmMask)
	}
	if ii.HbmColor == 0 {
		return nil, errors.New("monochrome icon unsupported")
	}

	var bm bitmap
	procGetObjectW.Call(ii.HbmColor, unsafe.Sizeof(bm), uintptr(unsafe.Pointer(&bm)))
	w, h := int(bm.BmWidth), int(bm.BmHeight)
	if w <= 0 || h <= 0 || w > 512 || h > 512 {
		w, h = 32, 32
	}

	screenDC, _, _ := procGetDC.Call(0)
	if screenDC == 0 {
		return nil, errors.New("GetDC failed")
	}
	defer procReleaseDC.Call(0, screenDC)

	var bi bitmapInfoHeader
	bi.BiSize = uint32(unsafe.Sizeof(bi))
	bi.BiWidth = int32(w)
	bi.BiHeight = -int32(h)
	bi.BiPlanes = 1
	bi.BiBitCount = 32
	bi.BiCompression = biRGB

	buf := make([]byte, w*h*4)
	lines, _, _ := procGetDIBits.Call(screenDC, ii.HbmColor, 0, uintptr(h),
		uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&bi)), dibRGBColors)
	if lines == 0 {
		return nil, errors.New("GetDIBits failed")
	}

	hasAlpha := false
	for i := 3; i < len(buf); i += 4 {
		if buf[i] != 0 {
			hasAlpha = true
			break
		}
	}

	// Some 32-bit icons do not carry alpha and rely on the AND mask instead.
	var mask []byte
	maskStride := ((w + 31) / 32) * 4
	if !hasAlpha && ii.HbmMask != 0 {
		mask = make([]byte, maskStride*h)
		var mbi bitmapInfoHeader
		mbi.BiSize = uint32(unsafe.Sizeof(mbi))
		mbi.BiWidth = int32(w)
		mbi.BiHeight = -int32(h)
		mbi.BiPlanes = 1
		mbi.BiBitCount = 1
		mbi.BiCompression = biRGB
		mlines, _, _ := procGetDIBits.Call(screenDC, ii.HbmMask, 0, uintptr(h),
			uintptr(unsafe.Pointer(&mask[0])), uintptr(unsafe.Pointer(&mbi)), dibRGBColors)
		if mlines == 0 {
			mask = nil
		}
	}

	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			si := y*w*4 + x*4
			di := y*img.Stride + x*4
			img.Pix[di+0] = buf[si+2]
			img.Pix[di+1] = buf[si+1]
			img.Pix[di+2] = buf[si+0]
			alpha := buf[si+3]
			if !hasAlpha {
				if mask != nil {
					bit := mask[y*maskStride+x/8] & (0x80 >> uint(x%8))
					if bit != 0 {
						alpha = 0
					} else {
						alpha = 255
					}
				} else {
					alpha = 255
				}
			}
			img.Pix[di+3] = alpha
		}
	}
	return img, nil
}
