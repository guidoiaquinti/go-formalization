package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Keys   [][]byte
	Values []int
	Want   [][]byte
}

// order uses insertion into an independently maintained sorted list.
func order(keys [][]byte) (unique, sorted [][]byte) {
	sorted = make([][]byte, 0, len(keys))
	for _, key := range keys {
		i := 0
		for i < len(sorted) && bytes.Compare(sorted[i], key) < 0 {
			i++
		}
		if i < len(sorted) && bytes.Equal(sorted[i], key) {
			continue
		}
		unique = append(unique, key)
		sorted = append(sorted, nil)
		copy(sorted[i+1:], sorted[i:])
		sorted[i] = key
	}
	return unique, sorted
}

func writeKeys(out *strings.Builder, keys [][]byte) {
	fmt.Fprint(out, len(keys))
	for _, key := range keys {
		fmt.Fprintf(out, " %d", len(key))
		for _, b := range key {
			fmt.Fprintf(out, " %d", b)
		}
	}
}

func compare() error {
	var cases []fixture
	var lean strings.Builder
	var expected []string
	add := func(keys [][]byte, values []int) {
		unique, sorted := order(keys)
		cases = append(cases, fixture{keys, values, sorted})
		if keys == nil {
			fmt.Fprint(&lean, "0 ")
		} else {
			fmt.Fprint(&lean, "1 ")
		}
		writeKeys(&lean, unique)
		lean.WriteByte('\n')
		var row strings.Builder
		writeKeys(&row, sorted)
		expected = append(expected, row.String())
	}
	add(nil, nil)
	add([][]byte{}, []int{})
	fixed := [][][]byte{
		{{}},
		{{'b'}, {'a'}, {'b'}},
		{{'a', 0}, {'a'}, {0}, {}},
		{{255}, {128}, {127}, {0}, {0, 255}, {0, 128}},
		{[]byte("é"), []byte("e\u0301"), {0xc3}, {0xff, 0xfe}},
	}
	for _, keys := range fixed {
		add(keys, make([]int, len(keys)))
	}
	allBytes := make([][]byte, 256)
	for i := range allBytes {
		allBytes[i] = []byte{byte(255 - i)}
	}
	add(allBytes, make([]int, len(allBytes)))

	seeds := []uint64{17, 2718, 65537}
	for _, seed := range seeds {
		random := rand.New(rand.NewPCG(seed, 0))
		for i := range 20000 {
			keys := make([][]byte, random.IntN(13))
			values := make([]int, len(keys))
			tag := byte(random.Uint32())
			for j := range keys {
				raw := make([]byte, random.IntN(9))
				for k := range raw {
					raw[k] = byte(random.Uint32())
				}
				if j > 0 && i%4 == 0 {
					raw = keys[random.IntN(j)]
				} else if i%3 == 0 {
					raw = append([]byte{tag, 0}, raw...)
				}
				keys[j] = raw
				values[j] = random.IntN(65536) - 32768
			}
			add(keys, values)
		}
	}

	dir, err := os.MkdirTemp("", "golean-doc-sorted-keys-")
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
	const casesEnv = "GOLEAN_DOC_SORTED_KEYS_CASES"
	if err := os.Setenv(casesEnv, path); err != nil {
		return err
	}
	defer os.Unsetenv(casesEnv)
	const fixture = "difftest/go/doc/sorted-keys/testdata/sorted_keys_test.go"
	if err := check.TestInPackage("go/doc", "TestGoLeanDocSortedKeys", fixture); err != nil {
		return err
	}
	for i, got := range check.LeanRows("godiff-doc-sorted-keys", len(expected), strings.NewReader(lean.String())) {
		if got != expected[i] {
			return fmt.Errorf("case %d: Lean returned %q, want %q", i, got, expected[i])
		}
	}
	fmt.Printf("go/doc.sortedKeys: %d Go and Lean cases agree (PCG seeds %v, stream 0)\n", len(cases), seeds)
	return nil
}

func main() {
	if err := compare(); err != nil {
		log.Fatal(err)
	}
}
