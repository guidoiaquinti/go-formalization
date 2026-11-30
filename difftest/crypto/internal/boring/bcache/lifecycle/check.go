package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"os"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type operation struct {
	Code, Key, Value int
}

type scenario struct {
	Steps []operation
	Want  string
}

const (
	clearTable = iota
	get
	put
	table
	register
	registerSlot
	collect
)

func expected(steps []operation) string {
	entries := make(map[int]int)
	var generation, active int
	var registered bool
	observations := make([]string, 0, len(steps))
	for _, step := range steps {
		var found int
		switch step.Code {
		case clearTable, collect:
			if step.Code == clearTable || registered {
				clear(entries)
				active = 0
			}
		case register, registerSlot:
			registered = true
		case get, put, table:
			if active == 0 {
				generation++
				active = generation
			}
			if step.Code == get {
				found = entries[step.Key]
			}
			if step.Code == put {
				if _, exists := entries[step.Key]; !exists && len(entries) == 1000 {
					clear(entries)
				}
				entries[step.Key] = step.Value
			}
		}
		observations = append(observations, fmt.Sprintf("%d,%d,%d", active, len(entries), found))
	}
	return strings.Join(observations, "|")
}

func main() {
	populated := []operation{{get, 0, 0}, {put, 0, 1}, {put, 1, 2}, {table, 0, 0}, {collect, 0, 0},
		{get, 0, 0}, {get, 1, 0}, {clearTable, 0, 0}, {table, 0, 0}}
	cases := []scenario{{Steps: populated}, {Steps: append([]operation{{register, 0, 0}}, populated...)},
		{Steps: append([]operation{{registerSlot, 0, 0}}, populated...)}}
	for _, threshold := range []int{999, 1000, 1001, 1002} {
		var steps []operation
		for i := range threshold {
			steps = append(steps, operation{put, i, i % 7})
		}
		steps = append(steps, operation{get, 0, 0}, operation{put, threshold - 1, 8},
			operation{get, threshold - 1, 0}, operation{put, threshold, 9}, operation{get, 1, 0},
			operation{get, threshold, 0}, operation{clearTable, 0, 0}, operation{get, threshold, 0})
		cases = append(cases, scenario{Steps: steps})
	}
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for range 20_000 {
			steps := make([]operation, 1+random.Intn(12))
			for i := range steps {
				steps[i] = operation{Code: random.Intn(4), Key: random.Intn(20), Value: random.Intn(10)}
			}
			cases = append(cases, scenario{Steps: steps})
		}
	}
	var input bytes.Buffer
	for i := range cases {
		c := &cases[i]
		c.Want = expected(c.Steps)
		for j, step := range c.Steps {
			if j > 0 {
				input.WriteByte(' ')
			}
			fmt.Fprintf(&input, "%d %d %d", step.Code, step.Key, step.Value)
		}
		input.WriteByte('\n')
	}
	file, err := os.CreateTemp("", "golean-boring-cache")
	must(err)
	defer os.Remove(file.Name())
	defer file.Close()
	encoder := gob.NewEncoder(file)
	for i, lean := range check.LeanRows("godiff-boring-cache", len(cases), &input) {
		if want := cases[i].Want; lean != want {
			log.Fatalf("scenario %d: Lean got %q, want %q", i, lean, want)
		}
		must(encoder.Encode(cases[i]))
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_BORING_CACHE", file.Name()))
	must(check.TestInPackage("crypto/internal/boring/bcache", "TestGoLeanBoringCache",
		"difftest/crypto/internal/boring/bcache/lifecycle/testdata/cache_test.go"))
	fmt.Printf("%d cache scenarios agree, including seven boundaries and seeds 17, 2718, 65537\n", len(cases))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
