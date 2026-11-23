// rpi-overlay is a fullscreen black canvas for a Raspberry Pi kiosk, with a
// menu driven from the numeric keypad: 4/6/8/2 move, 5 selects.
package main

import (
	"bytes"
	"flag"
	"image/color"
	"image/png"
	"log"
	"os"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"golang.org/x/image/font/gofont/goregular"
)

// Menu entries, in grid order: left to right, top to bottom. The first four
// toggle a figure; their values index game.on and figureColor.
const (
	circle = iota
	square
	ball
	cross
	reset
	hide
)

var items = [...]string{"Circle", "Square", "Ball", "Cross", "Clear", "Hide menu"}

const cols = 3

// move returns the selection after one step on the grid. Edges stop, they do
// not wrap: holding a direction always ends in a predictable corner.
func move(sel, dx, dy int) int {
	x, y := sel%cols+dx, sel/cols+dy
	if x < 0 || x >= cols || y < 0 || y >= len(items)/cols {
		return sel
	}
	return y*cols + x
}

var (
	white = color.RGBA{255, 255, 255, 255}
	light = color.RGBA{200, 200, 200, 255}
	// Menu boxes are solid and far from black: thin outlines on black were
	// barely visible on the panel.
	blue = color.RGBA{40, 70, 140, 255}

	figureColor = [4]color.RGBA{
		{255, 70, 70, 255}, // circle: red
		{255, 210, 0, 255}, // square: yellow
		{0, 220, 120, 255}, // ball: green
		{0, 200, 255, 255}, // cross: cyan
	}
)

type game struct {
	w, h   int
	sel    int
	menu   bool
	on     [4]bool // which figures are drawn
	bx, by float32 // ball position
	vx, vy float32 // ball velocity, pixels per tick
	font   *text.GoTextFaceSource
	shot   string // if set, render one frame to this PNG and exit
}

func pressed(keys ...ebiten.Key) bool {
	for _, k := range keys {
		if inpututil.IsKeyJustPressed(k) {
			return true
		}
	}
	return false
}

func (g *game) Update() error {
	if g.shot != "" {
		return g.saveShot()
	}
	if pressed(ebiten.KeyEscape) {
		return ebiten.Termination
	}

	// Keypad digits are the real input; top-row digits and arrows are accepted
	// so the app can be driven from any keyboard while developing.
	dx, dy, click := 0, 0, false
	switch {
	case pressed(ebiten.KeyNumpad4, ebiten.KeyDigit4, ebiten.KeyArrowLeft):
		dx = -1
	case pressed(ebiten.KeyNumpad6, ebiten.KeyDigit6, ebiten.KeyArrowRight):
		dx = 1
	case pressed(ebiten.KeyNumpad8, ebiten.KeyDigit8, ebiten.KeyArrowUp):
		dy = -1
	case pressed(ebiten.KeyNumpad2, ebiten.KeyDigit2, ebiten.KeyArrowDown):
		dy = 1
	case pressed(ebiten.KeyNumpad5, ebiten.KeyDigit5, ebiten.KeyEnter, ebiten.KeyNumpadEnter):
		click = true
	}
	if dx != 0 || dy != 0 || click {
		if !g.menu {
			// The key that brings the menu back does nothing else: the user
			// cannot see where the selection is until it is on screen.
			g.menu = true
		} else if click {
			g.click()
		} else {
			g.sel = move(g.sel, dx, dy)
		}
	}

	if g.on[ball] {
		g.bx += g.vx
		g.by += g.vy
		r := float32(g.h) / 30
		if g.bx < r || g.bx > float32(g.w)-r {
			g.vx = -g.vx
		}
		if g.by < r || g.by > float32(g.h)-r {
			g.vy = -g.vy
		}
	}
	return nil
}

func (g *game) click() {
	switch g.sel {
	case reset:
		g.on = [4]bool{}
	case hide:
		g.menu = false
	default:
		g.on[g.sel] = !g.on[g.sel]
		if g.sel == ball {
			// Every launch starts from the centre.
			g.bx, g.by = float32(g.w)/2, float32(g.h)/2
			g.vx, g.vy = float32(g.h)/150, float32(g.h)/200
		}
	}
}

func (g *game) Draw(screen *ebiten.Image) { g.draw(screen) }

func (g *game) draw(dst *ebiten.Image) {
	dst.Fill(color.Black)
	w, h := float32(g.w), float32(g.h)
	u := h / 18 // layout unit, so everything scales with the panel

	if g.on[circle] {
		vector.StrokeCircle(dst, w*0.25, h*0.35, 3*u, u/6, figureColor[circle], true)
	}
	if g.on[square] {
		vector.StrokeRect(dst, w*0.75-3*u, h*0.35-3*u, 6*u, 6*u, u/6, figureColor[square], true)
	}
	if g.on[ball] {
		vector.FillCircle(dst, g.bx, g.by, h/30, figureColor[ball], true)
	}
	if g.on[cross] {
		vector.StrokeLine(dst, w/2-2*u, h*0.35, w/2+2*u, h*0.35, u/6, figureColor[cross], true)
		vector.StrokeLine(dst, w/2, h*0.35-2*u, w/2, h*0.35+2*u, u/6, figureColor[cross], true)
	}

	if !g.menu {
		return
	}
	cw, ch, gap := 5*u, 1.5*u, u/4
	rows := len(items) / cols
	x0 := (w - (cols*cw + (cols-1)*gap)) / 2
	y0 := h - u - (float32(rows)*ch + float32(rows-1)*gap)
	g.label(dst, "4 6 8 2 move  ·  5 select", w/2, y0-u*0.7, u*0.4, light)
	for i, name := range items {
		x := x0 + float32(i%cols)*(cw+gap)
		y := y0 + float32(i/cols)*(ch+gap)
		bg, fg := blue, white
		if i == g.sel {
			bg, fg = white, blue
		}
		vector.FillRect(dst, x, y, cw, ch, bg, true)
		if i < len(g.on) {
			// Swatch in the figure's colour: solid when the figure is on.
			sw := ch * 0.4
			sx, sy := x+ch*0.3, y+(ch-sw)/2
			if g.on[i] {
				vector.FillRect(dst, sx, sy, sw, sw, figureColor[i], true)
			} else {
				vector.StrokeRect(dst, sx, sy, sw, sw, u/15, figureColor[i], true)
			}
		}
		g.label(dst, name, x+cw/2, y+ch/2, u*0.6, fg)
	}
}

func (g *game) label(dst *ebiten.Image, s string, cx, cy, size float32, c color.RGBA) {
	op := &text.DrawOptions{}
	op.GeoM.Translate(float64(cx), float64(cy))
	op.PrimaryAlign, op.SecondaryAlign = text.AlignCenter, text.AlignCenter
	op.ColorScale.ScaleWithColor(c)
	text.Draw(dst, s, &text.GoTextFace{Source: g.font, Size: float64(size)}, op)
}

func (g *game) Layout(ow, oh int) (int, int) {
	g.w, g.h = ow, oh
	return ow, oh
}

// saveShot renders one frame with everything switched on, so the output can be
// checked without a screen attached.
func (g *game) saveShot() error {
	g.on = [4]bool{true, true, true, true}
	g.bx, g.by = float32(g.w)/2, float32(g.h)*0.15
	img := ebiten.NewImage(g.w, g.h)
	g.draw(img)
	f, err := os.Create(g.shot)
	if err != nil {
		return err
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		return err
	}
	return ebiten.Termination
}

func main() {
	window := flag.Bool("window", false, "run in a 1280x720 window instead of fullscreen")
	shot := flag.String("shot", "", "render one frame to this PNG and exit (implies -window)")
	flag.Parse()

	font, err := text.NewGoTextFaceSource(bytes.NewReader(goregular.TTF))
	if err != nil {
		log.Fatal(err)
	}
	ebiten.SetWindowTitle("rpi-overlay")
	ebiten.SetWindowSize(1280, 720)
	ebiten.SetFullscreen(!*window && *shot == "")
	ebiten.SetCursorMode(ebiten.CursorModeHidden)
	if err := ebiten.RunGame(&game{menu: true, font: font, shot: *shot}); err != nil {
		log.Fatal(err)
	}
}
