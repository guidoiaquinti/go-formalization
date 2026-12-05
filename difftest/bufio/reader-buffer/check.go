package main

import (
	"bufio"
	"bytes"
	"errors"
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
	appendCase := func(size, r, w, sticky, lastByte, lastRune, n, length, chunk, idle, terminal int) {
		fmt.Fprintln(&input, size, r, w, sticky, lastByte, lastRune, n, length, chunk, idle, terminal)
		cases++
	}
	for _, size := range []int{0, 1, 4, 16} {
		for _, r := range []int{0, size} {
			for _, request := range []int{-1, 0, 1, size, size + 1} {
				for _, idle := range []int{0, 99, 100, 101} {
					for terminal := range 5 {
						for pending := range 3 {
							appendCase(size, r, size, pending, 255, 4, request, size, 1, idle, terminal)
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
				random.IntN(6)-1, random.IntN(50)-1, random.IntN(49), 1+random.IntN(32),
				random.IntN(5), random.IntN(5))
		}
	}
	tmp, err := os.MkdirTemp("", "golean-bufio-reader-buffer-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	probe, output := filepath.Join(tmp, "input"), filepath.Join(tmp, "output")
	if err := os.WriteFile(probe, input.Bytes(), 0600); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_BUFIO_READER_BUFFER_DIR", tmp); err != nil {
		return err
	}
	if err := check.TestInPackage("bufio", "TestGoLeanReaderBuffer", "difftest/bufio/reader-buffer/testdata/probe_test.go"); err != nil {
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
	for i, got := range check.LeanRows("godiff-bufio-reader-buffer", cases, bytes.NewReader(input.Bytes())) {
		if got != expected[i] {
			return fmt.Errorf("row %d (%s): Lean %q, Go %q", i, fixtures[i], got, expected[i])
		}
	}
	fmt.Printf("%d deterministic reader fixtures matched for all four declarations\n", cases)
	return nil
}

var injected = errors.New("injected source error")

type defectSource struct{ calls int }

func (s *defectSource) Read(p []byte) (int, error) {
	s.calls++
	if s.calls == 1 {
		p[0] = 'A'
		return 1, injected
	}
	return 0, io.EOF
}

func contract() error {
	prepare := func() (*bufio.Reader, *defectSource) {
		source := new(defectSource)
		reader := bufio.NewReader(source)
		value, err := reader.ReadByte()
		if value != 'A' || err != nil {
			log.Fatalf("first byte = %q, %v; want A, nil", value, err)
		}
		return reader, source
	}
	reader, source := prepare()
	_, err := reader.Peek(1)
	if err != injected || source.calls != 1 {
		return fmt.Errorf("control Peek = %v after %d source calls; want pending error after 1 call", err, source.calls)
	}
	reader, source = prepare()
	n, err := reader.Discard(1)
	fmt.Printf("Discard = %d, %v after %d source calls; want 0, %v after 1 call\n", n, err, source.calls, injected)
	if n != 0 || err != injected || source.calls != 1 {
		return errors.New("Discard lost a pending source error")
	}
	return nil
}

func main() {
	verifyContract := flag.Bool("contract", false, "check that Discard reports the pending source error")
	flag.Parse()
	work := run
	if *verifyContract {
		work = contract
	}
	if err := work(); err != nil {
		log.Fatal(err)
	}
}
