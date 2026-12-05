package main

import (
	"bytes"
	"cmp"
	"fmt"
	"log"
	"math"
	"math/big"
	"math/rand"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type row struct {
	input string
	got   int
	want  int
}

type signed interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64
}

type unsigned interface {
	~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uintptr
}

func signedRow[T signed](x, y T) row {
	a, b := big.NewInt(int64(x)), big.NewInt(int64(y))
	return row{fmt.Sprintf("i %s %s", a, b), cmp.Compare(x, y), a.Cmp(b)}
}

func unsignedRow[T unsigned](x, y T) row {
	a, b := new(big.Int).SetUint64(uint64(x)), new(big.Int).SetUint64(uint64(y))
	return row{fmt.Sprintf("i %s %s", a, b), cmp.Compare(x, y), a.Cmp(b)}
}

// The sign/magnitude IEEE encoding is monotone for positive values. Reversing
// the negative range produces ascending unsigned keys. Zero and NaN each
// collapse to one key, with NaN below the smallest numeric key (-infinity).
func floatKey(bits, sign, infinity uint64) uint64 {
	magnitude := bits & (sign - 1)
	switch {
	case magnitude > infinity:
		return 0
	case magnitude == 0:
		return sign
	case bits&sign != 0:
		return sign - 1 - magnitude
	default:
		return sign + magnitude
	}
}

func keyOrder(x, y uint64) int {
	return new(big.Int).SetUint64(x).Cmp(new(big.Int).SetUint64(y))
}

func float32Row(x, y uint32) row {
	return row{
		fmt.Sprintf("f32 %d %d", x, y),
		cmp.Compare(math.Float32frombits(x), math.Float32frombits(y)),
		keyOrder(floatKey(uint64(x), 1<<31, 0x7f800000), floatKey(uint64(y), 1<<31, 0x7f800000)),
	}
}

func float64Row(x, y uint64) row {
	return row{
		fmt.Sprintf("f64 %d %d", x, y),
		cmp.Compare(math.Float64frombits(x), math.Float64frombits(y)),
		keyOrder(floatKey(x, 1<<63, 0x7ff0000000000000), floatKey(y, 1<<63, 0x7ff0000000000000)),
	}
}

type name string

func byteList(s string) string {
	if s == "" {
		return "-"
	}
	parts := make([]string, len(s))
	for i := range parts {
		parts[i] = strconv.Itoa(int(s[i]))
	}
	return strings.Join(parts, ",")
}

func stringRow(x, y string) row {
	return row{fmt.Sprintf("s %s %s", byteList(x), byteList(y)), cmp.Compare(name(x), name(y)), bytes.Compare([]byte(x), []byte(y))}
}

func integers(x, y uint64) []row {
	return []row{
		signedRow(int(x), int(y)), signedRow(int8(x), int8(y)), signedRow(int16(x), int16(y)),
		signedRow(int32(x), int32(y)), signedRow(int64(x), int64(y)),
		unsignedRow(uint(x), uint(y)), unsignedRow(uint8(x), uint8(y)), unsignedRow(uint16(x), uint16(y)),
		unsignedRow(uint32(x), uint32(y)), unsignedRow(x, y), unsignedRow(uintptr(x), uintptr(y)),
	}
}

func floatEdges(sign, inf uint64) []uint64 {
	var edges []uint64
	for _, mag := range []uint64{0, 1, inf/2 - 1, inf / 2, inf/2 + 1, inf - 1, inf, inf + 1, inf + (sign-inf)/2, sign - 1} {
		edges = append(edges, mag, sign|mag)
	}
	return edges
}

func boundaries() []row {
	var rows []row
	for _, width := range []int{8, 16, 32, 64} {
		for _, x := range check.WordBoundaries(width) {
			for _, y := range check.WordBoundaries(width) {
				rows = append(rows, integers(x, y)...)
			}
		}
	}
	for x := range 256 {
		for y := range 256 {
			rows = append(rows, signedRow(int8(x), int8(y)), unsignedRow(uint8(x), uint8(y)))
		}
	}
	for _, x := range floatEdges(1<<31, 0x7f800000) {
		for _, y := range floatEdges(1<<31, 0x7f800000) {
			rows = append(rows, float32Row(uint32(x), uint32(y)))
		}
	}
	for _, x := range floatEdges(1<<63, 0x7ff0000000000000) {
		for _, y := range floatEdges(1<<63, 0x7ff0000000000000) {
			rows = append(rows, float64Row(x, y))
		}
	}
	text := []string{"", "\x00", "\x00\x00", "a", "ab", "b", "é", "😀", "\x7f", "\x80", "\xff", "\xff\x00"}
	for _, x := range text {
		for _, y := range text {
			rows = append(rows, stringRow(x, y))
		}
	}
	return rows
}

func randomText(rng *rand.Rand) string {
	b := make([]byte, rng.Intn(32))
	rng.Read(b)
	return string(b)
}

func sample(rng *rand.Rand, i int) []row {
	x, y := rng.Uint64(), rng.Uint64()
	a, b := randomText(rng), randomText(rng)
	switch i % 4 {
	case 0:
		y = x
		b = a
	case 1:
		b = a + b
	case 2:
		b = a[:len(a)/2] + b
	}
	rows := integers(x, y)
	return append(rows, float32Row(uint32(x), uint32(y)), float64Row(x, y), stringRow(a, b))
}

func compareRows(label string, rows []row) {
	var input bytes.Buffer
	for _, c := range rows {
		fmt.Fprintln(&input, c.input)
	}
	for i, result := range check.LeanRows("godiff-cmp-compare", len(rows), &input) {
		c := rows[i]
		if c.got != c.want || result != strconv.Itoa(c.want) {
			log.Fatalf("%s row %d (%s): Go=%d Lean=%q want=%d", label, i, c.input, c.got, result, c.want)
		}
	}
	fmt.Printf("cmp.Compare %s: %d calls agree\n", label, len(rows))
}

func main() {
	compareRows("boundaries", boundaries())
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		rows := make([]row, 0, 20_000*14)
		for i := range 20_000 {
			rows = append(rows, sample(rng, i)...)
		}
		compareRows(fmt.Sprintf("seed=%d", seed), rows)
	}
}
