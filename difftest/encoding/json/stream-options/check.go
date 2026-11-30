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

type row struct {
	Flags                      [7]bool
	Tail, Prefix, Indent, Want string
}

func main() {
	file, err := os.CreateTemp("", "go-lean-json-stream-*.gob")
	must(err)
	defer os.Remove(file.Name())
	writer := bufio.NewWriter(file)
	enc := gob.NewEncoder(writer)
	compare := func(label string, rows []row) {
		var wire bytes.Buffer
		for _, r := range rows {
			fmt.Fprint(&wire, 0)
			for _, flag := range r.Flags {
				if flag {
					fmt.Fprint(&wire, " 1")
				} else {
					fmt.Fprint(&wire, " 0")
				}
			}
			for _, s := range []string{r.Tail, r.Prefix, r.Indent} {
				fmt.Fprint(&wire, " -2")
				for _, b := range []byte(s) {
					fmt.Fprint(&wire, " ", b)
				}
			}
			fmt.Fprintln(&wire)
		}
		for i, result := range check.LeanRows("godiff-json-stream-options", len(rows), &wire) {
			rows[i].Want = result
			must(enc.Encode(rows[i]))
		}
		fmt.Printf("%s: %d stream option cases\n", label, len(rows))
	}
	var fixed []row
	for mask := range 128 {
		var flags [7]bool
		for j := range flags {
			flags[j] = mask&(1<<j) != 0
		}
		for _, tail := range []string{"", " \r\n\t", " \r\n\t:", " \r\n\t,", " \t[]", " \t\xff", "\u00a0,", "\v:", "\f,", ", ", ": "} {
			fixed = append(fixed, row{Flags: flags, Tail: tail, Prefix: "\xff ", Indent: "\x00\t"})
		}
	}
	compare("boundaries", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		opaque := func() string {
			b := make([]byte, rng.Intn(16))
			rng.Read(b)
			return string(b)
		}
		for block := range 4 {
			rows := make([]row, 5000)
			for i := range rows {
				r := &rows[i]
				for j := range r.Flags {
					r.Flags[j] = rng.Intn(2) == 1
				}
				lead := []string{"", "  ", "\r\n\t", "\t ,", " \t:", "\v ", "\u00a0"}[rng.Intn(7)]
				r.Tail, r.Prefix, r.Indent = lead+opaque(), opaque(), opaque()
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(writer.Flush())
	must(file.Close())
	must(os.Setenv("GOLEAN_JSON_STREAM_OPTIONS", file.Name()))
	must(check.TestInPackage("encoding/json", "TestGoLeanJSONStreamOptions", "difftest/encoding/json/stream-options/testdata/stream_options_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
