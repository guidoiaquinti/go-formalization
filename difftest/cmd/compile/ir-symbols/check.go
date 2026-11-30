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
	IDs  [8]int
	Want string
}

func main() {
	f, err := os.CreateTemp("", "golean-ir-symbols-")
	must(err)
	defer os.Remove(f.Name())
	out := bufio.NewWriter(f)
	enc := gob.NewEncoder(out)
	for block := range 16 {
		var input bytes.Buffer
		rows := make([]fixture, 4096)
		for i := range rows {
			word := (block << 12) + i
			var ids [8]int
			for j := range ids {
				ids[j] = word >> (2 * j) & 3
				fmt.Fprint(&input, ids[j], " ")
			}
			fmt.Fprintln(&input)
			rows[i] = fixture{ids, fmt.Sprintf("%d|%d|%d|%d|%d:-17:2|%d:%d|%d|%d",
				ids[0], ids[1], ids[2], ids[3], ids[4], ids[5], ids[4], ids[6], ids[7])}
		}
		for i, got := range check.LeanRows("godiff-compiler-ir-symbols", len(rows), &input) {
			c := rows[i]
			if got != c.Want {
				log.Fatalf("block %d row %d %+v: got %q want %q", block, i, c, got, c.Want)
			}
			must(enc.Encode(c))
		}
	}
	fmt.Println("65536 exhaustive IR symbol identity assignments")
	must(out.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_COMPILER_IR_SYMBOLS", f.Name()))
	must(check.TestInPackage("cmd/compile/internal/ir", "TestGoLeanIRSymbols", "difftest/cmd/compile/ir-symbols/testdata/symbols_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
