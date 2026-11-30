package main

import (
	"bufio"
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type row struct {
	Sec, Nsec           int64
	Magnitude, N        uint64
	Width, Flags        int
	Target              byte
	Input, Prefix, Want string
}

func main() {
	f, err := os.CreateTemp("", "go-lean-time-lexical-*.gob")
	must(err)
	defer os.Remove(f.Name())
	writer := bufio.NewWriter(f)
	enc := gob.NewEncoder(writer)
	compare := func(label string, rows []row) {
		var wire bytes.Buffer
		for _, r := range rows {
			fmt.Fprint(&wire, r.Sec, " ", r.Nsec, " ", r.Magnitude, " ", r.Width, " ", r.N, " ", r.Flags, " ", r.Target)
			for _, s := range []string{r.Input, r.Prefix} {
				fmt.Fprint(&wire, " -2")
				for _, b := range []byte(s) {
					fmt.Fprint(&wire, " ", b)
				}
			}
			fmt.Fprintln(&wire)
		}
		for i, got := range check.LeanRows("godiff-jsonv2-time-lexical", len(rows), &wire) {
			rows[i].Want = got
			must(enc.Encode(rows[i]))
		}
		fmt.Printf("%s: %d JSON time lexical cases\n", label, len(rows))
	}
	pow := func(n int) uint64 {
		x := uint64(1)
		for range n {
			x *= 10
		}
		return x
	}
	var fixed []row
	for _, sec := range []int64{0, 1, -1, 1<<63 - 1, -1 << 63} {
		for _, width := range []int{0, 1, 2, 9, 19} {
			for _, input := range []string{"", "+", "-", ".", ".0", "9", "001.5", "00\x00", "\xff\xfe", "012345678901234567890", "012345678901234567890x"} {
				for flags := range 8 {
					fixed = append(fixed, row{Sec: sec, Nsec: int64(flags%2) * 999999999, Magnitude: uint64(sec), N: pow(width) - 1, Width: width, Flags: flags, Target: '.', Input: input, Prefix: "\x00abc"})
				}
			}
		}
	}
	compare("boundaries", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		opaque := func() string { b := make([]byte, rng.Intn(30)); rng.Read(b); return string(b) }
		for block := range 4 {
			rows := make([]row, 5000)
			for i := range rows {
				width := rng.Intn(20)
				input := opaque()
				if i%2 == 0 {
					input = fmt.Sprintf("%d", rng.Uint64())
				}
				if i%3 == 0 {
					input = "." + input
				}
				if i%5 == 0 {
					input = "+" + input
				}
				if i%7 == 0 {
					input = "-" + input
				}
				target := byte(rng.Intn(256))
				if i%4 == 0 && len(input) > 0 {
					target = input[rng.Intn(len(input))]
				}
				rows[i] = row{Sec: int64(rng.Uint64()), Nsec: int64(rng.Intn(1000000000)), Magnitude: rng.Uint64(), N: rng.Uint64() % pow(width), Width: width, Flags: rng.Intn(8), Target: target, Input: input, Prefix: opaque()}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(writer.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_JSONV2_TIME_LEXICAL", f.Name()))
	must(check.TestInPackage("encoding/json/v2", "TestGoLeanTimeLexical", "difftest/encoding/json/v2/time-lexical/testdata/lexical_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
