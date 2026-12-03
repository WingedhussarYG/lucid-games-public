package main

import (
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"strconv"
)

func appIcon(size int) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, size, size))
	small := size <= 24
	const ss = 4
	for py := 0; py < size; py++ {
		for px := 0; px < size; px++ {
			var sr, sg, sb, sa float64
			for j := 0; j < ss; j++ {
				for i := 0; i < ss; i++ {
					x := (float64(px) + (float64(i)+0.5)/ss) / float64(size)
					y := (float64(py) + (float64(j)+0.5)/ss) / float64(size)
					r, g, b, a := sfIconShade(x, y, small)
					sr += r * a
					sg += g * a
					sb += b * a
					sa += a
				}
			}
			n := float64(ss * ss)
			if sa == 0 {
				continue
			}
			c := func(v float64) uint8 { return uint8(math.Max(0, math.Min(255, v*255+0.5))) }
			img.SetNRGBA(px, py, color.NRGBA{c(sr / sa), c(sg / sa), c(sb / sa), c(sa / n)})
		}
	}
	return img
}

func windowIcons() []image.Image {
	var out []image.Image
	for _, s := range []int{16, 32, 48, 64, 128, 256} {
		out = append(out, appIcon(s))
	}
	return out
}

func writeIcons(dir string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	for _, s := range []int{16, 24, 32, 48, 64, 128, 256, 512, 1024} {
		f, err := os.Create(filepath.Join(dir, "icon-"+strconv.Itoa(s)+".png"))
		if err != nil {
			return err
		}
		err = png.Encode(f, appIcon(s))
		f.Close()
		if err != nil {
			return err
		}
	}
	return nil
}
