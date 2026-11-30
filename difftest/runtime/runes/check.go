package main

import (
	"bufio"
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math"
	"math/rand"
	"os"
	"strings"
	"unicode/utf8"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Mode, Capacity int
	Offset         uint
	Value          int64
	Scratch        bool
	Data           string
	Runes          []rune
	Want           string
}

var lengths = []int{0, 1, 2, 28, 29, 30, 31, 32, 33, 63}
var landmarks = []int64{-1, -2147483648, math.MinInt64, 0, 1, 0x7f, 0x80, 0x7ff,
	0x800, 0xd7ff, 0xd800, 0xdfff, 0xe000, 0xfffd, 0xffff, 0x10000, 0x10ffff,
	0x110000, 4294967361, math.MaxInt64}

func enoughCapacity(value int64, slack int) int {
	width := utf8.RuneLen(rune(value))
	if width < 0 {
		width = 3
	}
	return width + slack
}

func boundaries() []fixture {
	var out []fixture
	for _, scratch := range []bool{false, true} {
		for _, text := range []string{"", "ASCII", "aé雪💧", "\x00\xff", "\xc0\x80", "\xe0\x80\x80",
			"\xed\xa0\x80", "\xf4\x90\x80\x80", "\xef\xbf\xbd", "\xf0\x9f\x92", strings.Repeat("é", 32), strings.Repeat("é", 33)} {
			for _, offset := range []uint{0, 1, 2, uint(len(text)), uint(len(text)) + 1, ^uint(0)} {
				out = append(out, fixture{Scratch: scratch, Data: text, Offset: offset})
			}
		}
		for _, value := range landmarks {
			for slack := range 5 {
				out = append(out, fixture{Mode: 1, Value: value, Capacity: enoughCapacity(value, slack), Scratch: scratch})
			}
		}
		for _, length := range lengths {
			for _, value := range []rune{0, 65, 'é', -1, '💧'} {
				data := make([]rune, length)
				for i := range data {
					data[i] = value
				}
				out = append(out, fixture{Mode: 2, Scratch: scratch, Runes: data})
			}
		}
	}
	return out
}

func sample(mode int, rng *rand.Rand) fixture {
	c := fixture{Mode: mode, Scratch: rng.Intn(2) == 0}
	switch mode {
	case 0:
		data := make([]byte, rng.Intn(70))
		rng.Read(data)
		c.Data = string(data)
		c.Offset = uint(rng.Intn(len(c.Data) + 2))
	case 1:
		c.Value = int64(rng.Uint64())
		if rng.Intn(2) == 0 {
			c.Value = int64(rng.Intn(0x110010))
		}
		c.Capacity = enoughCapacity(c.Value, rng.Intn(5))
	case 2:
		c.Runes = make([]rune, rng.Intn(40))
		for i := range c.Runes {
			if i%2 == 0 {
				c.Runes[i] = rune(rng.Intn(0x110010))
			} else {
				c.Runes[i] = rune(rng.Uint32())
			}
		}
	}
	return c
}

func main() {
	f, err := os.CreateTemp("", "golean-runtime-runes-*.gob")
	must(err)
	defer os.Remove(f.Name())
	writer := bufio.NewWriter(f)
	enc := gob.NewEncoder(writer)
	compare := func(label string, rows []fixture) {
		var input bytes.Buffer
		for _, c := range rows {
			scratch := 0
			if c.Scratch {
				scratch = 1
			}
			switch c.Mode {
			case 0:
				fmt.Fprint(&input, 0, " ", scratch, " ", c.Offset)
				for _, b := range []byte(c.Data) {
					fmt.Fprint(&input, " ", b)
				}
				fmt.Fprintln(&input)
			case 1:
				fmt.Fprintln(&input, 1, c.Value)
			case 2:
				fmt.Fprint(&input, 2, " ", scratch)
				for _, value := range c.Runes {
					fmt.Fprint(&input, " ", value)
				}
				fmt.Fprintln(&input)
			}
		}
		for i, got := range check.LeanRows("godiff-runtime-runes", len(rows), &input) {
			rows[i].Want = got
			must(enc.Encode(rows[i]))
		}
		fmt.Printf("%s: %d Lean rows\n", label, len(rows))
	}
	compare("boundaries", boundaries())
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for block := range 4 {
			rows := make([]fixture, 5000)
			for i := range rows {
				rows[i] = sample((block*len(rows)+i)%3, rng)
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(writer.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_RUNTIME_RUNES", f.Name()))
	const dir = "difftest/runtime/runes/testdata/"
	must(check.TestInPackage("runtime", "TestGoLeanRuntimeRunes", dir+"export_test.go", dir+"runes_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
