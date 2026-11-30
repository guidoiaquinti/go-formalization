package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type row struct {
	Op, A, B int
	Values   []byte
	Want     string
}

func main() {
	var rows []row
	for op := range 2 {
		for buf := range 3 {
			for aux := range 3 {
				rows = append(rows, row{Op: op, A: buf, B: aux})
			}
		}
	}
	buffers := [][]byte{nil, {}, []byte("pre:\x00\xff")}
	inputs := []string{"", " ,;# ", "a\x00\xff", "é界", "<a>"}
	for mode := range 2 {
		for _, buf := range buffers {
			length := len(buf)
			if buf == nil {
				length = -1
			}
			appendRow := func(op int, input string) {
				raw := append(bytes.Clone(buf), input...)
				rows = append(rows, row{Op: op, A: mode, B: length, Values: raw})
			}
			for b := range 256 {
				appendRow(2, string([]byte{byte(b)}))
			}
			for _, input := range inputs {
				appendRow(3, input)
				appendRow(4, input)
			}
		}
	}
	for x := -10; x <= 120; x++ {
		rows = append(rows, row{Op: 5, A: x})
	}
	rows = append(rows, row{Op: 5, A: math.MinInt}, row{Op: 5, A: math.MaxInt})
	var wire bytes.Buffer
	for _, r := range rows {
		if r.Op == 5 {
			fmt.Fprintln(&wire, r.Op, r.A)
			continue
		}
		fmt.Fprint(&wire, r.Op, " ", r.A, " ", r.B)
		for _, value := range r.Values {
			fmt.Fprint(&wire, " ", value)
		}
		fmt.Fprintln(&wire)
	}
	f, err := os.CreateTemp("", "golean-writer-bytes-*.gob")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	must(enc.Encode(len(rows)))
	for i, got := range check.LeanRows("godiff-go-types-writer-bytes", len(rows), &wire) {
		rows[i].Want = got
		must(enc.Encode(rows[i]))
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_WRITER_BYTES", f.Name()))
	must(os.Unsetenv("GOLEAN_WRITER_BYTES_COUNT"))
	must(check.TestInPackage("go/types", "TestGoLeanWriterBytes", "difftest/go/types/writer-bytes/testdata/writer_test.go"))
	fmt.Printf("%d writer formatting rows\n", len(rows))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
