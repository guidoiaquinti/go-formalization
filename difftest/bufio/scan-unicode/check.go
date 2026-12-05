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
	appendCase := func(eof int, scalar rune, data []byte) {
		fmt.Fprint(&input, eof, " ", scalar)
		for _, x := range data {
			fmt.Fprint(&input, " ", x)
		}
		fmt.Fprintln(&input)
		cases++
	}
	spaces := []rune{9, 10, 11, 12, 13, 32, 133, 160, 5760, 8192, 8193, 8194, 8195, 8196, 8197, 8198, 8199, 8200, 8201, 8202, 8232, 8233, 8239, 8287, 12288}
	for eof := range 2 {
		for _, scalar := range append(spaces, -1, 0x7fffffff) {
			for delta := rune(-1); delta <= 1; delta++ {
				r := scalar + delta
				data := []byte(string(r) + "word" + string(r) + "tail")
				for end := 0; end <= len(data); end++ {
					appendCase(eof, r, data[:end])
				}
			}
		}
		for _, data := range [][]byte{{255}, {194}, {226, 130}, {240, 159, 146}, {237, 160, 128}, {239, 191, 189}, {0}} {
			appendCase(eof, 0, data)
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for i := range 20000 {
			n := random.IntN(24)
			var data []byte
			if i%2 == 0 {
				data = make([]byte, n)
				for k := range data {
					data[k] = byte(random.Uint32())
				}
			} else {
				for range n {
					r := rune(random.IntN(0x110000))
					if random.IntN(3) == 0 {
						r = spaces[random.IntN(len(spaces))]
					}
					data = append(data, string(r)...)
				}
			}
			scalar := rune(random.Uint32())
			if i%2 == 0 {
				scalar = rune(random.IntN(0x110000))
			}
			appendCase(random.IntN(2), scalar, data)
		}
	}
	tmp, err := os.MkdirTemp("", "golean-bufio-scan-unicode-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	probe, output := filepath.Join(tmp, "input"), filepath.Join(tmp, "output")
	if err := os.WriteFile(probe, input.Bytes(), 0600); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_BUFIO_SCAN_UNICODE_DIR", tmp); err != nil {
		return err
	}
	if err := check.TestInPackage("bufio", "TestGoLeanScanUnicode", "difftest/bufio/scan-unicode/testdata/probe_test.go"); err != nil {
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
	for i, got := range check.LeanRows("godiff-bufio-scan-unicode", cases, bytes.NewReader(input.Bytes())) {
		if got != expected[i] {
			return fmt.Errorf("row %d (%s): Lean %q, Go %q", i, fixtures[i], got, expected[i])
		}
	}
	fmt.Printf("%d deterministic split fixtures matched for all three declarations\n", cases)
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
