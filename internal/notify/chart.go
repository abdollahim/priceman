package notify

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"

	"golang.org/x/image/font"
	"golang.org/x/image/font/basicfont"
	"golang.org/x/image/math/fixed"

	"pricewatch/internal/core"
)

var (
	colBg   = color.RGBA{0xFF, 0xFF, 0xFF, 0xFF}
	colGrid = color.RGBA{0xE6, 0xE6, 0xE6, 0xFF}
	colText = color.RGBA{0x66, 0x66, 0x66, 0xFF}
	colLine = color.RGBA{0x89, 0x27, 0x31, 0xFF} // tgju chart red
)

// Panel is one chart in a grid.
type Panel struct {
	Title  string
	Points []core.Point
}

// RenderChart draws a single chart as PNG.
func RenderChart(pts []core.Point, w, h int) ([]byte, error) {
	if len(pts) < 2 {
		return nil, errors.New("not enough points to draw")
	}
	img := newCanvas(w, h)
	drawPanel(img, image.Rect(0, 0, w, h), pts, "")
	return encodePNG(img)
}

const headerH = 30

// RenderGrid draws panels in two columns under a title header, as one PNG.
// Each panel is cellW x cellH pixels. Panels with fewer than two points are skipped.
func RenderGrid(title string, panels []Panel, cellW, cellH int) ([]byte, error) {
	if len(panels) == 0 {
		return nil, errors.New("no panels")
	}
	const cols = 2
	rows := (len(panels) + cols - 1) / cols
	img := newCanvas(cols*cellW, headerH+rows*cellH)

	if title != "" {
		drawText(img, 12, 20, title, colText)
	}
	hline(img, 0, cols*cellW-1, headerH-1, colGrid)

	drawn := 0
	for i, p := range panels {
		if len(p.Points) < 2 {
			continue
		}
		x := (i % cols) * cellW
		y := headerH + (i/cols)*cellH
		drawPanel(img, image.Rect(x, y, x+cellW, y+cellH), p.Points, p.Title)
		drawn++
	}
	if drawn == 0 {
		return nil, errors.New("no panel had enough points")
	}
	return encodePNG(img)
}

func newCanvas(w, h int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.Draw(img, img.Bounds(), &image.Uniform{colBg}, image.Point{}, draw.Src)
	return img
}

func encodePNG(img *image.RGBA) ([]byte, error) {
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// drawPanel draws one chart inside rectangle r. An empty title draws no heading.
func drawPanel(img *image.RGBA, r image.Rectangle, pts []core.Point, title string) {
	w, h := r.Dx(), r.Dy()
	ox, oy := r.Min.X, r.Min.Y

	minV, maxV := pts[0].V, pts[0].V
	for _, p := range pts {
		if p.V < minV {
			minV = p.V
		}
		if p.V > maxV {
			maxV = p.V
		}
	}
	if maxV == minV {
		maxV = minV + 1
	}

	const left, right, top, bottom = 64, 20, 30, 30
	plotW := w - left - right
	plotH := h - top - bottom

	if title != "" {
		drawText(img, ox+left, oy+18, title, colText)
	}

	// Horizontal grid lines with price labels.
	for i := 0; i <= 4; i++ {
		y := oy + top + i*plotH/4
		hline(img, ox+left, ox+left+plotW, y, colGrid)
		v := maxV - float64(i)*(maxV-minV)/4
		drawText(img, ox+4, y+5, fmt.Sprintf("%.0f", v), colText)
	}

	// Date labels: first, middle, last point.
	for _, idx := range []int{0, len(pts) / 2, len(pts) - 1} {
		x := ox + left + idx*plotW/(len(pts)-1)
		label := pts[idx].T.Format("01-02")
		tx := x - len(label)*7/2 // basic font is 7px per character
		if tx < ox+left {
			tx = ox + left
		}
		if tx+len(label)*7 > ox+w {
			tx = ox + w - len(label)*7
		}
		drawText(img, tx, oy+h-10, label, colText)
	}

	// The price line.
	var px, py int
	for i, p := range pts {
		x := ox + left + i*plotW/(len(pts)-1)
		y := oy + top + plotH - int((p.V-minV)/(maxV-minV)*float64(plotH))
		if i > 0 {
			drawLine(img, px, py, x, y, colLine)
		}
		px, py = x, y
	}
}

func drawText(img *image.RGBA, x, y int, s string, c color.Color) {
	d := &font.Drawer{
		Dst:  img,
		Src:  image.NewUniform(c),
		Face: basicfont.Face7x13,
		Dot:  fixed.P(x, y),
	}
	d.DrawString(s)
}

func hline(img *image.RGBA, x0, x1, y int, c color.Color) {
	for x := x0; x <= x1; x++ {
		img.Set(x, y, c)
	}
}

// drawLine is Bresenham's algorithm, drawn 2px thick.
func drawLine(img *image.RGBA, x0, y0, x1, y1 int, c color.Color) {
	dx, dy := abs(x1-x0), -abs(y1-y0)
	sx, sy := sign(x0, x1), sign(y0, y1)
	err := dx + dy
	for {
		img.Set(x0, y0, c)
		img.Set(x0+1, y0, c)
		img.Set(x0, y0+1, c)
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