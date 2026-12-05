package main

import (
	"bytes"
	"fmt"
	"log"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func run() error {
	var input bytes.Buffer
	cases := 0
	appendCase := func(position int, data, byteKey, stringKey []byte) {
		fmt.Fprint(&input, position, " ", len(data), " ", len(byteKey))
		for _, bytes := range [][]byte{data, byteKey, stringKey} {
			for _, b := range bytes {
				fmt.Fprint(&input, " ", b)
			}
		}
		input.WriteByte('\n')
		cases++
	}
	for _, data := range [][]byte{nil, {}, []byte("abc"), []byte("é€𐍈"), {255, 0, 0xc3, 0xa9}, []byte("word\nword")} {
		for _, key := range [][]byte{nil, []byte("a"), []byte("word"), {255}, {0xa9}} {
			for pos := -2; pos <= len(data)+2; pos++ {
				appendCase(pos, data, key, data[:min(len(data), 2)])
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for i := range 20000 {
			randomBytes := func(n int) []byte {
				xs := make([]byte, n)
				for k := range xs {
					xs[k] = byte(random.Uint32())
				}
				return xs
			}
			data := randomBytes(random.IntN(42))
			if i%2 == 0 {
				data = []byte("é€𐍈\nword")
				data = append(data, randomBytes(random.IntN(24))...)
			}
			p := random.IntN(len(data)+5) - 2
			byteKey, stringKey := randomBytes(random.IntN(8)), randomBytes(random.IntN(8))
			if i%3 == 0 {
				start := random.IntN(len(data) + 1)
				byteKey = data[start : start+random.IntN(len(data)-start+1)]
				stringKey = data[:random.IntN(len(data)+1)]
			}
			appendCase(p, data, byteKey, stringKey)
		}
	}
	tmp, err := os.MkdirTemp("", "golean-regexp-input-memory-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	probe, output := filepath.Join(tmp, "input"), filepath.Join(tmp, "output")
	if err := os.WriteFile(probe, input.Bytes(), 0600); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_REGEXP_INPUT_MEMORY_DIR", tmp); err != nil {
		return err
	}
	if err := check.TestInPackage("regexp", "TestGoLeanRegexpInputMemory", "difftest/regexp/input-memory/testdata/probe_test.go"); err != nil {
		return err
	}
	goOutput, err := os.ReadFile(output)
	if err != nil {
		return err
	}
	expected := strings.Split(strings.TrimSuffix(string(goOutput), "\n"), "\n")
	if len(expected) != cases {
		return fmt.Errorf("Go returned %d rows, want %d", len(expected), cases)
	}
	fixtures := strings.Split(input.String(), "\n")
	for i, got := range check.LeanRows("godiff-regexp-input-memory", cases, bytes.NewReader(input.Bytes())) {
		if got != expected[i] {
			return fmt.Errorf("row %d (%s): Lean %q, Go %q", i, fixtures[i], got, expected[i])
		}
	}
	fmt.Printf("%d deterministic regexp input fixtures matched for all ten declarations\n", cases)
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
