// Command contract checks the public non-finite AppendFloat documentation.
package main

import (
	"encoding/json"
	"encoding/json/jsontext"
	"flag"
	"fmt"
	"math"
	"os"
)

func main() {
	replay := flag.Bool("replay", false, "require the pinned discrepancies")
	flag.Parse()

	failures := 0
	cases := []struct {
		value              float64
		documented, pinned string
	}{
		{math.NaN(), `"NaN"`, "NaN"},
		{math.Inf(1), `"Infinity"`, "+Inf"},
		{math.Inf(-1), `"-Infinity"`, "-Inf"},
	}
	for _, width := range []int{32, 64} {
		for _, tc := range cases {
			got := jsontext.AppendFloat(nil, tc.value, width)
			valid := json.Valid(got)
			fmt.Printf("width %d value %v: documented %q, got %q, valid JSON %t\n", width, tc.value, tc.documented, got, valid)
			if *replay {
				if string(got) != tc.pinned || valid {
					failures++
				}
			} else if string(got) != tc.documented || !valid {
				failures++
			}
		}
	}
	if failures > 0 {
		os.Exit(1)
	}
}
