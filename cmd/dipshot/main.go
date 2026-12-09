// dipshot runs the game headless and writes PNGs of the widescreen picture
// (Burger Time+ panels on and off, with the DIP SWITCHES button) and of the
// DIP switch screen (development tool):
//
//	dipshot <btime.zip,btimem.zip> <out-prefix> <frames...>
package main

import (
	"fmt"
	"image"
	"image/png"
	"os"
	"strconv"
	"strings"

	"github.com/darkuni/burgertime-arcade-landscape-recomp/internal/assets"
	"github.com/darkuni/burgertime-arcade-landscape-recomp/internal/dipui"
	"github.com/darkuni/burgertime-arcade-landscape-recomp/internal/game"
	"github.com/darkuni/burgertime-arcade-landscape-recomp/internal/stats"
	"github.com/darkuni/burgertime-arcade-landscape-recomp/internal/video"
)

func save(img image.Image, name string) {
	o, _ := os.Create(name)
	png.Encode(o, img)
	o.Close()
}

func main() {
	roms, err := assets.LoadMulti(strings.Split(os.Args[1], ","))
	if err != nil {
		panic(err)
	}
	g := game.New(roms)
	r := video.New(roms.Decode())
	tr := stats.New(g)
	banks := []*byte{&g.DSW1, &g.DSW2}
	dip := dipui.New(game.DIPSpec, func(i int) byte { return *banks[i] }, func(i int, v byte) { *banks[i] = v })
	want := map[int]bool{}
	last := 0
	for _, a := range os.Args[3:] {
		n, _ := strconv.Atoi(a)
		want[n] = true
		if n > last {
			last = n
		}
	}
	button := dipui.Rect{X: 3, Y: 200, W: 65, H: 12} // as in cmd/burgertime
	if v := os.Getenv("BUTTON"); v != "" {
		fmt.Sscanf(v, "%d,%d,%d,%d", &button.X, &button.Y, &button.W, &button.H)
	}
	land := image.NewRGBA(image.Rect(0, 0, video.LandscapeW, video.LandscapeH))
	dir := byte(0xff)
	for f := 0; f <= last; f++ {
		sys := byte(0x07)
		if f == 60 {
			g.Coin()
		}
		if f >= 60 && f < 63 {
			sys |= 0x40
		}
		if f >= 100 && f < 104 {
			sys &^= 0x01
		}
		if f > 400 {
			switch (f / 40) % 4 {
			case 0:
				dir = 0xff &^ game.InRight
			case 1:
				dir = 0xff &^ game.InUp
			case 2:
				dir = 0xff &^ game.InLeft
			default:
				dir = 0xff &^ game.InDown
			}
		}
		g.P1, g.P2, g.System = dir, 0xff, sys
		g.Frame()
		tr.Frame()
		g.SndCmds = g.SndCmds[:0]
		if want[f] {
			st := video.State{VRAM: g.VRAM, CRAM: g.CRAM, Palette: g.Palette, VidCtl: g.VidCtl}
			st.Scroll[0] = g.Scroll
			img := r.Image(&st)
			video.LandscapePlus(land, img)
			stats.DrawPanels(land, tr)
			dip.DrawButton(land, button, false, tr.Playing)
			save(land, fmt.Sprintf("%splus%05d.png", os.Args[2], f))
			video.Landscape(land, img)
			dip.DrawButton(land, button, false, tr.Playing)
			save(land, fmt.Sprintf("%sorig%05d.png", os.Args[2], f))
		}
	}
	g.DSW1 = 0x2f // leave-off switch on
	dip.Focus = 2
	dip.Draw(land)
	save(land, os.Args[2]+"dips.png")
}
