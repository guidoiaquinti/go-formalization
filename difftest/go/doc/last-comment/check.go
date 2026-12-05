package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type span struct{ Start, Stop int }

type fixture struct {
	Block  *span
	Groups []span
	Want   int
}

func expected(block *span, groups []span) int {
	if block == nil {
		return -1
	}
	stop := slices.IndexFunc(groups, func(group span) bool {
		return group.Start >= block.Start && group.Stop > block.Stop
	})
	if stop >= 0 {
		groups = groups[:stop]
	}
	for i, group := range slices.Backward(groups) {
		if group.Start >= block.Start {
			return i
		}
	}
	return -1
}

func compare() error {
	var cases []fixture
	var lean strings.Builder
	add := func(block *span, groups []span) {
		cases = append(cases, fixture{block, groups, expected(block, groups)})
		if block == nil {
			fmt.Fprint(&lean, "0 0 0")
		} else {
			fmt.Fprintf(&lean, "1 %d %d", block.Start, block.Stop)
		}
		for _, group := range groups {
			fmt.Fprintf(&lean, " %d %d", group.Start, group.Stop)
		}
		lean.WriteByte('\n')
	}

	block := &span{10, 20}
	add(nil, nil)
	add(nil, []span{{12, 14}})
	add(block, nil)
	add(block, []span{})
	add(block, []span{{10, 20}})
	add(block, []span{{14, 17}, {15, 21}, {16, 18}})
	add(block, []span{{9, 21}, {10, 12}, {18, 20}})
	add(block, []span{{14, 16}, {14, 16}})
	add(block, []span{{19, 21}, {12, 14}})
	add(block, []span{{6, 8}, {8, 10}})
	add(&span{0, 2}, []span{{1, 3}})

	seeds := []uint64{17, 2718, 65537}
	for _, seed := range seeds {
		random := rand.New(rand.NewPCG(seed, 0))
		for i := range 20000 {
			start := 1 + random.IntN(64)
			var block *span
			if i%23 != 0 {
				block = &span{start, start + 1 + random.IntN(32)}
			}
			groups := make([]span, random.IntN(18))
			for j := range groups {
				at := 1 + random.IntN(96)
				groups[j] = span{at, at + 2 + random.IntN(24)}
			}
			if i%2 == 0 {
				slices.SortStableFunc(groups, func(a, b span) int { return a.Start - b.Start })
			}
			add(block, groups)
		}
	}

	dir, err := os.MkdirTemp("", "golean-doc-last-comment-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "cases.json")
	rows, err := json.Marshal(cases)
	if err != nil {
		return err
	}
	if err := os.WriteFile(path, rows, 0600); err != nil {
		return err
	}
	const casesEnv = "GOLEAN_DOC_LAST_COMMENT_CASES"
	if err := os.Setenv(casesEnv, path); err != nil {
		return err
	}
	defer os.Unsetenv(casesEnv)
	const fixture = "difftest/go/doc/last-comment/testdata/last_comment_test.go"
	if err := check.TestInPackage("go/doc", "TestGoLeanDocLastComment", fixture); err != nil {
		return err
	}
	for i, got := range check.LeanRows("godiff-doc-last-comment", len(cases), strings.NewReader(lean.String())) {
		if want := strconv.Itoa(cases[i].Want); got != want {
			return fmt.Errorf("case %d: Lean returned %q, want %q", i, got, want)
		}
	}
	fmt.Printf("go/doc.lastComment: %d Go and Lean cases agree (PCG seeds %v, stream 0)\n", len(cases), seeds)
	return nil
}

func main() {
	if err := compare(); err != nil {
		log.Fatal(err)
	}
}
