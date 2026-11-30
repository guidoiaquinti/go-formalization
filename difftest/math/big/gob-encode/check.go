package main

import (
	"bufio"
	"encoding/binary"
	"encoding/gob"
	"encoding/hex"
	"fmt"
	"log"
	"math/big"
	"math/rand"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Flags, Form, Mode, Accuracy, Precision   int
	Negative                                 bool
	Exponent                                 int32
	Int, Numerator, Denominator, Significand string
	Want                                     string
}

func number(s string) *big.Int {
	n, ok := new(big.Int).SetString(s, 10)
	if !ok {
		log.Fatal(s)
	}
	return n
}

func magnitude(n *big.Int) []byte {
	if n.Sign() == 0 {
		return nil
	}
	s := new(big.Int).Abs(n).Text(16)
	if len(s)%2 != 0 {
		s = "0" + s
	}
	bytes, err := hex.DecodeString(s)
	must(err)
	return bytes
}

func oracle(c fixture) string {
	wordBytes := strconv.IntSize / 8
	n := number(c.Int)
	first := append([]byte{2}, magnitude(n)...)
	if n.Sign() < 0 {
		first[0] = 3
	}
	if c.Flags&1 != 0 {
		first = nil
	}
	r := new(big.Rat).SetFrac(number(c.Numerator), number(c.Denominator))
	den := magnitude(r.Denom())
	if c.Flags&8 != 0 {
		den = nil
	}
	numer := magnitude(r.Num())
	second := []byte{2}
	if r.Sign() < 0 {
		second[0] = 3
	}
	second = binary.BigEndian.AppendUint32(second, uint32(len(numer)))
	second = append(second, numer...)
	second = append(second, den...)
	if c.Flags&2 != 0 {
		second = nil
	}
	flag := byte(c.Mode*32 + (c.Accuracy+1)*8 + c.Form*2)
	if c.Negative {
		flag++
	}
	third := binary.BigEndian.AppendUint32([]byte{1, flag}, uint32(c.Precision))
	if c.Form == 1 {
		s := number(c.Significand)
		nWords := (s.BitLen() + strconv.IntSize - 1) / strconv.IntSize
		s.Lsh(s, uint(nWords*strconv.IntSize-s.BitLen()))
		third = binary.BigEndian.AppendUint32(third, uint32(c.Exponent))
		word := magnitude(s)
		if len(word) != nWords*wordBytes {
			log.Fatal("oracle did not normalize mantissa")
		}
		third = append(third, word...)
	}
	if c.Flags&4 != 0 {
		third = nil
	}
	wire := func(b []byte) string {
		if b == nil {
			return "nil"
		}
		return hex.EncodeToString(b)
	}
	return strings.Join([]string{wire(first), wire(second), wire(third)}, "|")
}

func main() {
	f, err := os.CreateTemp("", "golean-big-gob-*")
	must(err)
	defer os.Remove(f.Name())
	w := bufio.NewWriter(f)
	enc := gob.NewEncoder(w)
	compare := func(label string, rows []fixture) {
		var input strings.Builder
		for i := range rows {
			c := &rows[i]
			c.Want = oracle(*c)
			sign := 0
			if c.Negative {
				sign = 1
			}
			fmt.Fprintln(&input, strconv.IntSize/8, c.Flags, c.Int, c.Numerator, c.Denominator, c.Form, sign, c.Mode, c.Accuracy,
				c.Precision, c.Exponent, c.Significand)
			must(enc.Encode(c))
		}
		for i, got := range check.LeanRows("godiff-math-big-gob-encode", len(rows), strings.NewReader(input.String())) {
			if got != rows[i].Want {
				log.Fatalf("%s row %+v gave %q", label, rows[i], got)
			}
		}
		fmt.Printf("%s: %d gob encoding rows\n", label, len(rows))
	}
	var fixed []fixture
	for flags := range 16 {
		for form := range 3 {
			for mode := range 6 {
				for accuracy := -1; accuracy <= 1; accuracy++ {
					for _, m := range []string{"1", "256", "18446744073709551617"} {
						n := "-" + m
						if flags&8 != 0 {
							n = "0"
						}
						fixed = append(fixed, fixture{flags, form, mode, accuracy, 130, flags%2 == 0, -19, "-" + m, n, "3", m, ""})
					}
				}
			}
		}
	}
	compare("fixed", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		r := rand.New(rand.NewSource(seed))
		for block := range 4 {
			rows := make([]fixture, 5000)
			for i := range rows {
				m := new(big.Int).SetUint64(r.Uint64() | 1)
				m.Lsh(m, uint(r.Intn(130)))
				m.Or(m, big.NewInt(1))
				n := big.NewInt(int64(r.Uint64()))
				n.Lsh(n, uint(r.Intn(60)))
				flags := r.Intn(16)
				rNum := n.String()
				if flags&8 != 0 {
					rNum = "0"
				}
				rows[i] = fixture{flags, r.Intn(3), r.Intn(6), r.Intn(3) - 1, m.BitLen() + r.Intn(15),
					r.Intn(2) == 0, int32(r.Uint32()), n.String(), rNum, strconv.FormatInt(1+r.Int63n(1<<32), 10), m.String(), ""}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(w.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_BIG_GOB", f.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanGobEncode", "difftest/math/big/gob-encode/testdata/gob_test.go"))
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
