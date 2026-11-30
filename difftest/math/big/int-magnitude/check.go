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
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Words               []uint64
	Raw                 []byte
	Count               int
	Negative, NilBuffer bool
	Want                string
}

func oracle(c fixture) string {
	k := len(c.Words)
	for k > 0 && c.Words[k-1] == 0 {
		k--
	}
	normalized := make([]string, k)
	value := new(big.Int)
	for j := k - 1; j >= 0; j-- {
		word := c.Words[j]
		value.Lsh(value, strconv.IntSize)
		value.Add(value, new(big.Int).SetUint64(word))
		normalized[j] = strconv.FormatUint(word, 10)
	}
	encoded := ""
	if value.Sign() != 0 {
		encoded = value.Text(16)
		if len(encoded)%2 != 0 {
			encoded = "0" + encoded
		}
	}
	parsed := new(big.Int)
	if len(c.Raw) != 0 {
		if _, ok := parsed.SetString(hex.EncodeToString(c.Raw), 16); !ok {
			log.Fatal("invalid encoded fixture")
		}
	}
	hexLen := c.Count * 2
	lengthFits := len(encoded) <= hexLen
	filled := encoded
	if lengthFits {
		filled = strings.Repeat("0", hexLen-len(encoded)) + encoded
	} else {
		filled = encoded[len(encoded)-hexLen:]
	}
	return fmt.Sprintf("%s|%s|%s|%s|%t:%s", strings.Join(normalized, ","), value, parsed, encoded, lengthFits, filled)
}

func main() {
	f, err := os.CreateTemp("", "golean-int-magnitude-*")
	must(err)
	defer os.Remove(f.Name())
	w := bufio.NewWriter(f)
	enc := gob.NewEncoder(w)
	compare := func(label string, rows []fixture) {
		var input strings.Builder
		for i := range rows {
			c := &rows[i]
			c.Want = oracle(*c)
			fmt.Fprint(&input, strconv.IntSize, " ", c.Count, " ", len(c.Words))
			for _, word := range c.Words {
				fmt.Fprint(&input, " ", word)
			}
			for _, b := range c.Raw {
				fmt.Fprint(&input, " ", b)
			}
			input.WriteByte('\n')
			must(enc.Encode(c))
		}
		for i, got := range check.LeanRows("godiff-math-big-int-magnitude", len(rows), strings.NewReader(input.String())) {
			if got != rows[i].Want {
				log.Fatalf("%s row %+v gave %q", label, rows[i], got)
			}
		}
		fmt.Printf("%s: %d integer magnitude rows\n", label, len(rows))
	}
	var fixed []fixture
	wordMax := uint64(^uint(0))
	for _, words := range [][]uint64{nil, {}, {0}, {0, 0}, {1, 0}, {256}, {wordMax}, {1, 0, wordMax, 0}} {
		for _, raw := range [][]byte{nil, {}, {0}, {0, 255}, {255, 0}, {0, 1, 0}} {
			for _, count := range []int{0, 1, 2, 7, 8, 9, 21, 33} {
				for _, negative := range []bool{false, true} {
					fixed = append(fixed, fixture{words, raw, count, negative, count == 0 && negative, ""})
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
				words := make([]uint64, r.Intn(7))
				for j := range words {
					if r.Intn(4) != 0 {
						words[j] = r.Uint64() & wordMax
					}
				}
				data := make([]byte, r.Intn(38))
				r.Read(data)
				count := r.Intn(55)
				rows[i] = fixture{words, data, count, r.Intn(2) == 0, count == 0 && i%2 == 0, ""}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(w.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_INT_MAGNITUDE", f.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanIntMagnitude", "difftest/math/big/int-magnitude/testdata/magnitude_test.go"))
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
