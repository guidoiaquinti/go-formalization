package main

import (
	"fmt"
	"go/token"
	"log"
	"slices"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func render(values []int) string {
	parts := make([]string, len(values))
	for i, value := range values {
		parts[i] = strconv.Itoa(value)
	}
	return "[" + strings.Join(parts, ",") + "]"
}

func main() {
	var input strings.Builder
	var rows, wants []string
	for count := range 7 {
		for stop := -1; stop <= 7; stop++ {
			for mode := range 3 {
				set := token.NewFileSet()
				identities := make(map[*token.File]int)
				add := func(id int) {
					file := set.AddFile("fixture.go", -1, id%3)
					identities[file] = id
				}
				var expected []int
				for i := 1; i <= count; i++ {
					add(i)
					expected = append(expected, i)
				}
				if mode == 2 && count > 0 {
					expected = append(expected, count+1)
				}
				visible := expected
				if stop >= 0 && stop < len(visible) {
					visible = visible[:stop+1]
				}
				final := expected
				if mode == 1 {
					final = final[len(visible):]
				}

				var got []int
				set.Iterate(func(file *token.File) bool {
					got = append(got, identities[file])
					switch {
					case mode == 1:
						set.RemoveFile(file)
					case mode == 2 && len(got) == 1:
						add(count + 1)
					}
					return len(got)-1 != stop
				})
				var remaining []int
				set.Iterate(func(file *token.File) bool {
					remaining = append(remaining, identities[file])
					return true
				})
				if !slices.Equal(got, visible) || !slices.Equal(remaining, final) {
					log.Fatalf("count=%d stop=%d mode=%d: got (%v, %v), want (%v, %v)", count, stop, mode, got, remaining, visible, final)
				}
				row := fmt.Sprintf("%d %d %d", count, stop, mode)
				fmt.Fprintln(&input, row)
				rows = append(rows, row)
				wants = append(wants, render(visible)+" "+render(final))
			}
		}
	}
	for i, got := range check.LeanRows("godiff-go-token-file-set-iterate", len(rows), strings.NewReader(input.String())) {
		if got != wants[i] {
			log.Fatalf("case [%s]: Lean returned %q, want %q", rows[i], got, wants[i])
		}
	}
	fmt.Printf("%d deterministic FileSet.Iterate profiles agreed in Go and Lean\n", len(rows))
}
