package cabinet

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"github.com/darkuni/burgertime-arcade-landscape-recomp/internal/dipui"
	"github.com/darkuni/burgertime-arcade-landscape-recomp/internal/game"
)

// dipButton sits at the foot of the left bar (the bar is 72 pixels wide).
var dipButton = dipui.Rect{X: 3, Y: 200, W: 65, H: 12}

// newDIPScreen makes the DIP screen. The banks are read from whichever game
// object is running, since a reset makes a new one.
func (a *Cabinet) newDIPScreen() *dipui.Screen {
	s := dipui.New(game.DIPSpec, func(i int) byte {
		if i == 0 {
			return a.g.DSW1
		}
		return a.g.DSW2
	}, func(i int, v byte) {
		if i == 0 {
			a.g.DSW1 = v
		} else {
			a.g.DSW2 = v
		}
	})
	s.OnReset = a.resetMachine
	s.Changed = a.saveDips
	s.Say = func(m string) { a.notice, a.noticeMsg = 150, m }
	return s
}

// resetMachine is the PCB reset: the game starts again from its reset code
// with the switches as they are now.
func (a *Cabinet) resetMachine() {
	g := game.New(a.roms)
	g.DSW1, g.DSW2 = a.g.DSW1, a.g.DSW2
	g.Relaxed = a.relaxed
	a.g = g
	a.tr.Rebind(g)
	a.coin = 0
}

// dipOpenInput handles the ways into the DIP screen while it is closed:
// Tab, a left stick click, or a click on the button (not during a game).
func (a *Cabinet) dipOpenInput(pd padState) {
	if inpututil.IsKeyJustPressed(ebiten.KeyTab) || pd.dips {
		a.openDips(pd.dips)
		return
	}
	a.hoverBtn = false
	if a.view != 0 || a.tr.Playing {
		return
	}
	mx, my := ebiten.CursorPosition()
	a.hoverBtn = dipui.In(dipButton, mx, my)
	if a.hoverBtn && inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		a.openDips(false)
	}
	for _, id := range inpututil.AppendJustPressedTouchIDs(nil) {
		if tx, ty := ebiten.TouchPosition(id); dipui.In(dipButton, tx, ty) {
			a.openDips(false)
		}
	}
}

func (a *Cabinet) openDips(pad bool) {
	a.dip.Open, a.dip.Focus = true, -1
	if pad {
		a.dip.Focus = 0
	}
	pd := a.pad.last
	a.prevNav = [5]bool{pd.left, pd.right, pd.up, pd.down, pd.a}
}

// updateDips handles the DIP screen while it is open. The canvas is the
// window's layout, so cursor positions are canvas pixels already.
func (a *Cabinet) updateDips(pd padState) {
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) || inpututil.IsKeyJustPressed(ebiten.KeyTab) || pd.dips || pd.b {
		a.dip.Open = false
		return
	}
	mx, my := ebiten.CursorPosition()
	if mx != a.dipMX || my != a.dipMY {
		a.dipMX, a.dipMY = mx, my
		a.dip.Hover(mx, my)
	}
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		a.dip.ClickAt(mx, my)
	}
	for _, id := range inpututil.AppendJustPressedTouchIDs(nil) {
		a.dip.ClickAt(ebiten.TouchPosition(id))
	}
	k := inpututil.IsKeyJustPressed
	nav := [5]bool{pd.left, pd.right, pd.up, pd.down, pd.a}
	edge := func(i int) bool { return nav[i] && !a.prevNav[i] }
	switch {
	case k(ebiten.KeyLeft) || k(ebiten.KeyUp) || edge(0) || edge(2):
		a.dip.Move(-1)
	case k(ebiten.KeyRight) || k(ebiten.KeyDown) || edge(1) || edge(3):
		a.dip.Move(1)
	}
	if k(ebiten.KeyEnter) || k(ebiten.KeySpace) || edge(4) {
		a.dip.Activate()
	}
	a.prevNav = nav
}

type dipSettings struct{ DSW1, DSW2 int }

func (a *Cabinet) saveDips() {
	f := dipsFile()
	if f == "" {
		return
	}
	d, _ := json.Marshal(dipSettings{int(a.g.DSW1), int(a.g.DSW2)})
	_ = os.MkdirAll(filepath.Dir(f), 0o755)
	_ = os.WriteFile(f, d, 0o644)
}

// loadDips sets the saved switches on g.
func loadDips(g *game.Game) {
	f := dipsFile()
	if f == "" {
		return
	}
	d, err := os.ReadFile(f)
	if err != nil {
		return
	}
	var s dipSettings
	if json.Unmarshal(d, &s) == nil {
		g.DSW1, g.DSW2 = byte(s.DSW1), byte(s.DSW2)
	}
}

func dipsFile() string {
	d, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(d, "burgertime", "dips.json")
}
