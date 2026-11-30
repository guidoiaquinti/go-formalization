package main

import (
	"bytes"
	"encoding/gob"
	"flag"
	"fmt"
	"log"
	"math/rand"
	"os"
	"strconv"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Level, Mode   int
	First, Second []byte
	Want          string
}

func run(levelOnly int) error {
	if levelOnly < 0 || levelOnly > 6 {
		return fmt.Errorf("invalid level %d", levelOnly)
	}
	var input bytes.Buffer
	var rows []fixture
	add := func(level, mode int, first, second []byte) {
		fmt.Fprint(&input, level, " ", mode, " ", len(first))
		for _, block := range [][]byte{first, second} {
			for _, b := range block {
				fmt.Fprint(&input, " ", b)
			}
		}
		fmt.Fprintln(&input)
		rows = append(rows, fixture{Level: level, Mode: mode, First: first, Second: second})
	}
	for _, level := range []int{1, 2, 3, 4, 5, 6} {
		if levelOnly != 0 && level != levelOnly {
			continue
		}
		for mode := range 3 {
			for _, n := range []int{0, 1, 12, 13, 14, 31, 32, 127, 258, 262, 519} {
				add(level, mode, bytes.Repeat([]byte("a"), n), bytes.Repeat([]byte("ab"), n))
				add(level, mode, nil, bytes.Repeat([]byte("a"), n))
			}
		}
		for _, seed := range []int64{17, 2718, 65537} {
			rng := rand.New(rand.NewSource(seed))
			block := func() []byte {
				n := rng.Intn(90)
				result := make([]byte, n)
				alphabet := []int{1, 2, 4, 16, 256}[rng.Intn(5)]
				for i := range result {
					result[i] = byte(rng.Intn(alphabet))
				}
				return result
			}
			for range 20_000 {
				first, second := block(), block()
				if rng.Intn(3) == 0 {
					second = bytes.Clone(first)
				}
				add(level, rng.Intn(3), first, second)
			}
		}
	}
	for i, got := range check.LeanRows("godiff-flate-fast-level-one", len(rows), &input) {
		rows[i].Want = got
	}
	f, err := os.CreateTemp("", "golean-fast-level-one-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	err = gob.NewEncoder(f).Encode(rows)
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	if err := os.Setenv("GOLEAN_FAST_LEVEL_ONE", f.Name()); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_FAST_LEVEL_SELECTION", strconv.Itoa(levelOnly)); err != nil {
		return err
	}
	return check.TestInPackage("compress/flate", "TestGoLeanFastLevelOne",
		"difftest/compress/flate/fast-level-one/testdata/level_test.go")
}

func main() {
	level := flag.Int("level", 0, "check one level (default checks all)")
	flag.Parse()
	if err := run(*level); err != nil {
		log.Fatal(err)
	}
}
