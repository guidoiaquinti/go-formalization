package main

import (
	"bufio"
	"encoding/gob"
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
	Exponent, Precision, Spare int
	Marker                     byte
	Digits, Prefix, Want       string
}

func wire(s string) string {
	cells := make([]string, len(s))
	for i := range len(s) {
		cells[i] = strconv.Itoa(int(s[i]))
	}
	return strings.Join(cells, ",")
}

// scaledInteger returns the decimal text of floor(m * 10^scale).
func scaledInteger(m *big.Int, scale int) string {
	power := max(scale, -scale)
	factor := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(power)), nil)
	work := new(big.Int)
	if scale >= 0 {
		work.Mul(m, factor)
	} else {
		work.Quo(m, factor)
	}
	return work.String()
}

func insertPoint(text string, places int) string {
	if places <= 0 {
		return text
	}
	if len(text) <= places {
		text = strings.Repeat("0", places+1-len(text)) + text
	}
	i := len(text) - places
	return text[:i] + "." + text[i:]
}

func oracle(c fixture) string {
	m := new(big.Int)
	e := 0
	if c.Digits != "" {
		if _, ok := m.SetString(c.Digits, 10); !ok {
			log.Fatal("invalid decimal fixture")
		}
		e = c.Exponent - 1
	}
	p := max(c.Precision, 0)
	science := insertPoint(scaledInteger(m, p+1-len(c.Digits)), p)
	fixed := insertPoint(scaledInteger(m, c.Exponent+p-len(c.Digits)), p)
	if c.Digits == "" && c.Exponent > 1 {
		fixed = strings.Repeat("0", c.Exponent-1) + fixed
	}
	return wire(c.Prefix+fmt.Sprintf("%s%c%+03d", science, c.Marker, e)) + "|" + wire(c.Prefix+fixed)
}

func main() {
	f, err := os.CreateTemp("", "golean-float-fmt-decimal-*")
	must(err)
	defer os.Remove(f.Name())
	w := bufio.NewWriter(f)
	enc := gob.NewEncoder(w)
	compare := func(label string, rows []fixture) {
		var input strings.Builder
		for i := range rows {
			c := &rows[i]
			c.Want = oracle(*c)
			must(enc.Encode(c))
			fmt.Fprint(&input, c.Exponent, " ", c.Precision, " ", c.Marker, " ", len(c.Prefix))
			for _, text := range []string{c.Prefix, c.Digits} {
				for j := range len(text) {
					fmt.Fprint(&input, " ", text[j])
				}
			}
			input.WriteByte('\n')
		}
		for i, got := range check.LeanRows("godiff-math-big-float-fmt-decimal", len(rows), strings.NewReader(input.String())) {
			if got != rows[i].Want {
				log.Fatalf("%s row %+v: Lean gave %q", label, rows[i], got)
			}
		}
		fmt.Printf("%s: %d decimal formatting rows\n", label, len(rows))
	}
	var fixed []fixture
	for _, digits := range []string{"", "1", "5", "9", "15005", "10000000000000000000000000000009"} {
		for _, e := range []int{-128, -100, -99, -9, -1, 0, 1, 2, 9, 10, 11, 99, 100, 101, 128} {
			for _, precision := range []int{-2, -1, 0, 1, 2, 8, 31, 32, 33} {
				for i, marker := range []byte{'e', 'E'} {
					for j, prefix := range []string{"", "-", "\x00\xff|"} {
						spare := []int{0, 8, 170}[(i+j)%3]
						fixed = append(fixed, fixture{e, precision, spare, marker, digits, prefix, ""})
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
				raw := make([]byte, r.Intn(33))
				for j := range raw {
					lo := 0
					if j == 0 || j == len(raw)-1 {
						lo = 1
					}
					raw[j] = byte('0' + lo + r.Intn(10-lo))
				}
				prefix := make([]byte, r.Intn(9))
				_, err := r.Read(prefix)
				must(err)
				rows[i] = fixture{r.Intn(257) - 128, r.Intn(36) - 2, []int{0, 8, 170}[r.Intn(3)], "eE"[r.Intn(2)], string(raw), string(prefix), ""}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(w.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_FLOAT_FMT_DECIMAL", f.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanFloatFmtDecimal", "difftest/math/big/float-fmt-decimal/testdata/fmt_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
