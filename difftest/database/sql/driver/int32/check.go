package main

import (
	"database/sql/driver"
	"fmt"
	"log"
	"math"
	"math/rand"
	"strconv"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type profile struct {
	kind int
	word uint64
	text string
}

type signed int64
type unsigned uint64
type text string

func main() {
	var edges []profile
	for _, n := range []int64{math.MinInt64, math.MinInt32 - 1, math.MinInt32, -1, 0, 1, math.MaxInt32, math.MaxInt32 + 1, math.MaxInt64} {
		edges = append(edges, profile{0, uint64(n), ""}, profile{1, uint64(n), ""}, profile{2, 0, strconv.FormatInt(n, 10)})
	}
	for _, s := range []string{"", "+", "-", "-0", "+001", "0x10", "1_0", " 1", "١", "\xff", "9223372036854775808"} {
		edges = append(edges, profile{kind: 2, text: s})
	}
	edges = append(edges, profile{kind: 3}, profile{kind: 4}, profile{kind: 5})
	check.CompareSamples("godiff-sql-driver-int32", edges, func(r *rand.Rand, i int) profile {
		p := profile{kind: r.Intn(6), word: r.Uint64()}
		switch i % 3 {
		case 0:
			p.word = uint64(r.Uint32())
		case 1:
			p.word = uint64(int64(int32(r.Uint32())))
		}
		p.text = strconv.FormatInt(int64(p.word), 10)
		if i%4 == 0 {
			p.text += "x"
		}
		return p
	}, encode, actual, reference)
	if strconv.IntSize == 64 {
		fmt.Println("Int32.ConvertValue accepts decimal text 2147483648 and rejects int64(2147483648)")
	}
}

func encode(p profile) string {
	number := strconv.FormatInt(int64(p.word), 10)
	if p.kind == 1 {
		number = strconv.FormatUint(p.word, 10)
	}
	row := fmt.Appendf(nil, "%d %d %s", strconv.IntSize, p.kind, number)
	for i := range len(p.text) {
		row = strconv.AppendUint(append(row, ' '), uint64(p.text[i]), 10)
	}
	return string(row)
}

func actual(p profile) string {
	var input any
	switch p.kind {
	case 0:
		input = signed(p.word)
	case 1:
		input = unsigned(p.word)
	case 2:
		input = text(p.text)
	case 3:
		input = []byte(p.text)
	case 4:
		input = uintptr(p.word)
	}
	out, err := driver.Int32.ConvertValue(input)
	if err != nil {
		if out != nil {
			log.Fatalf("non-nil result with error: %v, %v", out, err)
		}
		return "error"
	}
	return strconv.FormatInt(out.(int64), 10)
}

func reference(p profile) string {
	switch p.kind {
	case 0:
		n := int64(p.word)
		if math.MinInt32 <= n && n <= math.MaxInt32 {
			return strconv.FormatInt(n, 10)
		}
	case 1:
		if p.word <= math.MaxInt32 {
			return strconv.FormatUint(p.word, 10)
		}
	case 2:
		n, err := strconv.ParseInt(p.text, 10, strconv.IntSize)
		if err == nil {
			return strconv.FormatInt(n, 10)
		}
	}
	return "error"
}
