package notify

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/draw"
	"image/png"
)

// RenderLine draws a simple filled-free line chart as PNG.
// No text is drawn (the standard library has no fonts); labels go in the caption.
func RenderLine(values []float64, w, h int) ([]byte, error) {
	if len(values) < 2 {
		return nil, errors.New("not enough points to draw")
	}
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.Draw(img, img.Bounds(), &image.Uniform{color.RGBA{0x17, 0x17, 0x1C, 0xFF}}, image.Point{}, draw.Src)

	minV, maxV := values[0], values[0]
	for _, v := range values {
		if v < minV {
			minV = v
		}
		if v > maxV {
			maxV = v
		}
	}
	if maxV == minV {
		maxV = minV + 1
	}

	const pad = 16
	grid := color.RGBA{0x33, 0x33, 0x3A, 0xFF}
	for i := 0; i <= 4; i++ {
		y := pad + i*(h-2*pad)/4
		for x := pad; x < w-pad; x++ {
			img.Set(x, y, grid)
		}
	}

	line := color.RGBA{0x5B, 0xC0, 0xEB, 0xFF}
	var px, py int
	for i, v := range values {
		x := pad + i*(w-2*pad)/(len(values)-1)
		y := h - pad - int((v-minV)/(maxV-minV)*float64(h-2*pad))
		if i > 0 {
			drawLine(img, px, py, x, y, line)
		}
		px, py = x, y
	}

	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// drawLine is Bresenham's algorithm, thickened to 2px.
func drawLine(img *image.RGBA, x0, y0, x1, y1 int, c color.Color) {
	dx, dy := abs(x1-x0), -abs(y1-y0)
	sx, sy := sign(x0, x1), sign(y0, y1)
	err := dx + dy
	for {
		for ox := 0; ox <= 1; ox++ {
			img.Set(x0+ox, y0, c)
			img.Set(x0, y0+ox, c)
		}
		if x0 == x1 && y0 == y1 {
			return
		}
		e2 := 2 * err
		if e2 >= dy {
			err += dy
			x0 += sx
		}
		if e2 <= dx {
			err += dx
			y0 += sy
		}
	}
}

func abs(a int) int {
	if a < 0 {
		return -a
	}
	return a
}

func sign(a, b int) int {
	if a < b {
		return 1
	}
	return -1
}