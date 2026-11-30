package main

import (
	"bytes"
	"fmt"
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	var wire bytes.Buffer
	var expected []string
	// States inside nested arrays, following closure, and at a failed token read.
	trace := [][3]int{{3, 0, 0}, {3, 1, 0}, {2, 2, 0}, {2, 3, 0}, {1, 1, 0}, {1, 1, 1}}
	for _, initial := range [][2]int{{1, 0}, {2, 0}, {2, 1}, {3, 0}} {
		for _, phase := range []int{0, 1} {
			for targetDepth := 0; targetDepth <= 4; targetDepth++ {
				for targetLength := -1; targetLength <= 4; targetLength++ {
					for failed := range 2 {
						fmt.Fprint(&wire, phase, " ", targetDepth, " ", targetLength, " ", initial[0], " ", initial[1])
						states := append([][3]int{{initial[0], initial[1], 0}}, trace...)
						if failed == 1 {
							states = append(states[:2], [3]int{3, 0, 1})
						}
						for _, s := range states[1:] {
							fmt.Fprint(&wire, " ", s[0], " ", s[1], " ", s[2])
						}
						fmt.Fprintln(&wire)
						var final [3]int
						for _, s := range states {
							final = s
							if s[2] != 0 {
								break
							}
							if phase == 0 && (s[0] < targetDepth || s[0] == targetDepth && s[1] >= targetLength) {
								break
							}
							if phase == 1 && (initial[0] <= 1 || initial[1] != 0 || s[0] < initial[0]) {
								break
							}
						}
						expected = append(expected, fmt.Sprintf("%d %d %d", final[0], final[1], final[2]))
					}
				}
			}
		}
	}
	// Scalars read one value. Containers read at least one token and then
	// continue until the starting depth is restored or a read fails.
	for _, phase := range []int{2, 3} {
		for _, depth := range []int{1, 2, 3, 4} {
			for _, kind := range []int{'{', '[', '"', ']'} {
				for failed := range 2 {
					fmt.Fprintln(&wire, phase, kind, 0, depth, 0, depth+1, 1, failed, depth, 2, 0)
					if failed != 0 || kind != '{' && kind != '[' {
						expected = append(expected, fmt.Sprintf("%d 1 %d", depth+1, failed))
					} else {
						expected = append(expected, fmt.Sprintf("%d 2 0", depth))
					}
				}
			}
		}
	}
	for i, got := range check.LeanRows("godiff-jsontext-decoder-skip", len(expected), &wire) {
		if got != expected[i] {
			log.Fatalf("row %d: Lean %q, expected %q", i, got, expected[i])
		}
	}
	if err := check.TestInPackage("encoding/json/jsontext", "TestGoLeanDecoderSkip", "difftest/encoding/json/jsontext/decoder-skip/testdata/skip_test.go"); err != nil {
		log.Fatal(err)
	}
}
