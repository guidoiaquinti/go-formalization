package main

import (
	"database/sql/driver"
	"fmt"
	"log"
	"math"
	"strings"
	"time"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type decimal struct{}

func (decimal) Decompose(buf []byte) (byte, bool, []byte, int32) {
	panic("classification must not call Decompose")
}

type namedBytes []byte
type namedBool bool
type namedFloat float64
type namedInt int64
type namedString string
type namedTime time.Time

type valuer struct{}

func (valuer) Value() (driver.Value, error) {
	panic("classification must not call Value")
}

func main() {
	categories := [][]any{
		{nil},
		{[]byte(nil), []byte{}, []byte{0, 255}, []uint8{1}},
		{false, true},
		{0.0, math.NaN(), math.Inf(-1), math.Inf(1)},
		{int64(0), int64(math.MinInt64), int64(math.MaxInt64)},
		{"", "a", "\x00\xff"},
		{time.Time{}, time.Unix(-1, 777)},
		{decimal{}, (*decimal)(nil), &decimal{}},
		{namedBytes(nil), namedBool(false), namedFloat(0), namedInt(0), namedString(""), namedTime{},
			int(0), int8(0), int16(0), int32(0), uint(0), uint8(0), uint16(0), uint32(0),
			uint64(0), uintptr(0), float32(0), complex64(0), complex128(0), (*int64)(nil),
			(*time.Time)(nil), []rune(nil), [1]byte{}, map[string]string(nil), (chan int)(nil),
			(func())(nil), struct{}{}, valuer{}, (*valuer)(nil)},
	}
	var input strings.Builder
	var expected []string
	for code, values := range categories {
		want := code < 8
		for _, value := range values {
			a, b := driver.IsValue(value), driver.IsScanValue(value)
			if a != want || b != want {
				log.Fatalf("%T: IsValue=%t IsScanValue=%t, want %t", value, a, b, want)
			}
			fmt.Fprintln(&input, code)
			expected = append(expected, fmt.Sprintf("%t %t", a, b))
		}
	}
	for i, got := range check.LeanRows("godiff-sql-driver-isvalue", len(expected), strings.NewReader(input.String())) {
		if got != expected[i] {
			log.Fatalf("row %d: Lean %q, want %q", i, got, expected[i])
		}
	}
	fmt.Printf("Go and Lean agreed on %d dynamic-type profiles\n", len(expected))
}
