package main

import (
	"bytes"
	"fmt"
	"log"
	"math/rand/v2"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func run() error {
	var input bytes.Buffer
	count := 0
	add := func(w, p int64, wp, pp, mask int, flag int64) {
		fmt.Fprintf(&input, "%d %d %d %d %d %d\n", w, p, wp, pp, mask, flag)
		count++
	}
	for mask := range 128 {
		for flag := range 256 {
			add(-1, 37, flag%2, (flag/2)%2, mask, int64(flag))
		}
	}
	for wp := range 2 {
		for pp := range 2 {
			for _, width := range []int64{-1 << 63, -1, 0, 1, 1<<63 - 1} {
				for _, precision := range []int64{-1 << 63, -1, 0, 1, 1<<63 - 1} {
					add(width, precision, wp, pp, 4, 43)
				}
			}
		}
	}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			flag := int64(random.Uint64())
			if random.IntN(2) == 0 {
				flag = int64([]byte("-+# 0")[random.IntN(5)])
			}
			add(int64(random.Uint64()), int64(random.Uint64()), random.IntN(2), random.IntN(2), random.IntN(128), flag)
		}
	}
	output := check.LeanRows("godiff-fmt-pp-state", count, bytes.NewReader(input.Bytes()))
	file, err := os.CreateTemp("", "golean-fmt-pp-state-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	for i, row := range bytes.Split(bytes.TrimSuffix(input.Bytes(), []byte("\n")), []byte("\n")) {
		if _, err := fmt.Fprintf(file, "%s|%s\n", row, output[i]); err != nil {
			file.Close()
			return err
		}
	}
	if err := file.Close(); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_FMT_PP_STATE_CASES", file.Name()); err != nil {
		return err
	}
	const fixture = "difftest/fmt/pp-state/testdata/pp_state_test.go"
	if err := check.TestInPackage("fmt", "TestGoLeanFmtPPState", fixture, "difftest/fmt/pp-state/testdata/pp_state_export_test.go"); err != nil {
		return err
	}
	fmt.Printf("Go and Lean matched fmt printer state queries on %d cases\n", count)
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
