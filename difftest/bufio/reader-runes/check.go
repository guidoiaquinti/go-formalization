package main

import (
	"bufio"
	"bytes"
	"flag"
	"fmt"
	"io"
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
	appendCase := func(size, r, w, sticky, lastByte, lastRune, delimiter, length, chunk, idle, terminal, bufferStart, sourceStart int) {
		fmt.Fprintln(&input, size, r, w, sticky, lastByte, lastRune, delimiter, length, chunk, idle, terminal, bufferStart, sourceStart)
		cases++
	}
	for _, size := range []int{0, 1, 2, 3, 4, 16} {
		for _, end := range []int{0, size} {
			for _, delimiter := range []int{65, 169, 255, 10} {
				for _, idle := range []int{0, 99, 100, 101} {
					for terminal := range 5 {
						for pending := range 3 {
							appendCase(size, 0, end, pending, 255, 4, delimiter, size, 1, idle, terminal, 6, 6)
						}
					}
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			size := random.IntN(33)
			w := random.IntN(size + 1)
			appendCase(size, random.IntN(w+1), w, random.IntN(4), random.IntN(257)-1,
				random.IntN(6)-1, random.IntN(256), random.IntN(49), 1+random.IntN(32),
				random.IntN(5), random.IntN(5), random.IntN(16), random.IntN(16))
		}
	}
	tmp, err := os.MkdirTemp("", "golean-bufio-reader-runes-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	probe, output := filepath.Join(tmp, "input"), filepath.Join(tmp, "output")
	if err := os.WriteFile(probe, input.Bytes(), 0600); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_BUFIO_READER_RUNES_DIR", tmp); err != nil {
		return err
	}
	if err := check.TestInPackage("bufio", "TestGoLeanReaderRunes", "difftest/bufio/reader-runes/testdata/probe_test.go"); err != nil {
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
	for i, got := range check.LeanRows("godiff-bufio-reader-runes", cases, bytes.NewReader(input.Bytes())) {
		if got != expected[i] {
			return fmt.Errorf("row %d (%s): Lean %q, Go %q", i, fixtures[i], got, expected[i])
		}
	}
	fmt.Printf("%d deterministic reader fixtures matched for all three declarations\n", cases)
	return nil
}

type byteAndEOF struct{ sent bool }

func (r *byteAndEOF) Read(p []byte) (int, error) {
	if r.sent {
		return 0, io.EOF
	}
	r.sent = true
	p[0] = 'A'
	return 1, io.EOF
}

func contract() error {
	reader := bufio.NewReader(new(byteAndEOF))
	r, width, err := reader.ReadRune()
	if r != 'A' || width != 1 || err != nil {
		return fmt.Errorf("ReadRune = %q, %d, %v; want A, 1, nil", r, width, err)
	}
	line, err := reader.ReadSlice('\n')
	if len(line) != 0 || err != io.EOF {
		return fmt.Errorf("ReadSlice = %q, %v; want empty slice and EOF", line, err)
	}
	if err := reader.UnreadRune(); err != bufio.ErrInvalidUnreadRune {
		r, _, replay := reader.ReadRune()
		return fmt.Errorf("UnreadRune after ReadSlice = %v; want %v; following ReadRune = %q, %v",
			err, bufio.ErrInvalidUnreadRune, r, replay)
	}
	return nil
}

func main() {
	verifyContract := flag.Bool("contract", false, "check that an intervening ReadSlice invalidates UnreadRune")
	flag.Parse()
	work := run
	if *verifyContract {
		work = contract
	}
	if err := work(); err != nil {
		log.Fatal(err)
	}
}
