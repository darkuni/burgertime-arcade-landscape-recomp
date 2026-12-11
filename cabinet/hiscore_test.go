package cabinet

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"github.com/darkuni/burgertime-arcade-landscape-recomp/internal/assets"
	"github.com/darkuni/burgertime-arcade-landscape-recomp/internal/game"
	"github.com/darkuni/burgertime-arcade-landscape-recomp/internal/hiscore"
)

// TestHiscoreRestore boots the game twice: the first time the table is
// taken from the game, the second time a saved (changed) table must go in
// once the game has set its own up. ROM: $ROM_ZIP.
func TestHiscoreRestore(t *testing.T) {
	zip := os.Getenv("ROM_ZIP")
	if zip == "" {
		t.Skip("ROM_ZIP not set")
	}
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	var first []byte
	for pass := 0; pass < 2; pass++ {
		r, err := assets.LoadMulti(strings.Split(zip, ","))
		if err != nil {
			t.Fatal(err)
		}
		g := game.New(r)
		a := &Cabinet{g: g}
		{
			mem := a.g.RAM[:] // MAME hiscore.dat's btime entry
			a.hi = hiscore.New("btime",
				hiscore.Region{Mem: mem, Off: 0x033, Len: 0x27, Start: 0x00, End: 0xff})
		}
		f := 0
		for ; f < 3000 && !a.hi.Restored(); f++ {
			g.P1, g.P2, g.System = 0xff, 0xff, 0x07
			g.Frame()
			a.hi.Frame()
		}
		if !a.hi.Restored() {
			t.Fatalf("pass %d: the table never matched its set-up values", pass)
		}
		// and it has to stay: run on through the attract mode
		for k := 0; k < 2000; k++ {
			g.P1, g.P2, g.System = 0xff, 0xff, 0x07
			g.Frame()
			a.hi.Frame()
		}
		got := a.hi.Snapshot()
		t.Logf("pass %d: restored at frame %d, table % x", pass, f, got)
		if pass == 0 {
			first = got
			// save a changed table: what pass 1 must find in memory
			mod := append([]byte(nil), got...)
			for i := range mod {
				if mod[i] == 0 {
					mod[i] = 0x05
					break
				}
			}
			os.MkdirAll(dirOf(hiscore.Path("x")), 0o755)
			os.WriteFile(hiscore.Path(a.hi.Game()), mod, 0o644)
			first = mod
			continue
		}
		if !bytes.Equal(got, first) {
			t.Fatalf("restored table % x, want % x", got, first)
		}
	}
}

func dirOf(p string) string {
	for i := len(p) - 1; i >= 0; i-- {
		if p[i] == '/' || p[i] == '\\' {
			return p[:i]
		}
	}
	return "."
}
