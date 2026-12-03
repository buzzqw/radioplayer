package tray

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/png"
	"math"
	"runtime"
	"sync"
)

const iconSize = 64

var (
	iconCacheMu sync.Mutex
	iconCache   = make(map[uint8][]byte, 3)
)

// makeIconBytes returns a cached 64x64 RGBA musical-note icon encoded as PNG (Unix/macOS) or ICO (Windows).
func makeIconBytes(playing, muted bool) []byte {
	var key uint8
	if muted {
		key = 2
	} else if playing {
		key = 1
	}

	iconCacheMu.Lock()
	if b, ok := iconCache[key]; ok {
		iconCacheMu.Unlock()
		return b
	}
	iconCacheMu.Unlock()

	b := buildIconBytes(playing, muted)

	iconCacheMu.Lock()
	iconCache[key] = b
	iconCacheMu.Unlock()
	return b
}

func buildIconBytes(playing, muted bool) []byte {
	return buildIcon(playing, muted, "")
}

// AppIconPNG returns the application icon as a 64x64 PNG.
func AppIconPNG() []byte { return buildIcon(false, false, "png") }

// AppIconICO returns the application icon as a Windows .ico file.
func AppIconICO() []byte { return buildIcon(false, false, "ico") }

func buildIcon(playing, muted bool, forceFormat string) []byte {
	img := image.NewRGBA(image.Rect(0, 0, iconSize, iconSize))

	var bg color.NRGBA
	switch {
	case muted:
		bg = color.NRGBA{180, 50, 50, 220}
	case playing:
		bg = color.NRGBA{30, 160, 90, 220}
	default:
		bg = color.NRGBA{80, 80, 80, 220}
	}

	// Background circle [2, 2, size-2, size-2]
	drawEllipse(img, 2, 2, iconSize-2, iconSize-2, bg)

	// Musical note in white
	noteColor := color.NRGBA{255, 255, 255, 255}
	drawEllipse(img, 14, 38, 30, 50, noteColor)
	drawRect(img, 28, 14, 32, 44, noteColor)
	drawRect(img, 28, 14, 48, 20, noteColor)
	drawRect(img, 28, 24, 44, 30, noteColor)

	if muted {
		drawThickLine(img, 8, 8, iconSize-8, iconSize-8, 5, color.NRGBA{255, 60, 60, 255})
	}

	var pngBuf bytes.Buffer
	_ = png.Encode(&pngBuf, img)
	pngBytes := pngBuf.Bytes()
	if forceFormat != "" {
		if forceFormat == "ico" {
			return wrapPNGAsICO(pngBytes, iconSize, iconSize)
		}
		return pngBytes
	}

	if runtime.GOOS == "windows" {
		return wrapPNGAsICO(pngBytes, iconSize, iconSize)
	}
	return pngBytes
}

func wrapPNGAsICO(pngData []byte, width, height int) []byte {
	var buf bytes.Buffer
	// ICONDIR header (6 bytes)
	_ = binary.Write(&buf, binary.LittleEndian, uint16(0)) // reserved
	_ = binary.Write(&buf, binary.LittleEndian, uint16(1)) // type: ICO
	_ = binary.Write(&buf, binary.LittleEndian, uint16(1)) // image count

	// ICONDIRENTRY (16 bytes)
	w := byte(width)
	h := byte(height)
	if width >= 256 {
		w = 0
	}
	if height >= 256 {
		h = 0
	}
	buf.WriteByte(w)
	buf.WriteByte(h)
	buf.WriteByte(0)                                                  // color palette
	buf.WriteByte(0)                                                  // reserved
	_ = binary.Write(&buf, binary.LittleEndian, uint16(1))            // color planes
	_ = binary.Write(&buf, binary.LittleEndian, uint16(32))           // bits per pixel
	_ = binary.Write(&buf, binary.LittleEndian, uint32(len(pngData))) // size
	_ = binary.Write(&buf, binary.LittleEndian, uint32(22))           // offset
	buf.Write(pngData)
	return buf.Bytes()
}

func drawEllipse(img *image.RGBA, x0, y0, x1, y1 int, c color.NRGBA) {
	cx := float64(x0+x1) / 2.0
	cy := float64(y0+y1) / 2.0
	rx := float64(x1-x0) / 2.0
	ry := float64(y1-y0) / 2.0
	if rx <= 0 || ry <= 0 {
		return
	}
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			dx := (float64(x) + 0.5 - cx) / rx
			dy := (float64(y) + 0.5 - cy) / ry
			if dx*dx+dy*dy <= 1.0 {
				img.Set(x, y, c)
			}
		}
	}
}

func drawRect(img *image.RGBA, x0, y0, x1, y1 int, c color.NRGBA) {
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			img.Set(x, y, c)
		}
	}
}

func drawThickLine(img *image.RGBA, x0, y0, x1, y1, width int, c color.NRGBA) {
	radius := float64(width) / 2.0
	dx := float64(x1 - x0)
	dy := float64(y1 - y0)
	lenSq := dx*dx + dy*dy
	if lenSq == 0 {
		return
	}
	for y := 0; y < iconSize; y++ {
		for x := 0; x < iconSize; x++ {
			t := ((float64(x)-float64(x0))*dx + (float64(y)-float64(y0))*dy) / lenSq
			if t < 0 {
				t = 0
			} else if t > 1 {
				t = 1
			}
			px := float64(x0) + t*dx
			py := float64(y0) + t*dy
			dist := math.Hypot(float64(x)-px, float64(y)-py)
			if dist <= radius {
				img.Set(x, y, c)
			}
		}
	}
}
