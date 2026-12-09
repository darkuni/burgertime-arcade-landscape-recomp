package cabinet

import (
	"os"
	"strings"
	"testing"

	"github.com/darkuni/burgertime-arcade-landscape-recomp/internal/achieve"
	"github.com/darkuni/burgertime-arcade-landscape-recomp/internal/assets"
	"github.com/darkuni/burgertime-arcade-landscape-recomp/internal/game"
	"github.com/darkuni/burgertime-arcade-landscape-recomp/internal/stats"
)

// TestAchievementsPlay runs a scripted game (lives held) and lists what
// unlocks, and when. ROMs: $BTIME_ROMS (comma separated).
func TestAchievementsPlay(t *testing.T) {
	zips := os.Getenv("BTIME_ROMS")
	if zips == "" {
		t.Skip("BTIME_ROMS not set")
	}
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	r, err := assets.LoadMulti(strings.Split(zips, ","))
	if err != nil {
		t.Fatal(err)
	}
	g := game.New(r)
	a := &Cabinet{g: g, tr: stats.New(g)}
	g.OnEvent = a.tr.Event
	a.ach = achieve.New(achievementGame, achievementList, nil)
	dirs := []byte{game.InLeft, game.InUp, game.InRight, game.InDown}
	var lastT byte
	for f := 0; f < 60000; f++ {
		sys, p1 := byte(0x07), byte(0xff)
		if f == 60 {
			g.Coin()
		}
		if f >= 60 && f < 63 {
			sys |= game.SysCoin1
		}
		if f >= 100 && f < 104 {
			sys &^= game.SysStart1
		}
		if f > 200 {
			p1 &^= dirs[(f/70+f/29)%4]
			if f%90 < 2 {
				p1 &^= game.InButton
			}
		}
		g.P1, g.P2, g.System = p1, p1, sys
		if f < 58000 && a.tr.Playing {
			g.RAM[btLives] = 3
		}
		g.Frame()
		a.tr.Frame()
		if f%5000 == 0 {
			t.Logf("f%d playing %v level %d lives %d score %02x%02x pepper %02x enemies % x", f, a.tr.Playing, g.RAM[btLevel], g.RAM[btLives], g.RAM[btScore+1], g.RAM[btScore], g.RAM[btPepper], g.RAM[btEnemies:btEnemies+6])
		}
		if v := g.RAM[btPepTimer]; v != lastT && os.Getenv("PEPLOG") != "" {
			t.Logf("f%d pepper timer %02x level %d pepper %02x", f, v, g.RAM[btLevel], g.RAM[btPepper])
			lastT = v
		}
		before := map[int]bool{}
		for _, d := range achievementList {
			before[d.ID] = a.ach.Has(d.ID)
		}
		a.updateAchievements()
		for _, d := range achievementList {
			if a.ach.Has(d.ID) && !before[d.ID] {
				t.Logf("frame %5d level %d: %s", f, g.RAM[btLevel], d.Title)
			}
		}
	}
	n, total, p, all := a.ach.Count()
	t.Logf("%d / %d achievements, %d / %d points", n, total, p, all)
}
