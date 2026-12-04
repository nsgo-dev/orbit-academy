package sim

import (
	"fmt"
	"os"
	"testing"
)

// Scratch: each character's courtyard clears on 160 seeds the balance tests never use. Not for main.
func TestStrength(t *testing.T) {
	if os.Getenv("STRENGTH") == "" {
		t.Skip("scratch")
	}
	length := int(DefaultData().Run.LengthSeconds)
	for _, c := range DefaultData().Characters {
		skin := c.Skin
		runs := balanceRunsFrom(t, skin, 0, 1001, 160, length+120, playFollow, DefaultData, func(d *Data) PlayerSpec {
			if skin == d.Characters[0].Skin {
				return HumanSpec("me")
			}
			return d.LoadoutSpec("me", Loadout{Hero: skin})
		})
		n := 0
		for _, r := range runs {
			if r.won {
				n++
			}
		}
		fmt.Printf("STRENGTH %s: %d of 160\n", skin, n)
	}
}
