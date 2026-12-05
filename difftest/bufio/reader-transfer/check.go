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
	appendCase := func(size, start, end, sticky, length, chunk, idle, terminal, writerTo, readerFrom, delegateCount, delegateError int, plans [5]int) {
		fmt.Fprintln(&input, size, start, end, sticky, length, chunk, idle, terminal, writerTo, readerFrom,
			delegateCount, delegateError, plans[0], plans[1], plans[2], plans[3], plans[4])
		cases++
	}
	for _, size := range []int{1, 2, 4, 16} {
		for _, end := range []int{0, size} {
			for writerTo := range 2 {
				for readerFrom := range 2 {
					for _, idle := range []int{0, 99, 100, 101} {
						for plan := range 6 {
							appendCase(size, 0, end, plan%4, size+1, 1, idle, plan%5, writerTo, readerFrom,
								plan, plan%3, [5]int{plan})
						}
					}
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			size := 1 + random.IntN(32)
			end := random.IntN(size + 1)
			var plans [5]int
			for i := range plans {
				plans[i] = random.IntN(6)
			}
			appendCase(size, random.IntN(end+1), end, random.IntN(4), random.IntN(49), 1+random.IntN(32),
				random.IntN(5), random.IntN(5), random.IntN(2), random.IntN(2),
				random.IntN(33), random.IntN(3), plans)
		}
	}
	tmp, err := os.MkdirTemp("", "golean-bufio-reader-transfer-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	probe, output := filepath.Join(tmp, "input"), filepath.Join(tmp, "output")
	if err := os.WriteFile(probe, input.Bytes(), 0600); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_BUFIO_READER_TRANSFER_DIR", tmp); err != nil {
		return err
	}
	if err := check.TestInPackage("bufio", "TestGoLeanReaderTransfer", "difftest/bufio/reader-transfer/testdata/probe_test.go"); err != nil {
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
	for i, got := range check.LeanRows("godiff-bufio-reader-transfer", cases, bytes.NewReader(input.Bytes())) {
		if got != expected[i] {
			return fmt.Errorf("row %d (%s): Lean %q, Go %q", i, fixtures[i], got, expected[i])
		}
	}
	fmt.Printf("%d deterministic reader fixtures matched for both declarations\n", cases)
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

type plainWriter struct{ data []byte }

func (w *plainWriter) Write(p []byte) (int, error) { w.data = append(w.data, p...); return len(p), nil }

func contract() error {
	source := new(defectSource)
	reader := bufio.NewReader(source)
	dst := new(plainWriter) // No ReaderFrom method.
	n, err := reader.WriteTo(dst)
	fmt.Printf("WriteTo = %d, %v; output %q, reads %d; want 1, %v; output A, reads 1\n", n, err, dst.data, source.calls, injected)
	if n != 1 || err != injected || string(dst.data) != "A" || source.calls != 1 {
		return errors.New("WriteTo lost the error accompanying transferred data")
	}
	return nil
}

func main() {
	verifyContract := flag.Bool("contract", false, "check that WriteTo returns the error accompanying copied data")
	flag.Parse()
	work := run
	if *verifyContract {
		work = contract
	}
	if err := work(); err != nil {
		log.Fatal(err)
	}
}
