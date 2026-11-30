package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Base     uint64
	Duration int64
	Format   string
	Want     string
}

func run() error {
	names := []string{"units", "sec", "milli", "micro", "nano", "iso8601"}
	formats := map[string]uint64{"units": 0, "sec": 1_000_000_000, "milli": 1_000_000, "micro": 1_000, "nano": 1, "iso8601": 8601}
	var rows []fixture
	var wire bytes.Buffer
	add := func(base uint64, duration int64, format string) {
		next, ok := formats[format]
		if !ok {
			next = base
		}
		rows = append(rows, fixture{base, duration, format, fmt.Sprintf("%t %d", ok, next)})
		fmt.Fprint(&wire, base)
		for _, b := range []byte(format) {
			fmt.Fprint(&wire, " ", b)
		}
		fmt.Fprintln(&wire)
	}
	for _, name := range append(names, "", "SEC", "seconds", "units\x00", " milli", "nano\xff") {
		for _, base := range []uint64{0, 8601, ^uint64(0)} {
			add(base, -1, name)
		}
	}
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for i := range 20_000 {
			name := names[i%len(names)]
			switch i / len(names) % 3 {
			case 1:
				mutated := []byte(name)
				mutated[rng.Intn(len(mutated))] ^= 1
				name = string(mutated)
			case 2:
				raw := make([]byte, rng.Intn(24))
				rng.Read(raw)
				name = string(raw)
			}
			add(rng.Uint64(), int64(rng.Uint64()), name)
		}
	}
	for i, got := range check.LeanRows("godiff-jsonv2-duration-init-format", len(rows), &wire) {
		if r := rows[i]; got != r.Want {
			return fmt.Errorf("row %d format %q base %d: Lean %q, expected %q", i, r.Format, r.Base, got, r.Want)
		}
	}
	f, err := os.CreateTemp("", "golean-duration-init-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	writeErr := gob.NewEncoder(f).Encode(rows)
	closeErr := f.Close()
	if writeErr != nil {
		return writeErr
	}
	if closeErr != nil {
		return closeErr
	}
	if err := os.Setenv("GOLEAN_DURATION_INIT", f.Name()); err != nil {
		return err
	}
	return check.TestInPackage("encoding/json/v2", "TestGoLeanDurationInit", "difftest/encoding/json/v2/duration-init-format/testdata/format_test.go")
}
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
