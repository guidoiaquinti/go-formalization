package main

import (
	"bytes"
	"fmt"
	"log"
	"maps"
	"math/rand/v2"
	"os"
	"slices"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type namedMap map[int]int

func encode(m namedMap) string {
	if m == nil {
		return "nil"
	}
	var out strings.Builder
	out.WriteString("map")
	for _, k := range slices.Sorted(maps.Keys(m)) {
		fmt.Fprintf(&out, " %d:%d", k, m[k])
	}
	return out.String()
}

func run() error {
	var input bytes.Buffer
	var wants []string
	add := func(m namedMap, threshold int) {
		marker := 0
		if m != nil {
			marker = 1
		}
		fmt.Fprintf(&input, "%d %d", marker, threshold)
		for k, v := range m {
			fmt.Fprintf(&input, " %d %d", k, v)
		}
		input.WriteByte('\n')
		before := encode(m)
		var retained namedMap
		if m != nil {
			retained = make(namedMap)
			for k, v := range m {
				if k+v >= threshold {
					retained[k] = v
				}
			}
		}

		copied := maps.Clone(m)
		if got := encode(copied); got != before {
			log.Fatalf("Clone(%v) = %q, want %q", m, got, before)
		}
		if copied != nil {
			copied[100] = 123
			if _, aliased := m[100]; aliased {
				log.Fatal("Clone populated the source")
			}
		}
		originalLength := len(m)
		visited := make(map[int]bool)
		maps.DeleteFunc(m, func(k, v int) bool {
			if actual, ok := m[k]; !ok || actual != v || visited[k] {
				log.Fatalf("invalid callback entry (%d, %d)", k, v)
			}
			visited[k] = true
			return k+v < threshold
		})
		if got := encode(m); got != encode(retained) {
			log.Fatalf("DeleteFunc = %q, want %q", got, encode(retained))
		}
		if len(visited) != originalLength {
			log.Fatalf("DeleteFunc visited %d of %d keys", len(visited), originalLength)
		}
		privateResult := before
		if marker == 0 {
			privateResult = "panic"
		}
		wants = append(wants, fmt.Sprintf("%s | %t | %s | %s", before, marker == 1, encode(retained), privateResult))
	}
	for _, values := range []namedMap{nil, {}, {1: 2}, {-1: -2, 0: 0, 3: 4}} {
		for _, threshold := range []int{-10, 0, 3, 10} {
			var m namedMap
			if values != nil {
				m = make(namedMap)
				for k, v := range values {
					m[k] = v
				}
			}
			add(m, threshold)
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20_000 {
			m := make(namedMap)
			for range random.IntN(21) {
				m[random.IntN(41)-20] = random.IntN(41) - 20
			}
			add(m, random.IntN(91)-45)
		}
	}
	for i, got := range check.LeanRows("godiff-maps-clone-delete", len(wants), bytes.NewReader(input.Bytes())) {
		if got != wants[i] {
			log.Fatalf("row %d: Lean=%q, want %q", i, got, wants[i])
		}
	}
	f, err := os.CreateTemp("", "golean-map-clone-")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	defer f.Close()
	if _, err := f.Write(input.Bytes()); err != nil {
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_MAP_CLONE_INPUT", f.Name()); err != nil {
		return err
	}
	const fixture = "difftest/maps/clone-delete/testdata/clone_test.go"
	if err := check.TestInPackage("maps", "TestGoLeanPrivateClone", fixture); err != nil {
		return err
	}
	fmt.Printf("maps.Clone, clone and DeleteFunc matched %d profiles each\n", len(wants))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
