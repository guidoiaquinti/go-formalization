package main

import (
	"bytes"
	"fmt"
	"log"
	"math"
	"math/rand/v2"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func run() error {
	var input bytes.Buffer
	var want []string
	add := func(v uint32, count int, failed bool) {
		flag := 0
		if failed {
			flag = 1
		}
		fmt.Fprintf(&input, "%d %d %d\n", v, count, flag)
		var accepted bool
		switch v {
		case 11, 19, 21, 22, 23, 25, 26:
			accepted = true
		}
		want = append(want, fmt.Sprintf("%t %d %t", accepted, count, failed))
	}
	for v := range 64 {
		add(uint32(v), 0, false)
		add(uint32(v), 3, true)
	}
	for _, v := range []uint32{127, 65535, math.MaxUint32} {
		add(v, 1, false)
		add(v, 2, true)
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20_000 {
			v := random.Uint32()
			if v&1 == 0 {
				v %= 32
			}
			add(v, random.IntN(10), random.IntN(2) == 1)
		}
	}
	rows := check.LeanRows("godiff-trace-version-header", len(want), bytes.NewReader(input.Bytes()))
	f, err := os.CreateTemp("", "golean-trace-version-")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	defer f.Close()
	for i, row := range bytes.Split(input.Bytes(), []byte{'\n'})[:len(want)] {
		if rows[i] != want[i] {
			return fmt.Errorf("row %d: Lean %q, want %q", i, rows[i], want[i])
		}
		if _, err := fmt.Fprintf(f, "%s %s\n", row, want[i]); err != nil {
			return err
		}
	}
	if err := f.Close(); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_TRACE_VERSION_INPUT", f.Name()); err != nil {
		return err
	}
	const fixture = "difftest/internal/trace/version/header/testdata/header_test.go"
	if err := check.TestInPackage("internal/trace/version", "TestGoLeanTraceVersion", fixture); err != nil {
		return err
	}
	fmt.Printf("Version.Valid and WriteHeader agreed on %d profiles each\n", len(want))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
