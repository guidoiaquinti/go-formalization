package main

import (
	"flag"
	"fmt"
	"math"
	"os"
	"strconv"
	"unicode"
)

func main() {
	replay := flag.Bool("replay", false, "assert the pinned disagreements instead of the Unicode contract")
	flag.Parse()
	failed := false
	for _, c := range []struct {
		rune   rune
		pinned bool
	}{
		{-65377, false}, {-65376, true}, {-65375, false},
		{math.MinInt32 + 160, true}, {-1, false},
		{159, false}, {160, true}, {161, true},
	} {
		contract := unicode.IsGraphic(c.rune)
		observed := strconv.IsGraphic(c.rune)
		fmt.Printf("rune %d: Unicode=%t Go=%t\n", c.rune, contract, observed)
		want := contract
		if *replay {
			want = c.pinned
		}
		failed = failed || observed != want
	}
	if failed {
		os.Exit(1)
	}
}
