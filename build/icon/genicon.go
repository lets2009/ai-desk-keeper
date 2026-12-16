//go:build ignore

// genicon draws the AI Remote Keeper icon ("((•))", standing by to receive) and writes PNGs, a Windows .ico and tray icons.
// Run: go run build/icon/genicon.go build/icon && cp build/icon/tray-*.png build/icon/appicon.png cmd/remotekeeper-app/icons/
package main

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
)

const ss = 4 // supersampling

func main() {
	out := os.Args[1]
	big := draw(1024, true, color.RGBA{255, 255, 255, 255})
	save(filepath.Join(out, "appicon.png"), big)
	var icoPNGs [][]byte
	for _, n := range []int{16, 24, 32, 48, 64, 128, 256} {
		var b bytes.Buffer
		_ = png.Encode(&b, draw(n, true, color.RGBA{255, 255, 255, 255}))
		icoPNGs = append(icoPNGs, b.Bytes())
	}
	writeICO(filepath.Join(out, "appicon.ico"), []int{16, 24, 32, 48, 64, 128, 256}, icoPNGs)
	// Tray: symbol only. Black on transparent = macOS template; light/dark variants for others.
	save(filepath.Join(out, "tray-template.png"), draw(44, false, color.RGBA{0, 0, 0, 255}))
	save(filepath.Join(out, "tray-light.png"), draw(64, false, color.RGBA{30, 41, 59, 255}))
	save(filepath.Join(out, "tray-dark.png"), draw(64, false, color.RGBA{241, 245, 249, 255}))
}

func draw(n int, background bool, fg color.RGBA) image.Image {
	N := n * ss
	img := image.NewRGBA(image.Rect(0, 0, n, n))
	acc := make([][4]float64, n*n)
	r := float64(N) * 0.22 // corner radius
	pad := 0.0
	if background {
		pad = float64(N) * 0.06
	}
	for y := 0; y < N; y++ {
		for x := 0; x < N; x++ {
			fx, fy := float64(x)+0.5, float64(y)+0.5
			var c [4]float64
			if background && inRoundRect(fx, fy, pad, float64(N)-pad, r) {
				t := fy / float64(N) // gradient blue -> teal
				c = [4]float64{lerp(47, 13, t), lerp(111, 148, t), lerp(237, 136, t), 255}
			}
			if symbol(fx/float64(N), fy/float64(N), background) {
				c = [4]float64{float64(fg.R), float64(fg.G), float64(fg.B), 255}
			}
			i := (y/ss)*n + x/ss
			for k := 0; k < 4; k++ {
				if k < 3 {
					acc[i][k] += c[k] * c[3] / 255
				} else {
					acc[i][k] += c[3]
				}
			}
		}
	}
	for i, a := range acc {
		alpha := a[3] / (ss * ss)
		var px color.RGBA
		if alpha > 0 {
			px = color.RGBA{uint8(a[0] / a[3] * 255), uint8(a[1] / a[3] * 255), uint8(a[2] / a[3] * 255), uint8(alpha)}
		}
		img.SetRGBA(i%n, i/n, px)
	}
	return img
}

// symbol: "((•))" — a dot with two arcs on each side: standing by to receive.
func symbol(x, y float64, bg bool) bool {
	s, ox, oy := 1.0, 0.0, 0.0
	if bg {
		s, ox, oy = 0.70, 0.15, 0.15
	}
	x, y = (x-ox)/s, (y-oy)/s
	cx, cy := 0.5, 0.5
	d := math.Hypot(x-cx, y-cy)
	if d <= 0.11 {
		return true
	}
	ang := math.Abs(math.Atan2(cy-y, x-cx)) // 0 = right, pi = left
	side := ang < 0.72 || ang > math.Pi-0.72
	if !side {
		return false
	}
	for _, rr := range []float64{0.27, 0.43} {
		if math.Abs(d-rr) <= 0.055 {
			return true
		}
	}
	return false
}

func inRoundRect(x, y, lo, hi, r float64) bool {
	if x < lo || y < lo || x > hi || y > hi {
		return false
	}
	cx := math.Min(math.Max(x, lo+r), hi-r)
	cy := math.Min(math.Max(y, lo+r), hi-r)
	return math.Hypot(x-cx, y-cy) <= r
}

func lerp(a, b, t float64) float64 { return a + (b-a)*t }

func save(p string, img image.Image) {
	f, err := os.Create(p)
	if err != nil {
		panic(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		panic(err)
	}
}

func writeICO(p string, sizes []int, pngs [][]byte) {
	var b bytes.Buffer
	_ = binary.Write(&b, binary.LittleEndian, []uint16{0, 1, uint16(len(pngs))})
	off := 6 + 16*len(pngs)
	for i, data := range pngs {
		w := uint8(sizes[i])
		if sizes[i] >= 256 {
			w = 0
		}
		b.Write([]byte{w, w, 0, 0})
		_ = binary.Write(&b, binary.LittleEndian, []uint16{1, 32})
		_ = binary.Write(&b, binary.LittleEndian, []uint32{uint32(len(data)), uint32(off)})
		off += len(data)
	}
	for _, data := range pngs {
		b.Write(data)
	}
	if err := os.WriteFile(p, b.Bytes(), 0o644); err != nil {
		panic(err)
	}
}
