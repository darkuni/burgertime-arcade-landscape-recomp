package cabinet

import (
	"github.com/darkuni/burgertime-arcade-landscape-recomp/internal/achieve"
	"github.com/darkuni/burgertime-arcade-landscape-recomp/internal/game"
)

// BurgerTime's achievements are the RetroAchievements arcade set (12
// achievements, 270 points, by jdllama): the same titles, descriptions,
// points and order.
const achievementGame = "burgertime"

var achievementList = []achieve.Def{
	{ID: 1, Title: "Just a Touch of Pepper, Please!", Desc: "Get all three bonus peppers on one life in level 1", Points: 5},
	{ID: 2, Title: "More Pepper! More!", Desc: "Get all three bonus peppers on one life in level 2", Points: 10},
	{ID: 3, Title: "OK, Maybe It's Too Much Pepper", Desc: "Get all three bonus peppers on one life in level 3", Points: 25},
	{ID: 4, Title: "Pepper & Ice Cream, A Terrible Combination", Desc: "Get all four bonus peppers on one life in level 4", Points: 25},
	{ID: 5, Title: "You Know What Your Coffee Needs? Pepper!", Desc: "Get all three bonus peppers on one life in level 5", Points: 50},
	{ID: 6, Title: "At Least Pepper Goes Well With Fries", Desc: "Get all four bonus peppers on one life in level 6", Points: 50},
	{ID: 7, Title: "That's One Loop Done!", Desc: "Make it to stage seven, looping back to the first screen", Points: 25, Kind: "win"},
	{ID: 8, Title: "New High Score!", Desc: "Beat the default high score of 28,000", Points: 10},
	{ID: 9, Title: "Pocket Sand!", Desc: "Save up 10 or more peppers", Points: 10},
	{ID: 10, Title: "I'M CRUSHING YOUR HEAD", Desc: "Kill six enemies simultaneously by crushing them under one burger ingredient", Points: 10},
	{ID: 11, Title: "I'm Gonna Take You For A Ride", Desc: "Drop six enemies at a time on one burger ingredient", Points: 25},
	{ID: 12, Title: "Gesundheit!", Desc: "Leave six enemies stunned at the same time by hitting them with pepper", Points: 25},
}

// RAM, at the set's code-note addresses.
const (
	btLives    = 0x29 // player 1 lives
	btPepper   = 0x2b // BCD
	btScore    = 0x2d // 3 bytes BCD, low first
	btLevel    = 0x61 // player 1's level, 1-based, past 6 on the next loop
	btEnemies  = 0x68 // six enemy slots: 1x stunned, 4x riding an ingredient, 8x dead
	btPepTimer = 0xc4 // bonus pepper: 7 while it shows, 2 once it's been taken
)

// bonus peppers each level puts out
var bonusPeppers = [7]int{0, 3, 3, 3, 4, 3, 4}

type achRun struct {
	started bool
	lives   byte
	level   byte
	pepT    byte
	got     int     // bonus peppers taken this life and level
	dead    [6]bool // which slots were dead last frame
	crushT  int     // frames since the last crush death
	crushed int     // crush deaths close together
}

// stockDIPs: lives, bonus life and end-of-level pepper at the factory
// setting. The enemy count is left free: the six-enemy achievements need the
// harder 6 enemies setting.
func (a *Cabinet) stockDIPs() (bool, string) {
	if a.g.DSW2&0x17 != game.DefaultDSW2&0x17 || a.g.DSW1&0x10 != game.DefaultDSW1&0x10 {
		return false, "ACHIEVEMENTS NEED FACTORY DIP SWITCHES"
	}
	return true, ""
}

func bcd(v byte) int { return int(v>>4)*10 + int(v&15) }

func (a *Cabinet) checkAchievements() {
	if a.tr.Cur != 0 { // the set is player 1's
		return
	}
	R := &a.g.RAM
	run := &a.run
	if !run.started {
		*run = achRun{started: true, lives: R[btLives], level: R[btLevel], pepT: R[btPepTimer]}
	}
	if R[btLives] < run.lives || R[btLevel] != run.level {
		run.got = 0
	}
	run.lives, run.level = R[btLives], R[btLevel]
	lv := int(R[btLevel])
	if lv >= 7 {
		a.ach.Unlock(7)
	}

	// bonus peppers: the timer drops to 2 (the points showing) when one is taken
	if t := R[btPepTimer]; t != run.pepT {
		if t == 2 && lv >= 1 && lv <= 6 {
			run.got++
			if run.got >= bonusPeppers[lv] {
				a.ach.Unlock(lv)
			}
		}
		run.pepT = t
	}
	if bcd(R[btPepper]) >= 10 {
		a.ach.Unlock(9)
	}

	// the enemies
	var stunned, riding int
	run.crushT++
	for i := 0; i < 6; i++ {
		s := R[btEnemies+i]
		dead := s&0xf0 == 0x80
		switch s & 0xf0 {
		case 0x10:
			stunned++
		case 0x40:
			riding++
		}
		if dead && !run.dead[i] {
			if run.crushT > 8 {
				run.crushed = 0
			}
			run.crushed++
			run.crushT = 0
			if run.crushed >= 6 {
				a.ach.Unlock(10)
			}
		}
		run.dead[i] = dead
	}
	if riding >= 6 {
		a.ach.Unlock(11)
	}
	if stunned >= 6 {
		a.ach.Unlock(12)
	}

	if bcd(R[btScore+2])*10000+bcd(R[btScore+1])*100+bcd(R[btScore]) > 28000 {
		a.ach.Unlock(8)
	}
}
