package game

import "github.com/darkuni/burgertime-arcade-landscape-recomp/internal/dipui"

// DIPSpec is Burger Time's two switch banks for the DIP screen (MAME btime
// driver). Bit 7 of the first bank is not a switch: the board wires the
// vertical blank there. Switch 6 of SW1 and 6 to 8 of SW2 are unused.
var DIPSpec = &dipui.Spec{
	Title: "BURGER TIME DIP SWITCHES",
	Banks: []dipui.Bank{
		{Name: "SW1", Port: "DSW1", Default: DefaultDSW1, Switch: [8]int{1, 2, 3, 4, 5, 6, 7, 0}},
		{Name: "SW2", Port: "DSW2", Default: DefaultDSW2, Switch: dipui.Straight},
	},
	Fields: []dipui.Field{
		{Bank: 0, Mask: 0x03, Name: "COIN A", Settings: coins(0)},
		{Bank: 0, Mask: 0x0c, Name: "COIN B", Settings: coins(2)},
		{Bank: 0, Mask: 0x10, Name: "LEAVE OFF", Settings: []dipui.Setting{{Value: 0x10, Name: "OFF"}, {Value: 0x00, Name: "ON - LOCKS UP AT BOOT", Warn: true}}},
		{Bank: 0, Mask: 0x40, Name: "CABINET", Settings: []dipui.Setting{{Value: 0x00, Name: "UPRIGHT"}, {Value: 0x40, Name: "COCKTAIL"}}},
		{Bank: 1, Mask: 0x01, Name: "LIVES", Settings: []dipui.Setting{{Value: 0x01, Name: "3"}, {Value: 0x00, Name: "5"}}},
		{Bank: 1, Mask: 0x06, Name: "BONUS LIFE", Settings: []dipui.Setting{{Value: 0x06, Name: "10000"}, {Value: 0x04, Name: "15000"}, {Value: 0x02, Name: "20000"}, {Value: 0x00, Name: "30000"}}},
		{Bank: 1, Mask: 0x08, Name: "ENEMIES", Settings: []dipui.Setting{{Value: 0x08, Name: "4"}, {Value: 0x00, Name: "6"}}},
		{Bank: 1, Mask: 0x10, Name: "END OF LEVEL PEPPER", Settings: []dipui.Setting{{Value: 0x10, Name: "NO"}, {Value: 0x00, Name: "YES"}}},
	},
	Notes: []string{
		"SETTINGS FROM MAME'S BTIME DRIVER. SAVED WITH YOUR SETTINGS.",
		"F4 RESETS THE MACHINE ANY TIME.",
	},
}

func coins(sh uint) []dipui.Setting {
	s := []dipui.Setting{{Value: 0x0, Name: "2 COINS 1 CREDIT"}, {Value: 0x3, Name: "1 COIN 1 CREDIT"}, {Value: 0x2, Name: "1 COIN 2 CREDITS"}, {Value: 0x1, Name: "1 COIN 3 CREDITS"}}
	for i := range s {
		s[i].Value <<= sh
	}
	return s
}
