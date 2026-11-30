package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Entry uint64
	Kind  byte
	Want  string
}

func expected(c fixture) string {
	const countBase = 1 << 61
	flags, count := c.Entry/countBase, c.Entry%countBase
	array := flags < 4
	needName := !array && count%2 == 0
	needValue := !array && count%2 == 1
	comma := !needValue && count != 0 && c.Kind != '}' && c.Kind != ']'
	disabled, invalid := c.Entry, c.Entry
	if flags/2%2 == 0 {
		disabled += 1 << 62
	}
	if flags%2 == 0 {
		invalid += 1 << 61
	}
	return fmt.Sprintf("%t %t %t %d %t %t %t %t %t %d %d %d %d",
		array, flags/2%2 == 0, flags%2 == 0, count, !array, needName, needValue,
		needValue, comma, c.Entry+1, c.Entry-1, disabled, invalid)
}

func main() {
	var cases []fixture
	for flags := range uint64(8) {
		for _, count := range []uint64{0, 1, 2, 1<<32 - 1, 1 << 32, 1<<61 - 2, 1<<61 - 1} {
			for _, kind := range []byte{0, '}', ']', '"', 255} {
				cases = append(cases, fixture{Entry: flags*(1<<61) + count, Kind: kind})
			}
		}
	}
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for range 20_000 {
			cases = append(cases, fixture{Entry: random.Uint64(), Kind: byte(random.Uint32())})
		}
	}

	var input bytes.Buffer
	for _, c := range cases {
		fmt.Fprintln(&input, c.Entry, c.Kind)
	}
	file, err := os.CreateTemp("", "golean-jsontext-state-entry-flags")
	must(err)
	defer os.Remove(file.Name())
	defer file.Close()
	encoder := gob.NewEncoder(file)
	for i, row := range check.LeanRows("godiff-jsontext-state-entry-flags", len(cases), &input) {
		c := cases[i]
		c.Want = expected(c)
		if row != c.Want {
			log.Fatalf("case %+v: Lean got %q", c, row)
		}
		must(encoder.Encode(c))
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_JSONTEXT_STATE_ENTRY_FLAGS", file.Name()))
	must(check.TestInPackage("encoding/json/jsontext", "TestGoLeanStateEntryFlags",
		"difftest/encoding/json/jsontext/state-entry-flags/testdata/state_entry_flags_test.go"))
	fmt.Printf("%d packed words and token kinds agree, including 280 boundaries and seeds 17, 2718, 65537\n", len(cases))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
