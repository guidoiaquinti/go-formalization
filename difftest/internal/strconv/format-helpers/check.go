package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/big"
	"math/rand"
	"os"
	"slices"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Word                                             uint64
	Base                                             int
	Negative, Append                                 bool
	Length, Width, DigitWidth, Scale, Small, E2, E10 int
	Nil                                              bool
	Backing                                          []byte
	Want                                             string
}

func wire(input []byte) string {
	fields := make([]string, len(input))
	for i, v := range input {
		fields[i] = strconv.Itoa(int(v))
	}
	return strings.Join(fields, ",")
}

func optional(input []byte, missing bool) string {
	if missing {
		return "nil"
	}
	return "x" + wire(input)
}

func digits10(word uint64) string { return new(big.Int).SetUint64(word).Text(10) }
func pad(text string, width int) []byte {
	if width == 0 {
		return []byte{}
	}
	return []byte(strings.Repeat("0", width-len(text)) + text)
}

func floorLog(e int, positive func(int) int) int {
	if e < 0 {
		return -positive(-e) - 1
	}
	return positive(e)
}

func logTables() (map[int]int, map[int]int) {
	two, ten := make(map[int]int), make(map[int]int)
	for e := -1280; e <= 1280; e++ {
		two[e] = floorLog(e, func(n int) int { return len(new(big.Int).Lsh(big.NewInt(1), uint(n)).Text(10)) - 1 })
	}
	for e := -350; e <= 350; e++ {
		ten[e] = floorLog(e, func(n int) int { return new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(n)), nil).BitLen() - 1 })
	}
	return two, ten
}

func expected(r fixture, twos, tens map[int]int) string {
	decimal := digits10(r.Word)
	n := len(decimal)
	if r.Word == 0 {
		n = 0
	}
	small := "nil"
	if r.Small >= 0 && r.Small < 100 {
		small = optional([]byte(digits10(uint64(r.Small))), false)
	}
	fill := pad(decimal, r.Width)
	window := r.Backing[:r.Length]
	tail := "panic"
	if prefix := r.Length - len(decimal); prefix >= 0 {
		tail = fmt.Sprintf("%d:%s", prefix, wire(slices.Concat(window[:prefix], []byte(decimal))))
	}
	out := slices.Clone(window)
	dp, nd := 0, r.DigitWidth
	if nd <= r.Length {
		written := pad(decimal, nd)
		copy(out, written)
		dp, nd = r.DigitWidth+r.Scale, len(bytes.TrimRight(written, "0"))
	}
	fixed := fmt.Sprintf("%d:%d:%s", dp, nd, wire(out))
	radix := "panic"
	if r.Base >= 2 && r.Base <= 36 && r.Base != 10 {
		magnitude := r.Word
		if r.Negative {
			magnitude = -magnitude
		}
		stringResult := new(big.Int).SetUint64(magnitude).Text(r.Base)
		if r.Negative {
			stringResult = "-" + stringResult
		}
		original := slices.Clone(r.Backing)
		if r.Append {
			digits := []byte(stringResult)
			reused := len(original)-r.Length >= len(digits)
			if reused {
				copy(original[r.Length:], digits)
			}
			radix = fmt.Sprintf("%s::%s:%t", optional(slices.Concat(window, digits), false), optional(original, r.Nil), reused)
		} else {
			radix = fmt.Sprintf("nil:%s:%s:false", wire([]byte(stringResult)), optional(original, r.Nil))
		}
	}
	return fmt.Sprintf("%d|%d|%d|%s|%s|%s|%s|%s", n, twos[r.E2], tens[r.E10], small, wire(fill), tail, fixed, radix)
}

func row(word uint64, i int, back []byte) fixture {
	length := i % (len(back) + 1)
	nd := len(digits10(word))
	width := nd + i%17
	setWidth := nd + i%9
	if word == 0 && i%4 == 0 {
		width, setWidth = 0, 0
	}
	return fixture{Word: word, Base: i%41 - 2, Negative: i%2 == 0, Append: i%3 != 0, Length: length, Width: width, DigitWidth: setWidth,
		Scale: i%401 - 200, Small: i%110 - 5, E2: i%2561 - 1280, E10: i%701 - 350, Nil: back == nil, Backing: back}
}

func main() {
	twos, tens := logTables()
	var rows []fixture
	for v := range 65536 {
		rows = append(rows, row(uint64(v), v, []byte{165, 0, 2, 80, 1, 4, 3, 90}))
	}
	for i := range 2561 {
		rows = append(rows, row(^uint64(0), i, make([]byte, 28)))
	}
	for _, base := range []uint64{2, 10} {
		for power := uint64(1); ; power *= base {
			for _, word := range []uint64{power - 1, power, power + 1} {
				for n := range 41 {
					rows = append(rows, row(word, n, make([]byte, n%31)))
				}
			}
			if power > ^uint64(0)/base {
				break
			}
		}
	}
	boundaries := len(rows)
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for i := range 20_000 {
			back := make([]byte, random.Intn(35))
			_, err := random.Read(back)
			must(err)
			if i%7 == 0 {
				back = nil
			}
			word := random.Uint64()
			if i%3 == 0 {
				word %= 100000
			}
			rows = append(rows, row(word, random.Intn(30000), back))
		}
	}
	var input bytes.Buffer
	boolInt := func(b bool) int {
		if b {
			return 1
		}
		return 0
	}
	for _, r := range rows {
		fmt.Fprintf(&input, "%d %d %d %d %d %d %d %d %d %d %d %d", r.Word, r.Base, boolInt(r.Negative), boolInt(r.Append), r.Length, r.Width,
			r.DigitWidth, r.Scale, r.Small, r.E2, r.E10, boolInt(r.Nil))
		for _, b := range r.Backing {
			fmt.Fprint(&input, " ", b)
		}
		input.WriteByte('\n')
	}
	file, err := os.CreateTemp("", "golean-strconv-format-helpers")
	must(err)
	defer os.Remove(file.Name())
	defer file.Close()
	enc := gob.NewEncoder(file)
	for i, lean := range check.LeanRows("godiff-internal-strconv-format-helpers", len(rows), &input) {
		r := rows[i]
		r.Want = expected(r, twos, tens)
		if lean != r.Want {
			log.Fatalf("row %d %+v: Lean %q", i, r, lean)
		}
		must(enc.Encode(r))
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_STRCONV_FORMAT_HELPERS", file.Name()))
	must(check.TestInPackage("internal/strconv", "TestGoLeanFormatHelpers",
		"difftest/internal/strconv/format-helpers/testdata/export_test.go",
		"difftest/internal/strconv/format-helpers/testdata/format_helpers_test.go"))
	fmt.Printf("%d integer format helper cases agree, including %d boundaries and seeds 17, 2718, 65537\n", len(rows), boundaries)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
