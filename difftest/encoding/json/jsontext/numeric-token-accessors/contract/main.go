// Command contract checks the Token integer range contracts at powers of two.
package main

import (
	"encoding/json/jsontext"
	"errors"
	"flag"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
)

func main() {
	replay := flag.Bool("replay", false, "require both pinned discrepancies")
	flag.Parse()
	failures := 0
	for _, boundary := range []float64{0x1p63, 0x1p64} {
		for _, input := range []float64{math.Nextafter(boundary, 0), boundary, math.Nextafter(boundary, math.Inf(1))} {
			raw := strconv.FormatFloat(input, 'f', 0, 64)
			rt, err := jsontext.NewDecoder(strings.NewReader(raw)).ReadToken()
			if err != nil {
				panic(err)
			}
			typed := jsontext.Float(input)
			convert := func(t jsontext.Token) (uint64, error) {
				if boundary == 0x1p63 {
					n, err := t.Int()
					return uint64(n), err
				}
				return t.Uint()
			}
			got, typedErr := convert(typed)
			want, rawErr := convert(rt)
			rawRange := errors.Is(rawErr, strconv.ErrRange)
			typedRange := errors.Is(typedErr, strconv.ErrRange)
			expectRange := input >= boundary
			expectTypedRange := expectRange && !(*replay && input == boundary)
			fmt.Printf("boundary 0x%x input %s: raw=%d/%v typed=%d/%v\n", math.Float64bits(boundary), raw, want, rawErr, got, typedErr)
			if rawRange != expectRange || typedRange != expectTypedRange || got != want ||
				(rawErr != nil && !rawRange) || (typedErr != nil && !typedRange) {
				failures++
			}
		}
	}
	if failures > 0 {
		os.Exit(1)
	}
}
