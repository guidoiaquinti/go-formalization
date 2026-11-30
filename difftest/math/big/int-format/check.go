package main

import (
	"bufio"
	"encoding/gob"
	"encoding/hex"
	"fmt"
	"log"
	"math/big"
	"math/rand"
	"os"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Value                                  string
	Nil                                    bool
	Verb                                   rune
	Flags, Width, Precision, Count, Writer int
	Raw                                    []byte
	Want                                   string
}

func oracle(c fixture) string {
	radix := map[rune]int{'b': 2, 'o': 8, 'O': 8, 's': 10, 'd': 10, 'v': 10, 'x': 16, 'X': 16}[c.Verb]
	flag := func(bit uint) bool { return c.Flags&(1<<bit) != 0 }
	text := "<nil>"
	if !c.Nil {
		text = c.Value
	}
	out := text
	if radix == 0 {
		out = fmt.Sprintf("%%!%c(big.Int=%s)", c.Verb, text)
	} else if !c.Nil {
		number, ok := new(big.Int).SetString(c.Value, 10)
		if !ok {
			log.Fatal(c.Value)
		}
		switch {
		case number.Sign() == 0 && c.Precision == 0:
			out = ""
		default:
			negative := number.Sign() < 0
			digits := number.Abs(number).Text(radix)
			if c.Verb == 'X' {
				digits = strings.ToUpper(digits)
			}
			sign := ""
			switch {
			case negative:
				sign = "-"
			case flag(0):
				sign = "+"
			case flag(1):
				sign = " "
			}
			qualifier := ""
			if flag(2) {
				qualifier = map[rune]string{'b': "0b", 'o': "0", 'x': "0x", 'X': "0X"}[c.Verb]
			}
			if c.Verb == 'O' {
				qualifier = "0o"
			}
			core := sign + qualifier + strings.Repeat("0", max(0, c.Precision-len(digits))) + digits
			needed := max(0, c.Width-len(core))
			if flag(3) {
				out = core + strings.Repeat(" ", needed)
			} else if flag(4) && c.Precision < 0 {
				out = sign + qualifier + strings.Repeat("0", needed) + digits
			} else {
				out = strings.Repeat(" ", needed) + core
			}
		}
	}
	return hex.EncodeToString([]byte(out)) + "|" + hex.EncodeToString([]byte(strings.Repeat(string(c.Raw), max(0, c.Count))))
}

func main() {
	f, err := os.CreateTemp("", "golean-int-format-*")
	must(err)
	defer os.Remove(f.Name())
	w := bufio.NewWriter(f)
	enc := gob.NewEncoder(w)
	compare := func(label string, rows []fixture) {
		var input strings.Builder
		for i := range rows {
			c := &rows[i]
			c.Want = oracle(*c)
			nilValue := 0
			if c.Nil {
				nilValue = 1
			}
			fmt.Fprint(&input, c.Value, " ", nilValue, " ", c.Verb, " ", c.Flags, " ", c.Width, " ", c.Precision, " ", c.Count)
			for _, b := range c.Raw {
				fmt.Fprint(&input, " ", b)
			}
			input.WriteByte('\n')
			must(enc.Encode(c))
		}
		for i, got := range check.LeanRows("godiff-math-big-int-format", len(rows), strings.NewReader(input.String())) {
			if got != rows[i].Want {
				log.Fatalf("%s row %+v gave %q", label, rows[i], got)
			}
		}
		fmt.Printf("%s: %d Format rows\n", label, len(rows))
	}
	verbs := []rune("boOdsvxXqé")
	var fixed []fixture
	for _, v := range verbs {
		for flags := range 32 {
			for _, number := range []string{"0", "-16", "61", "18446744073709551617"} {
				for _, p := range []int{-1, 0, 1, 35} {
					fixed = append(fixed, fixture{number, flags%11 == 0, v, flags, []int{-1, 0, 9, 41}[flags%4], p,
						flags%5 - 1, flags % 4, []byte{255, 0}[:flags%3], ""})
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
				n := big.NewInt(int64(r.Uint64()))
				n.Lsh(n, uint(r.Intn(220)))
				raw := make([]byte, r.Intn(5))
				r.Read(raw)
				rows[i] = fixture{n.String(), i%11 == 0, verbs[r.Intn(len(verbs))], r.Intn(32), r.Intn(88) - 1,
					r.Intn(80) - 1, r.Intn(11) - 2, r.Intn(4), raw, ""}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(w.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_BIG_INT_FORMAT", f.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanIntFormat", "difftest/math/big/int-format/testdata/format_test.go"))
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
