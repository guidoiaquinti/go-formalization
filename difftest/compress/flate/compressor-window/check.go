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
	Op, Level, Size, Before, Index, Offset, Seed, Style, Present int
	Want                                                         string
}

func main() {
	var cases []fixture
	for op := range 8 {
		for level := -5; level <= 12; level++ {
			for _, size := range []int{0, 1, 3, 4, 12, 16, 63, 255, 256, 257, 258} {
				if (op == 6 || op == 7) && level >= -1 && level <= 6 && level != 0 && size > 12 {
					continue
				}
				for style := range 6 {
					cases = append(cases, fixture{Op: op, Level: level, Size: size, Before: (size + style) % 19,
						Index: size, Offset: 13 + style, Seed: 92 + style, Style: style, Present: style % 2})
				}
			}
		}
	}
	for _, index := range []int{65273, 65274, 65275, 65535} {
		for _, offset := range []int{23, (1 << 28) - 32769, (1 << 28) - 32768, (1 << 28) - 32767} {
			for _, block := range []int{7, 32767, 32768, 33000} {
				cases = append(cases, fixture{Op: 4, Level: 8, Size: 129, Before: min(index+7, 65536), Index: index,
					Offset: offset, Seed: 73, Style: block})
			}
		}
	}
	for level := -2; level <= 9; level++ {
		for _, offset := range []int{2147090436, 2147090437, 2147090438, 2147483647} {
			for _, style := range []int{0, 1, 3, 4} {
				cases = append(cases, fixture{Op: 3, Level: level, Offset: offset, Before: 7, Index: 6, Seed: 93, Style: style})
			}
		}
		if level == -2 || level == 0 || level >= 7 {
			for _, op := range []int{5, 6, 7} {
				for _, n := range []int{32767, 32768, 32769, 65536} {
					cases = append(cases, fixture{Op: op, Level: level, Size: n, Offset: 1, Seed: 109, Style: 3, Present: 1})
				}
			}
		} else {
			for _, n := range []int{32767, 32768, 32769, 65536} {
				cases = append(cases, fixture{Op: 5, Level: level, Size: n, Offset: 1, Seed: 109, Style: 3, Present: 1})
			}
		}
	}
	fixed := len(cases)
	for _, seed := range []int64{17, 2718, 65537} {
		r := rand.New(rand.NewSource(seed))
		for i := range 20_000 {
			c := fixture{Op: i % 8, Level: r.Intn(18) - 5, Size: r.Intn(99), Before: r.Intn(70), Index: r.Intn(120),
				Offset: r.Intn(7000), Seed: r.Intn(256), Style: r.Intn(22), Present: r.Intn(2)}
			if (c.Op == 6 || c.Op == 7) && c.Level >= -1 && c.Level <= 6 && c.Level != 0 {
				c.Size %= 13
			}
			if c.Op == 3 && c.Level >= -1 && c.Level <= 6 && c.Level != 0 && i%7 == 0 {
				c.Offset = 2147090437 + r.Intn(9) - 4
			}
			cases = append(cases, c)
		}
	}
	var in bytes.Buffer
	for _, c := range cases {
		fmt.Fprintln(&in, c.Op, c.Level, c.Size, c.Before, c.Index, c.Offset, c.Seed, c.Style, c.Present)
	}
	for i, row := range check.LeanRows("godiff-flate-compressor-window", len(cases), &in) {
		cases[i].Want = row
	}
	f, err := os.CreateTemp("", "flate-compressor-window-*.gob")
	must(err)
	defer os.Remove(f.Name())
	must(gob.NewEncoder(f).Encode(cases))
	must(f.Close())
	must(os.Setenv("GOLEAN_FLATE_COMPRESSOR_WINDOW", f.Name()))
	must(check.TestInPackage("compress/flate", "TestGoLeanCompressorWindow",
		"difftest/compress/flate/compressor-window/testdata/window_test.go",
		"difftest/compress/flate/block-writer/testdata/block_writer_test.go"))
	fmt.Printf("%d compressor window observations, including %d boundaries and seeds 17, 2718, 65537\n", len(cases), fixed)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
