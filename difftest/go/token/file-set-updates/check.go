package main

import (
	"fmt"
	"go/token"
	"log"
	"math"
	"math/rand/v2"
	"slices"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func add(set *token.FileSet, base, size int) (file *token.File, raised any) {
	defer func() { raised = recover() }()
	return set.AddFile("fixture.go", base, size), nil
}

func ids(values []int) string {
	parts := make([]string, len(values))
	for i, value := range values {
		parts[i] = strconv.Itoa(value)
	}
	return "[" + strings.Join(parts, ",") + "]"
}

func main() {
	var input strings.Builder
	var rows, wants []string
	appendCase := func(minimum, requested, size, remove int) {
		set := token.NewFileSet()
		files := make([]*token.File, 4)
		var registry []int
		if minimum > 1 {
			files[1] = set.AddFile("fixture.go", minimum-1, 0)
			registry = append(registry, 1)
		}
		base := requested
		if base < 0 {
			base = minimum
		}
		outcome, panicText, nextBase := "", "", minimum
		switch {
		case base < minimum:
			outcome = "base"
			panicText = fmt.Sprintf("invalid base %d (should be >= %d)", base, minimum)
		case size < 0:
			outcome = "size"
			panicText = fmt.Sprintf("invalid size %d (should be >= 0)", size)
		case size >= math.MaxInt-base:
			outcome = "overflow"
			panicText = "token.Pos offset overflow (> 2G of source code in file set)"
		default:
			outcome = fmt.Sprintf("ok %d", base)
			nextBase = base + size + 1
			registry = append(registry, 2)
		}
		file, raised := add(set, requested, size)
		if panicText != "" && raised != panicText || panicText == "" && raised != nil {
			log.Fatalf("minimum=%d base=%d size=%d: AddFile panic %v, want %q", minimum, requested, size, raised, panicText)
		}
		if panicText == "" {
			if file == nil || file.Base() != base || file.Size() != size || file.Name() != "fixture.go" ||
				!slices.Equal(file.Lines(), []int{0}) || set.File(file.Pos(size)) != file {
				log.Fatal("registered file metadata or interval disagrees")
			}
			files[2] = file
		} else if file != nil {
			log.Fatal("failed registration returned a file")
		}
		verify := func(want []int) {
			var got []int
			set.Iterate(func(file *token.File) bool {
				for i, candidate := range files {
					if candidate == file {
						got = append(got, i)
						return true
					}
				}
				log.Fatal("unexpected file identity")
				return false
			})
			if set.Base() != nextBase || !slices.Equal(got, want) {
				log.Fatalf("minimum=%d base=%d size=%d: got registry %v and base %d, want %v and %d",
					minimum, requested, size, got, set.Base(), want, nextBase)
			}
		}
		verify(registry)
		before := ids(registry)
		selected := files[remove]
		if selected == nil || remove == 3 {
			// Use a foreign file at the same base as an existing file.
			foreignBase := 1
			if len(registry) != 0 {
				foreignBase = files[registry[len(registry)-1]].Base()
			}
			selected = token.NewFileSet().AddFile("foreign.go", foreignBase, 0)
		}
		if slices.Contains(registry, remove) && set.File(selected.Pos(0)) != selected {
			log.Fatal("target file lookup failed before removal")
		}
		set.RemoveFile(selected)
		registry = slices.DeleteFunc(registry, func(id int) bool { return id == remove })
		verify(registry)
		if set.File(selected.Pos(0)) == selected {
			log.Fatal("removed or foreign file was returned")
		}
		for _, id := range registry {
			if set.File(files[id].Pos(0)) != files[id] {
				log.Fatal("membership changed for a surviving file")
			}
		}
		row := fmt.Sprintf("%d %d %d %d %d", math.MaxInt, minimum, requested, size, remove)
		fmt.Fprintln(&input, row)
		rows = append(rows, row)
		wants = append(wants, fmt.Sprintf("%s %d %s | %d %s", outcome, nextBase, before, nextBase, ids(registry)))
	}
	for _, minimum := range []int{1, 4, math.MaxInt - 2} {
		for _, requested := range []int{math.MinInt, -1, 0, minimum - 1, minimum, math.MaxInt} {
			for _, size := range []int{math.MinInt, -1, 0, 1, 3, math.MaxInt} {
				for remove := 1; remove <= 3; remove++ {
					appendCase(minimum, requested, size, remove)
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			minimum := 1 + random.IntN(1<<20)
			appendCase(minimum, minimum+random.IntN(33)-16, random.IntN(33)-8, 1+random.IntN(3))
		}
	}
	for i, got := range check.LeanRows("godiff-go-token-file-set-updates", len(rows), strings.NewReader(input.String())) {
		if got != wants[i] {
			log.Fatalf("case [%s]: Lean returned %q, want %q", rows[i], got, wants[i])
		}
	}
	fmt.Printf("%d FileSet.AddFile and FileSet.RemoveFile profiles agreed in Go and Lean\n", len(rows))
}
