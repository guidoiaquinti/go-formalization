package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math"
	"math/big"
	"math/rand"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	U, D, H, L, M64                           uint64
	M32                                       uint32
	Shift, Delta, E32, E64, Skew, E, P, LP, S int
	Want                                      string
}

type normalized struct {
	high, low uint64
	log       int
}

var base64 = new(big.Int).Lsh(big.NewInt(1), 64)
var base128 = new(big.Int).Lsh(big.NewInt(1), 128)

func power(exp int) normalized {
	magnitude := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(max(exp, -exp))), nil)
	n, d := new(big.Int).Set(magnitude), big.NewInt(1)
	if exp < 0 {
		n, d = d, n
	}
	floor := n.BitLen() - d.BitLen()
	if floor >= 0 {
		if n.Cmp(new(big.Int).Lsh(new(big.Int).Set(d), uint(floor))) < 0 {
			floor--
		}
	} else if new(big.Int).Lsh(new(big.Int).Set(n), uint(-floor)).Cmp(d) < 0 {
		floor--
	}
	if shift := 127 - floor; shift >= 0 {
		n.Lsh(n, uint(shift))
	} else {
		d.Lsh(d, uint(-shift))
	}
	var mantissa, rem big.Int
	mantissa.QuoRem(n, d, &rem)
	if rem.Sign() != 0 {
		mantissa.Add(&mantissa, big.NewInt(1))
	}
	var hi, lo big.Int
	hi.QuoRem(&mantissa, base64, &lo)
	if lo.Sign() != 0 {
		hi.Add(&hi, big.NewInt(1))
	}
	return normalized{hi.Uint64(), -lo.Uint64(), floor}
}

func skew(e int) int {
	if e >= 2 {
		return len(new(big.Int).Lsh(big.NewInt(3), uint(e-2)).Text(10)) - 1
	}
	den := new(big.Int).Lsh(big.NewInt(1), uint(2-e))
	ceil := den.Add(den, big.NewInt(2)).Quo(den, big.NewInt(3))
	digits := ceil.Text(10)
	floor := len(digits) - 1
	if digits != "1"+strings.Repeat("0", floor) {
		floor++
	}
	return -floor
}

func scaled(x, h, l uint64, s int) uint64 {
	a := new(big.Int).Mul(new(big.Int).SetUint64(x), new(big.Int).SetUint64(h))
	b := new(big.Int).Mul(new(big.Int).SetUint64(x), new(big.Int).SetUint64(l))
	b.Quo(b, base64)
	var high big.Int
	high.Quo(a, base64)
	unit := new(big.Int).Lsh(big.NewInt(1), uint(s&63))
	var shifted, discarded big.Int
	shifted.QuoRem(&high, unit, &discarded)
	if discarded.Sign() != 0 {
		return shifted.Uint64() | 1
	}
	a.Sub(a, b).Mod(a, base128)
	var residue big.Int
	high.QuoRem(a, base64, &residue)
	shifted.Quo(&high, unit)
	sticky := uint64(0)
	if residue.Cmp(big.NewInt(1)) > 0 {
		sticky = 1
	}
	return shifted.Uint64() | sticky
}

func packed64(m uint64, e int) (uint64, bool) {
	significand := m & 0x1fffffffffffff
	if significand < 1<<52 {
		return m, false
	}
	v := math.Ldexp(float64(significand), e)
	if m>>63 != 0 {
		v = -v
	}
	return math.Float64bits(v), math.IsInf(v, 0)
}

func packed32(m uint32, e int) (uint32, bool) {
	significand := m & 0xffffff
	if significand < 1<<23 {
		return m, false
	}
	v := float32(math.Ldexp(float64(significand), e))
	if m>>31 != 0 {
		v = -v
	}
	return math.Float32bits(v), math.IsInf(float64(v), 0)
}

func expected(r fixture, powers map[int]normalized, footprint map[int]int) string {
	floor, remainder := r.U/4, r.U%4
	rounded := func(up bool) uint64 {
		if up {
			return (floor + 1) % (1 << 62)
		}
		return floor
	}
	division := "panic"
	if r.D != 0 {
		q, rem := r.U/r.D, r.U%r.D
		if r.U%2 != 0 || rem != 0 {
			q |= 1
		}
		division = strconv.FormatUint(q, 10)
	}
	shift := "panic"
	if r.Shift >= 0 {
		var n, quot, rem big.Int
		n.SetUint64(r.U)
		den := new(big.Int).Lsh(big.NewInt(1), uint(r.Shift))
		quot.QuoRem(&n, den, &rem)
		value := quot.Uint64()
		if r.U%2 != 0 || rem.Sign() != 0 {
			value |= 1
		}
		shift = strconv.FormatUint(value, 10)
	}
	b32, err32 := packed32(r.M32, r.E32)
	b64, err64 := packed64(r.M64, r.E64)
	pre := "panic"
	if p, ok := powers[r.P]; ok {
		pre = fmt.Sprintf("%d,%d,%d", p.high, p.low, -(r.E + r.LP + 3))
	}
	return fmt.Sprintf("%d|%d|%d|%d|%d|%d|%d|%s|%s|%d|%d,%t|%d,%t|%s|%d",
		floor, rounded(remainder == 3), rounded(remainder > 2 || remainder == 2 && floor%2 == 1), rounded(remainder >= 2),
		rounded(remainder != 0), r.U+uint64(r.Delta), r.U*4-2, division, shift, footprint[r.Skew],
		b32, err32, b64, err64, pre, scaled(r.U, r.H, r.L, r.S))
}

func makeRow(u uint64, i int, powers map[int]normalized) fixture {
	p := i%700 - 350
	pre := powers[p]
	max32 := uint32(i) & 0x7fffff
	max64 := u & ((1 << 52) - 1)
	if i%2 != 0 {
		max32 |= 1 << 23
		max64 |= 1 << 52
	}
	if i%3 != 0 {
		max32 |= 1 << 31
		max64 |= 1 << 63
	}
	return fixture{U: u, D: uint64(i % 14), H: pre.high, L: pre.low, M64: max64, M32: max32, Shift: i%72 - 2, Delta: i%141 - 70,
		E32: i%259 - 149, E64: i%2052 - 1074, Skew: i%2561 - 1280, E: i%2401 - 1200, P: p, LP: pre.log, S: i%131 - 4}
}

func main() {
	powers := make(map[int]normalized)
	for p := -348; p <= 347; p++ {
		powers[p] = power(p)
	}
	footprint := make(map[int]int)
	for i := -1280; i <= 1280; i++ {
		footprint[i] = skew(i)
	}
	var rows []fixture
	for i := range 65536 {
		rows = append(rows, makeRow(uint64(i), i, powers))
	}
	for _, u := range []uint64{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 1 << 63, 1<<63 - 1, ^uint64(0), ^uint64(1), ^uint64(2), ^uint64(3)} {
		for i := range 132 {
			rows = append(rows, makeRow(u, i, powers))
		}
	}
	for _, e := range []int{-1074, -1073, -1, 0, 970, 971, 972, 973} {
		for _, v := range []uint64{0, 1, (1 << 52) - 1, 1 << 52, (1 << 53) - 1} {
			for _, sign := range []uint64{0, 1 << 63} {
				row := makeRow(v, 0, powers)
				row.E64, row.M64 = e, v|sign
				rows = append(rows, row)
			}
		}
	}
	for _, e := range []int{-149, -148, -1, 0, 103, 104, 105, 106} {
		for _, v := range []uint32{0, 1, (1 << 23) - 1, 1 << 23, (1 << 24) - 1} {
			for _, sign := range []uint32{0, 1 << 31} {
				row := makeRow(uint64(v), 0, powers)
				row.E32, row.M32 = e, v|sign
				rows = append(rows, row)
			}
		}
	}
	boundaries := len(rows)
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for i := range 20_000 {
			row := makeRow(random.Uint64(), random.Intn(25000), powers)
			if i%3 == 0 {
				row.H, row.L = random.Uint64(), random.Uint64()
			}
			if i%7 == 0 {
				row.D = random.Uint64()
			}
			if i%11 == 0 {
				row.LP = random.Intn(3000) - 1500
			}
			rows = append(rows, row)
		}
	}
	var input bytes.Buffer
	for _, r := range rows {
		fmt.Fprintf(&input, "%d %d %d %d %d %d %d %d %d %d %d %d %d %d %d\n", r.U, r.D, r.Shift, r.Delta, r.M32, r.E32, r.M64, r.E64,
			r.Skew, r.E, r.P, r.LP, r.H, r.L, r.S)
	}
	file, err := os.CreateTemp("", "golean-strconv-scale-helpers")
	must(err)
	defer os.Remove(file.Name())
	defer file.Close()
	enc := gob.NewEncoder(file)
	for i, lean := range check.LeanRows("godiff-internal-strconv-scale-helpers", len(rows), &input) {
		row := rows[i]
		row.Want = expected(row, powers, footprint)
		if lean != row.Want {
			log.Fatalf("row %d %+v: Lean %q", i, row, lean)
		}
		must(enc.Encode(row))
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_STRCONV_SCALE_HELPERS", file.Name()))
	must(check.TestInPackage("internal/strconv", "TestGoLeanScaleHelpers",
		"difftest/internal/strconv/scale-helpers/testdata/export_test.go",
		"difftest/internal/strconv/scale-helpers/testdata/scale_helpers_test.go"))
	fmt.Printf("%d scaling primitive cases agree, including %d boundaries and seeds 17, 2718, 65537\n", len(rows), boundaries)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
