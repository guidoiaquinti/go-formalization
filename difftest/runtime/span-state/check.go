package main

import (
	"bufio"
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Old, Value uint8
	Null       bool
	Want       string
}

func main() {
	f, err := os.CreateTemp("", "golean-span-state-*.gob")
	must(err)
	defer os.Remove(f.Name())
	w := bufio.NewWriter(f)
	enc := gob.NewEncoder(w)
	const batchSize, count = 8192, 256*256 + 1
	for start := 0; start < count; start += batchSize {
		var input bytes.Buffer
		rows := make([]fixture, min(batchSize, count-start))
		for i := range rows {
			pair := start + i
			if pair == count-1 {
				rows[i].Null = true
				fmt.Fprintln(&input, "0 0 1")
			} else {
				rows[i] = fixture{Old: uint8(pair / 256), Value: uint8(pair % 256)}
				fmt.Fprintln(&input, rows[i].Old, rows[i].Value, 0)
			}
		}
		for i, got := range check.LeanRows("godiff-runtime-span-state", len(rows), &input) {
			rows[i].Want = got
			must(enc.Encode(rows[i]))
		}
	}
	must(w.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_SPAN_STATE_ROWS", f.Name()))
	const dir = "difftest/runtime/span-state/testdata/"
	must(check.TestInPackage("runtime", "TestGoLeanSpanState", dir+"export_test.go", dir+"state_test.go"))
	fmt.Println("65536 exhaustive span state byte pairs and two nil receiver panic checks")
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
