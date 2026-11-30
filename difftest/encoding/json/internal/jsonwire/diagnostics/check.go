package main

import (
	"bufio"
	"bytes"
	"encoding/gob"
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Data, Location, Label, Literal, Tail, Prefix, Want string
}

func main() {
	file, err := os.CreateTemp("", "go-lean-jsonwire-diagnostic-*.gob")
	must(err)
	defer os.Remove(file.Name())
	writer := bufio.NewWriter(file)
	enc := gob.NewEncoder(writer)
	compare := func(label string, rows []fixture) {
		var input bytes.Buffer
		for i := range rows {
			c := &rows[i]
			suffix, err := json.Marshal(c.Tail)
			must(err)
			c.Prefix = []string{"", "[  ", "[\"prior\", "}[i%3]
			c.Tail = c.Prefix + string(suffix)
			fmt.Fprint(&input, 0)
			for _, part := range []string{c.Data, c.Location, c.Label, c.Literal, c.Tail} {
				fmt.Fprint(&input, " -2")
				for _, b := range []byte(part) {
					fmt.Fprint(&input, " ", b)
				}
			}
			fmt.Fprintln(&input)
		}
		for i, got := range check.LeanRows("godiff-jsonwire-diagnostics", len(rows), &input) {
			rows[i].Want = got
			must(enc.Encode(rows[i]))
		}
		fmt.Printf("%s: %d jsonwire diagnostic cases\n", label, len(rows))
	}
	var fixed []fixture
	for i := range 256 {
		b := byte(i)
		for _, data := range []string{string([]byte{b}), string([]byte{b, 0xff}), string([]byte{'a', b}), string(rune(i))} {
			fixed = append(fixed, fixture{Data: data, Literal: "null", Tail: data, Label: "character", Location: "in string "})
		}
	}
	for _, s := range []string{"", "nu", "null", "null!", "false", "true", "\ufffd", "\u2003x", "\u2028", "\u3000x", "\x00", "\xff\x00", "quoted \"string\"", "\\uD800\\uDFFF", "\\u0000"} {
		for _, lit := range []string{"", "null", "false", "true", "Ж", "\xff"} {
			fixed = append(fixed, fixture{Data: s, Literal: lit, Tail: s, Label: "escape sequence", Location: ""})
		}
	}
	compare("boundaries", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		opaque := func() string { b := make([]byte, rng.Intn(14)); rng.Read(b); return string(b) }
		for block := range 4 {
			rows := make([]fixture, 5000)
			literals := []string{"false", "true", "null", opaque()}
			for i := range rows {
				literal := literals[rng.Intn(len(literals))]
				data := opaque()
				if i%4 == 0 {
					data = literal + data
				}
				if i%4 == 1 {
					data = literal[:rng.Intn(len(literal)+1)]
				}
				if i%4 == 2 {
					data = literal[:rng.Intn(len(literal)+1)] + data
				}
				rows[i] = fixture{Data: data, Literal: literal, Location: opaque(), Label: opaque(), Tail: opaque()}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(writer.Flush())
	must(file.Close())
	must(os.Setenv("GOLEAN_JSONWIRE_DIAGNOSTICS", file.Name()))
	must(check.TestInPackage("encoding/json/internal/jsonwire", "TestGoLeanJSONWireDiagnostics", "difftest/encoding/json/internal/jsonwire/diagnostics/testdata/diagnostics_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
