package main

import (
	"bufio"
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"os"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type row struct {
	Rune                      int32
	Casing                    int8
	Insensitive, Delimiter    bool
	Name, Field, Prefix, Want string
}

func main() {
	f, err := os.CreateTemp("", "go-lean-jsonv2-fold-*.gob")
	must(err)
	defer os.Remove(f.Name())
	writer := bufio.NewWriter(f)
	enc := gob.NewEncoder(writer)
	bit := func(b bool) int {
		if b {
			return 1
		}
		return 0
	}
	compare := func(label string, rows []row) {
		var wire bytes.Buffer
		for _, r := range rows {
			fmt.Fprint(&wire, r.Rune, " ", r.Casing, " ", bit(r.Insensitive), " ", bit(r.Delimiter))
			for _, s := range []string{r.Name, r.Field, r.Prefix} {
				fmt.Fprint(&wire, " -2")
				for _, b := range []byte(s) {
					fmt.Fprint(&wire, " ", b)
				}
			}
			fmt.Fprintln(&wire)
		}
		for i, got := range check.LeanRows("godiff-jsonv2-name-fold", len(rows), &wire) {
			rows[i].Want = got
			must(enc.Encode(rows[i]))
		}
		fmt.Printf("%s: %d JSON name-fold cases\n", label, len(rows))
	}
	var fixed []row
	for _, r := range []rune{-1, 0, 'a', 'z', 'A', 'k', 'K', 'ſ', 'Σ', 'σ', 'ς', 'İ', 'ß', 'ẞ', '\ufffd', 0xd800, 0x10ffff, 0x110000} {
		for _, pair := range [][2]string{{"a_B-c", "ABC"}, {"Σ", "ς"}, {"ſK", "sK"}, {"\x00\xff", "\x00\ufffd"}, {"x-y", "X_y"}} {
			for casing := range int8(3) {
				for _, insensitive := range []bool{false, true} {
					for _, delimiter := range []bool{false, true} {
						fixed = append(fixed, row{Rune: r, Casing: casing, Insensitive: insensitive, Delimiter: delimiter, Name: pair[0], Field: pair[1], Prefix: "\x00x_"})
					}
				}
			}
		}
	}
	compare("boundaries", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		opaque := func() string { b := make([]byte, rng.Intn(28)); rng.Read(b); return string(b) }
		for block := range 4 {
			rows := make([]row, 5000)
			for i := range rows {
				a, b := opaque(), opaque()
				switch i % 5 {
				case 0:
					a, b = a+"a_B", a+"Ab"
				case 1:
					a, b = a+"K", a+"k"
				case 2:
					b = a
				case 3:
					b = strings.ToUpper(a)
				}
				value := int32(rng.Uint32())
				if i%2 == 0 {
					value = int32(rng.Intn(0x110000))
				}
				rows[i] = row{Rune: value, Casing: int8(rng.Intn(3)), Insensitive: rng.Intn(2) == 1, Delimiter: rng.Intn(2) == 1, Name: a, Field: b, Prefix: opaque()}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(writer.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_JSONV2_NAME_FOLD", f.Name()))
	must(os.Unsetenv("GOLEAN_JSONV2_NAME_FOLD_COUNT"))
	must(check.TestInPackage("encoding/json/v2", "TestGoLeanNameFold", "difftest/encoding/json/v2/name-fold/testdata/fold_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
