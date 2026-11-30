package main

import (
	"bufio"
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"os"
	"strconv"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Bytes           []byte
	Allocated       bool
	Suffix          byte
	Flags, Incoming uint
	Want            string
}

func main() {
	file, err := os.CreateTemp("", "go-lean-jsonwire-lexical-*.gob")
	must(err)
	defer os.Remove(file.Name())
	writer := bufio.NewWriter(file)
	enc := gob.NewEncoder(writer)
	compare := func(label string, rows []fixture) {
		var input bytes.Buffer
		for _, c := range rows {
			fmt.Fprint(&input, strconv.IntSize, " ", c.Suffix, " ", c.Flags, " ", c.Incoming)
			for _, b := range c.Bytes {
				fmt.Fprint(&input, " ", b)
			}
			fmt.Fprintln(&input)
		}
		for i, got := range check.LeanRows("godiff-jsonwire-lexical", len(rows), &input) {
			rows[i].Want = got
			must(enc.Encode(rows[i]))
		}
		fmt.Printf("%s: %d jsonwire lexical cases\n", label, len(rows))
	}
	var fixed []fixture
	for i := range 256 {
		b := byte(i)
		for _, payload := range [][]byte{{b}, {b, b}, {'"', b, '"'}, {b, ' ', '\n'}, {'\t', b}} {
			fixed = append(fixed, fixture{Bytes: payload, Allocated: true, Suffix: b, Flags: uint(i), Incoming: ^uint(i)})
		}
	}
	for _, s := range []string{"", "nul", "null", "nullx", "fals", "false", "falsex", "tru", "true", "truex", "True", "a\u2028", "a\u2029", "�", "é", "\xff"} {
		fixed = append(fixed, fixture{Bytes: []byte(s), Flags: 3, Suffix: 'x'})
	}
	compare("boundaries", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for block := range 4 {
			rows := make([]fixture, 5000)
			for i := range rows {
				b := make([]byte, rng.Intn(20))
				rng.Read(b)
				switch i % 7 {
				case 0:
					b = append([]byte("null"), b...)
				case 1:
					b = append([]byte("false"), b...)
				case 2:
					b = append([]byte("true"), b...)
				case 3:
					b = append(append([]byte{'"'}, b...), '"')
				case 4:
					b = append([]byte(" \r\t"), b...)
				case 5:
					b = append(b, '\n', ' ')
				}
				rows[i] = fixture{Bytes: b, Allocated: i%2 == 0, Suffix: byte(rng.Intn(256)), Flags: uint(rng.Uint64()), Incoming: uint(rng.Uint64())}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(writer.Flush())
	must(file.Close())
	must(os.Setenv("GOLEAN_JSONWIRE_LEXICAL", file.Name()))
	must(check.TestInPackage("encoding/json/internal/jsonwire", "TestGoLeanJSONWireLexical", "difftest/encoding/json/internal/jsonwire/lexical/testdata/lexical_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
