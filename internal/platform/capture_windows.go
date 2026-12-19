//go:build windows

package platform

import (
	"errors"
	"image"
	"image/color"
	"unsafe"

	"focusflow/internal/model"
)

type bitmapInfoHeader struct {
	BiSize          uint32
	BiWidth         int32
	BiHeight        int32
	BiPlanes        uint16
	BiBitCount      uint16
	BiCompression   uint32
	BiSizeImage     uint32
	BiXPelsPerMeter int32
	BiYPelsPerMeter int32
	BiClrUsed       uint32
	BiClrImportant  uint32
}

const (
	srcCopy     = 0x00CC0020
	captureBlt  = 0x40000000
	dibRGBColors = 0
)

// CaptureScreen grabs a rectangle of the composed desktop in physical pixels.
// It returns an RGBA image (opaque, top-down).
func CaptureScreen(x, y, w, h int) (*image.RGBA, error) {
	if w <= 0 || h <= 0 {
		return nil, errors.New("invalid capture size")
	}
	if w > 16384 || h > 16384 {
		return nil, errors.New("capture region too large")
	}
	screenDC, _, _ := procGetDC.Call(0)
	if screenDC == 0 {
		return nil, errors.New("GetDC failed")
	}
	defer procReleaseDC.Call(0, screenDC)

	memDC, _, _ := procCreateCompatibleDC.Call(screenDC)
	if memDC == 0 {
		return nil, errors.New("CreateCompatibleDC failed")
	}
	defer procDeleteDC.Call(memDC)

	bmp, _, _ := procCreateCompatibleBmp.Call(screenDC, uintptr(w), uintptr(h))
	if bmp == 0 {
		return nil, errors.New("CreateCompatibleBitmap failed")
	}
	defer procDeleteObject.Call(bmp)

	old, _, _ := procSelectObject.Call(memDC, bmp)
	defer procSelectObject.Call(memDC, old)

	r, _, err := procBitBlt.Call(memDC, 0, 0, uintptr(w), uintptr(h), screenDC, uintptr(int32(x)), uintptr(int32(y)), srcCopy|captureBlt)
	if r == 0 {
		return nil, errors.New("BitBlt failed: " + err.Error())
	}

	var bi bitmapInfoHeader
	bi.BiSize = uint32(unsafe.Sizeof(bi))
	bi.BiWidth = int32(w)
	bi.BiHeight = -int32(h) // top-down
	bi.BiPlanes = 1
	bi.BiBitCount = 32
	bi.BiCompression = 0 // BI_RGB
	bi.BiSizeImage = uint32(w * h * 4)

	buf := make([]byte, w*h*4)
	lines, _, err := procGetDIBits.Call(memDC, bmp, 0, uintptr(h), uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&bi)), dibRGBColors)
	if lines == 0 {
		return nil, errors.New("GetDIBits failed: " + err.Error())
	}

	// GDI returns BGRA; convert to opaque RGBA.
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for i := 0; i < len(buf); i += 4 {
		img.Pix[i+0] = buf[i+2]
		img.Pix[i+1] = buf[i+1]
		img.Pix[i+2] = buf[i+0]
		img.Pix[i+3] = 255
	}
	return img, nil
}

// BoxBlur returns a blurred copy of src. Three separable box passes closely
// approximate a gaussian blur and run in O(w*h) regardless of radius.
func BoxBlur(src *image.RGBA, radius int) *image.RGBA {
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	if radius <= 0 || w == 0 || h == 0 {
		return cloneRGBA(src)
	}
	if radius > 120 {
		radius = 120
	}
	cur := cloneRGBA(src)
	tmp := image.NewRGBA(image.Rect(0, 0, w, h))
	for pass := 0; pass < 3; pass++ {
		blurHorizontal(cur, tmp, radius)
		blurVertical(tmp, cur, radius)
	}
	return cur
}

func cloneRGBA(src *image.RGBA) *image.RGBA {
	b := src.Bounds()
	out := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	copy(out.Pix, src.Pix)
	return out
}

func blurHorizontal(src, dst *image.RGBA, r int) {
	w, h := src.Rect.Dx(), src.Rect.Dy()
	win := 2*r + 1
	for y := 0; y < h; y++ {
		row := src.Pix[y*src.Stride:]
		out := dst.Pix[y*dst.Stride:]
		var sr, sg, sb, sa int
		for k := -r; k <= r; k++ {
			x := k
			if x < 0 {
				x = 0
			} else if x >= w {
				x = w - 1
			}
			o := x * 4
			sr += int(row[o])
			sg += int(row[o+1])
			sb += int(row[o+2])
			sa += int(row[o+3])
		}
		for x := 0; x < w; x++ {
			o := x * 4
			out[o] = uint8(sr / win)
			out[o+1] = uint8(sg / win)
			out[o+2] = uint8(sb / win)
			out[o+3] = uint8(sa / win)
			rem := x - r
			if rem < 0 {
				rem = 0
			}
			add := x + r + 1
			if add >= w {
				add = w - 1
			}
			ro := rem * 4
			ao := add * 4
			sr += int(row[ao]) - int(row[ro])
			sg += int(row[ao+1]) - int(row[ro+1])
			sb += int(row[ao+2]) - int(row[ro+2])
			sa += int(row[ao+3]) - int(row[ro+3])
		}
	}
}

func blurVertical(src, dst *image.RGBA, r int) {
	w, h := src.Rect.Dx(), src.Rect.Dy()
	win := 2*r + 1
	for x := 0; x < w; x++ {
		var sr, sg, sb, sa int
		for k := -r; k <= r; k++ {
			y := k
			if y < 0 {
				y = 0
			} else if y >= h {
				y = h - 1
			}
			o := y*src.Stride + x*4
			sr += int(src.Pix[o])
			sg += int(src.Pix[o+1])
			sb += int(src.Pix[o+2])
			sa += int(src.Pix[o+3])
		}
		for y := 0; y < h; y++ {
			o := y*dst.Stride + x*4
			dst.Pix[o] = uint8(sr / win)
			dst.Pix[o+1] = uint8(sg / win)
			dst.Pix[o+2] = uint8(sb / win)
			dst.Pix[o+3] = uint8(sa / win)
			rem := y - r
			if rem < 0 {
				rem = 0
			}
			add := y + r + 1
			if add >= h {
				add = h - 1
			}
			ro := rem*src.Stride + x*4
			ao := add*src.Stride + x*4
			sr += int(src.Pix[ao]) - int(src.Pix[ro])
			sg += int(src.Pix[ao+1]) - int(src.Pix[ro+1])
			sb += int(src.Pix[ao+2]) - int(src.Pix[ro+2])
			sa += int(src.Pix[ao+3]) - int(src.Pix[ro+3])
		}
	}
}

// BlendBackdrop composites a tint colour at the given opacity over a captured
// backdrop, producing the frosted-glass appearance. When opacity is 1 the
// backdrop is ignored and a solid surface is returned.
func BlendBackdrop(backdrop *image.RGBA, bgHex string, opacity float64) *image.RGBA {
	r, g, b, _ := model.HexToRGB(bgHex)
	if opacity >= 0.999 || backdrop == nil {
		bounds := image.Rect(0, 0, 2, 2)
		if backdrop != nil {
			bounds = image.Rect(0, 0, backdrop.Rect.Dx(), backdrop.Rect.Dy())
		}
		solid := image.NewRGBA(bounds)
		c := color.RGBA{R: r, G: g, B: b, A: 255}
		for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
			for x := bounds.Min.X; x < bounds.Max.X; x++ {
				solid.SetRGBA(x, y, c)
			}
		}
		return solid
	}
	opacity = model.ClampFloat(opacity, 0, 1)
	bounds := backdrop.Bounds()
	w, h := bounds.Dx(), bounds.Dy()
	out := image.NewRGBA(image.Rect(0, 0, w, h))
	a := uint32(opacity*255 + 0.5)
	ia := 255 - a
	for i := 0; i < w*h*4; i += 4 {
		out.Pix[i+0] = uint8((uint32(r)*a + uint32(backdrop.Pix[i+0])*ia + 127) / 255)
		out.Pix[i+1] = uint8((uint32(g)*a + uint32(backdrop.Pix[i+1])*ia + 127) / 255)
		out.Pix[i+2] = uint8((uint32(b)*a + uint32(backdrop.Pix[i+2])*ia + 127) / 255)
		out.Pix[i+3] = 255
	}
	return out
}
