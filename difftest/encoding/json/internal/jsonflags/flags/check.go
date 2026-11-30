package main

import (
	"bufio"
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Presence, Values, SourcePresence, SourceValues, Mask uint64
	Want                                                 string
}

func boundaries() []fixture {
	var rows []fixture
	words := []uint64{0, 1, 2, 4, 6, 1 << 42, 1 << 63, ^uint64(0)}
	for _, p := range words {
		for _, v := range words {
			for _, sp := range words {
				for _, sv := range words {
					for _, m := range words {
						rows = append(rows, fixture{p, v, sp, sv, m, ""})
					}
				}
			}
		}
	}
	return rows
}

func main() {
	file, err := os.CreateTemp("", "golean-json-flags-*.gob")
	must(err)
	defer os.Remove(file.Name())
	writer := bufio.NewWriter(file)
	encoder := gob.NewEncoder(writer)
	compare := func(label string, rows []fixture) {
		var input bytes.Buffer
		for _, c := range rows {
			fmt.Fprintln(&input, c.Presence, c.Values, c.SourcePresence, c.SourceValues, c.Mask)
		}
		for i, result := range check.LeanRows("godiff-json-flags", len(rows), &input) {
			rows[i].Want = result
			must(encoder.Encode(rows[i]))
		}
		fmt.Printf("%s: %d Lean rows\n", label, len(rows))
	}
	compare("boundaries", boundaries())
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for block := range 4 {
			rows := make([]fixture, 5000)
			for i := range rows {
				p, v, sp, sv, m := rng.Uint64(), rng.Uint64(), rng.Uint64(), rng.Uint64(), rng.Uint64()
				if i%2 == 0 {
					p &^= 1
					sp &^= 1
					v &= p
					sv &= sp
				}
				rows[i] = fixture{p, v, sp, sv, m, ""}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(writer.Flush())
	must(file.Close())
	must(os.Setenv("GOLEAN_JSON_FLAGS", file.Name()))
	must(check.TestInPackage("encoding/json/internal/jsonflags", "TestGoLeanJSONFlags",
		"difftest/encoding/json/internal/jsonflags/flags/testdata/flags_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
