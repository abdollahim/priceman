package main

import (
	"image/color"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"pricewatch/internal/core"
)

// iconSize controls the size of every item icon. Change it to make icons bigger.
const iconSize float32 = 40

// flagTextSize controls the size of currency flag emoji.
const flagTextSize float32 = 22

var (
	svgGold = fyne.NewStaticResource("gold.svg", []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 64 64">
<circle cx="32" cy="32" r="29" fill="#E0B43C" stroke="#8A6518" stroke-width="4"/>
<circle cx="32" cy="32" r="17" fill="#F7DC7A" stroke="#8A6518" stroke-width="2"/>
<path d="M24 32 L32 22 L40 32 L32 42 Z" fill="#C99A2E"/>
</svg>`))

	svgSilver = fyne.NewStaticResource("silver.svg", []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 64 64">
<circle cx="32" cy="32" r="29" fill="#AEB6C2" stroke="#5B6470" stroke-width="4"/>
<circle cx="32" cy="32" r="17" fill="#E6EBF2" stroke="#5B6470" stroke-width="2"/>
<path d="M24 32 L32 22 L40 32 L32 42 Z" fill="#9AA3B0"/>
</svg>`))

	svgCoin = fyne.NewStaticResource("coin.svg", []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 64 64">
<circle cx="32" cy="32" r="29" fill="#D4A72C" stroke="#7A5A12" stroke-width="4"/>
<circle cx="32" cy="32" r="21" fill="none" stroke="#7A5A12" stroke-width="2"/>
<circle cx="32" cy="32" r="12" fill="#F3CF62" stroke="#7A5A12" stroke-width="2"/>
</svg>`))
)

// iconFor returns the icon for one item:
// flag emoji for currency, vector medal/coin for metals and coins,
// a colored circle with the symbol for crypto.
func iconFor(it core.Item) fyne.CanvasObject {
	switch {
	case it.Group == "currency":
		return sized(canvas.NewText(it.Icon, color.White), iconSize)
	case it.Group == "gold" && strings.HasPrefix(it.ID, "silver"):
		return sized(widget.NewIcon(svgSilver), iconSize)
	case it.Group == "gold":
		return sized(widget.NewIcon(svgGold), iconSize)
	case it.Group == "coin":
		return sized(widget.NewIcon(svgCoin), iconSize)
	default:
		return cryptoIcon(it)
	}
}

// cryptoIcon draws a colored circle with the coin symbol inside.
func cryptoIcon(it core.Item) fyne.CanvasObject {
	label := strings.ToUpper(it.ID)
	if len(label) > 4 {
		label = label[:4]
	}
	circle := canvas.NewCircle(cryptoColor(it.ID))
	txt := canvas.NewText(label, color.White)
	txt.TextSize = 10
	txt.TextStyle = fyne.TextStyle{Bold: true}
	return sized(container.NewStack(circle, container.NewCenter(txt)), iconSize)
}

// sized forces a minimum size so the icon does not shrink to its content.
func sized(obj fyne.CanvasObject, s float32) fyne.CanvasObject {
	spacer := canvas.NewRectangle(color.Transparent)
	spacer.SetMinSize(fyne.NewSize(s, s))
	return container.NewStack(spacer, container.NewCenter(obj))
}

func cryptoColor(id string) color.Color {
	switch id {
	case "btc":
		return color.NRGBA{R: 0xF7, G: 0x93, B: 0x1A, A: 0xFF}
	case "eth":
		return color.NRGBA{R: 0x62, G: 0x7E, B: 0xEA, A: 0xFF}
	case "usdt", "usdc":
		return color.NRGBA{R: 0x26, G: 0xA1, B: 0x7B, A: 0xFF}
	case "bnb":
		return color.NRGBA{R: 0xF3, G: 0xBA, B: 0x2F, A: 0xFF}
	case "xrp":
		return color.NRGBA{R: 0x23, G: 0x29, B: 0x2F, A: 0xFF}
	case "sol":
		return color.NRGBA{R: 0x9C, G: 0x6C, B: 0xF5, A: 0xFF}
	case "trx":
		return color.NRGBA{R: 0xE5, G: 0x40, B: 0x4D, A: 0xFF}
	case "doge":
		return color.NRGBA{R: 0xC2, G: 0xA6, B: 0x33, A: 0xFF}
	}
	return color.NRGBA{R: 0x55, G: 0x55, B: 0x55, A: 0xFF}
}