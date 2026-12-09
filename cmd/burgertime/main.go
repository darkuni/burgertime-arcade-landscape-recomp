// Burger Time — a native Go rewrite of Data East's 1982 arcade game.
//
// The game needs the original ROM set (btimem.zip, or btime.zip if it holds
// the same files); put it next to the program or drag it onto the exe. See
// package cabinet for the controls. Option -classic starts with the original
// square picture and no statistics.
package main

import (
	"log"
	"os"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"

	"github.com/darkuni/burgertime-arcade-landscape-recomp/cabinet"
)

func main() {
	var opt cabinet.Options
	for _, arg := range os.Args[1:] {
		switch {
		case arg == "-classic" || arg == "--classic":
			opt.Classic = true
		case !strings.HasPrefix(arg, "-"):
			opt.ROMPaths = append(opt.ROMPaths, arg)
		}
	}
	a, err := cabinet.New(opt)
	if err != nil {
		showError(err.Error())
	}
	ebiten.SetWindowTitle(cabinet.Name)
	w, h := a.Size()
	ebiten.SetWindowSize(w*3, h*3)
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	ebiten.SetTPS(60)
	if err := ebiten.RunGame(a); err != nil {
		log.Fatal(err)
	}
	a.Close()
}

// errApp shows a problem in the window, because the Windows build has no
// console to print to.
type errApp struct{ msg string }

func (e *errApp) Update() error { return nil }
func (e *errApp) Draw(s *ebiten.Image) {
	ebitenutil.DebugPrintAt(s, e.msg, 6, 6)
}
func (e *errApp) Layout(_, _ int) (int, int) { return 240, 240 }

func showError(msg string) {
	log.Print(msg)
	ebiten.SetWindowTitle("Burger Time - ROM problem")
	ebiten.SetWindowSize(240*3, 240*3)
	_ = ebiten.RunGame(&errApp{msg})
	os.Exit(1)
}
