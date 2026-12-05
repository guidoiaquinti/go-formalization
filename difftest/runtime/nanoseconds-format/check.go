package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math"
	"math/rand/v2"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	NS           uint64
	Size, Offset int
	Rendered     string
}

func specify(size int, ns uint64) fixture {
	rendered := ""
	switch {
	case ns < 1_000:
		return fixture{ns, size, 0, "0"}
	case ns < 100_000:
		rendered = fmt.Sprintf("0.%03d", ns/1_000)
	case ns < 1_000_000:
		rendered = fmt.Sprintf("0.%02d", ns/10_000)
	case ns < 10_000_000:
		tenths := ns / 100_000
		rendered = fmt.Sprintf("%d.%d", tenths/10, tenths%10)
	default:
		rendered = strconv.FormatUint(ns/1_000_000, 10)
	}
	return fixture{ns, size, size - len(rendered), rendered}
}

func run() error {
	file, err := os.CreateTemp("", "golean-runtime-nanoseconds-format-")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	defer file.Close()

	enc := json.NewEncoder(file)
	var wire strings.Builder
	var wants []string
	add := func(size int, ns uint64) error {
		f := specify(size, ns)
		fmt.Fprintf(&wire, "%d %d\n", size, ns)
		wants = append(wants, fmt.Sprintf("%d:%s", f.Offset, f.Rendered))
		return enc.Encode(f)
	}
	for _, size := range []int{16, 20, 40} {
		for _, ns := range []uint64{0, 1, 999, 1000, 1001, 9999, 10000, 99999, 100000, 100001, 999999, 1000000, 1000001, 9999999, 10000000, 10000001, math.MaxUint64 / 2, math.MaxUint64 - 1, math.MaxUint64} {
			if err := add(size, ns); err != nil {
				return err
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		rng := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			size := 16 + rng.IntN(25)
			ns := rng.Uint64()
			switch rng.IntN(5) {
			case 0:
				ns %= 1000
			case 1:
				ns %= 100000
			case 2:
				ns %= 1000000
			case 3:
				ns %= 10000000
			}
			if err := add(size, ns); err != nil {
				return err
			}
		}
	}

	if err := file.Close(); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_RUNTIME_NANOSECONDS_FORMAT", file.Name()); err != nil {
		return err
	}
	defer os.Unsetenv("GOLEAN_RUNTIME_NANOSECONDS_FORMAT")
	const dir = "difftest/runtime/nanoseconds-format/testdata/"
	if err := check.TestInPackage("runtime", "TestGoLeanFmtNSAsMS", dir+"export_test.go", dir+"nanoseconds_format_test.go"); err != nil {
		return err
	}
	for i, got := range check.LeanRows("godiff-runtime-nanoseconds-format", len(wants), strings.NewReader(wire.String())) {
		if got != wants[i] {
			return fmt.Errorf("case %d: Lean = %q, want %q", i, got, wants[i])
		}
	}
	fmt.Printf("Go and Lean agree on %d deterministic and seeded nanosecond format cases.\n", len(wants))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
