package main

import (
	"fmt"
	"log"
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strings"
	"unicode"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func run() error {
	dir, err := os.MkdirTemp("", "golean-reflect-is-letter-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	request, result := filepath.Join(dir, "runes"), filepath.Join(dir, "results")
	var input strings.Builder
	var starts []int64
	count := 0
	add := func(first int64, size int) {
		fmt.Fprintf(&input, "%d %d\n", first, size)
		starts = append(starts, first)
		count += size
	}
	for start := 0; start <= unicode.MaxRune; start += 4096 {
		add(int64(start), min(4096, unicode.MaxRune-start+1))
	}
	for _, r := range []int64{math.MinInt32, -65536 + 65, -65536 + 95, -129, -128, -1, unicode.MaxRune + 1, 0x110041, math.MaxInt32} {
		add(r, 1)
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 512))
		for range 20000 {
			add(int64(int32(random.Uint32())), 1)
		}
	}
	if err := os.WriteFile(request, []byte(input.String()), 0600); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_REFLECT_IS_LETTER_IN", request); err != nil {
		return err
	}
	defer os.Unsetenv("GOLEAN_REFLECT_IS_LETTER_IN")
	if err := os.Setenv("GOLEAN_REFLECT_IS_LETTER_OUT", result); err != nil {
		return err
	}
	defer os.Unsetenv("GOLEAN_REFLECT_IS_LETTER_OUT")
	const fixtures = "difftest/reflect/is-letter/testdata/"
	if err := check.TestInPackage("reflect", "TestGoLeanReflectIsLetter",
		fixtures+"export_test.go", fixtures+"is_letter_test.go"); err != nil {
		return err
	}
	raw, err := os.ReadFile(result)
	if err != nil {
		return err
	}
	wants := strings.Split(strings.TrimSuffix(string(raw), "\n"), "\n")
	if len(wants) != len(starts) {
		return fmt.Errorf("Go returned %d rows, want %d", len(wants), len(starts))
	}
	for i, got := range check.LeanRows("godiff-reflect-is-letter", len(wants), strings.NewReader(input.String())) {
		if got != wants[i] {
			mismatch := 0
			for mismatch < min(len(got), len(wants[i])) && got[mismatch] == wants[i][mismatch] {
				mismatch++
			}
			return fmt.Errorf("rune %d: different classification in batch %d at offset %d", starts[i]+int64(mismatch), i, mismatch)
		}
	}
	fmt.Printf("Go and Lean agree on %d reflect.isLetter inputs.\n", count)
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
