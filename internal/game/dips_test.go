package game

import (
	"os"
	"strings"
	"testing"

	"github.com/darkuni/burgertime-arcade-landscape-recomp/internal/assets"
)

// TestLivesSwitch checks the DIP switches reach the game: a game started
// with the Lives switch on 5 begins with two more lives than one on 3.
// Needs the ROM sets: BTIME_ROMS=btime.zip,btimem.zip go test ./internal/game
func TestLivesSwitch(t *testing.T) {
	zips := os.Getenv("BTIME_ROMS")
	if zips == "" {
		t.Skip("BTIME_ROMS not set")
	}
	r, err := assets.LoadMulti(strings.Split(zips, ","))
	if err != nil {
		t.Fatal(err)
	}
	lives := func(dsw2 byte) byte {
		g := New(r)
		g.DSW2 = dsw2
		for f := 0; f < 300; f++ {
			sys := byte(0x07)
			if f == 60 {
				g.Coin()
			}
			if f >= 60 && f < 63 {
				sys |= SysCoin1
			}
			if f >= 100 && f < 104 {
				sys &^= SysStart1
			}
			g.P1, g.P2, g.System = 0xff, 0xff, sys
			g.Frame()
		}
		return g.RAM[zLives]
	}
	three, five := lives(DefaultDSW2), lives(DefaultDSW2&^1)
	t.Logf("lives: switch on 3 -> %d, on 5 -> %d", three, five)
	if five != three+2 {
		t.Fatalf("lives switch didn't reach the game: %d vs %d", three, five)
	}
}
