package cabinet

import "github.com/hajimehoshi/ebiten/v2"

// padView remembers the bumper state between frames.

// Gamepad (standard layout: Xbox / PlayStation / Switch Pro / Steam Deck).
//
//	D-pad or left stick   move
//	A or B                fire / pepper
//	Select (Back)         insert coin (on release)
//	Start                 1 player start
//	X or Y                2 player start
//	Right bumper          change view
//	Left bumper           toggle relaxed controls
//	Left stick click      DIP switch screen
//	Right stick click     toggle Burger Time+ panels
//	Select + Start held   quit (about one second)
type padState struct {
	left, right, up, down bool
	fire                  bool
	a, b                  bool // raw face buttons, for the DIP screen
	dips                  bool // one-frame pulse: DIP switch screen (left stick click)
	coin                  bool // one-frame pulse
	start1, start2        bool
	view                  bool // one-frame pulse
	relaxed               bool // one-frame pulse: toggle relaxed controls
	plus                  bool // one-frame pulse: toggle Burger Time+ panels (right stick click)
	quit                  bool
}

func (t *padTracker) poll() padState {
	var s padState
	var sel, start, view, lb, r3, l3 bool
	ids := ebiten.AppendGamepadIDs(nil)
	t.connected = false
	for _, id := range ids {
		if !ebiten.IsStandardGamepadLayoutAvailable(id) {
			continue
		}
		t.connected = true
		b := func(btn ebiten.StandardGamepadButton) bool { return ebiten.IsStandardGamepadButtonPressed(id, btn) }
		ax := func(a ebiten.StandardGamepadAxis) float64 { return ebiten.StandardGamepadAxisValue(id, a) }
		hx := ax(ebiten.StandardGamepadAxisLeftStickHorizontal)
		hy := ax(ebiten.StandardGamepadAxisLeftStickVertical)
		s.left = s.left || b(ebiten.StandardGamepadButtonLeftLeft) || hx < -0.5
		s.right = s.right || b(ebiten.StandardGamepadButtonLeftRight) || hx > 0.5
		s.up = s.up || b(ebiten.StandardGamepadButtonLeftTop) || hy < -0.5
		s.down = s.down || b(ebiten.StandardGamepadButtonLeftBottom) || hy > 0.5
		s.a = s.a || b(ebiten.StandardGamepadButtonRightBottom)
		s.b = s.b || b(ebiten.StandardGamepadButtonRightRight)
		s.fire = s.a || s.b
		sel = sel || b(ebiten.StandardGamepadButtonCenterLeft)
		start = start || b(ebiten.StandardGamepadButtonCenterRight)
		view = view || b(ebiten.StandardGamepadButtonFrontTopRight)
		lb = lb || b(ebiten.StandardGamepadButtonFrontTopLeft)
		r3 = r3 || b(ebiten.StandardGamepadButtonRightStick)
		l3 = l3 || b(ebiten.StandardGamepadButtonLeftStick)
		if b(ebiten.StandardGamepadButtonRightLeft) || b(ebiten.StandardGamepadButtonRightTop) {
			s.start2 = true
		}
	}
	s.start1, s.coin, s.quit = t.buttons(sel, start)
	if sel && start {
		s.start2 = false
	}
	s.view = view && !t.prevView
	t.prevView = view
	s.relaxed = lb && !t.prevLB
	t.prevLB = lb
	s.plus = r3 && !t.prevR3
	t.prevR3 = r3
	s.dips = l3 && !t.prevL3
	t.prevL3 = l3
	t.last = s
	return s
}
