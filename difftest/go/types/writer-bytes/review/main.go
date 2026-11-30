package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type row struct {
	Op, A, B int
	Values   []byte
	Want     string
}

func encoded(prefix, raw string) string {
	parts := make([]string, len(raw))
	for i, b := range []byte(raw) {
		parts[i] = strconv.Itoa(int(b))
	}
	return prefix + strings.Join(parts, ",")
}
func main() {
	rows := []struct {
		row
		reject string
	}{
		{row{A: 2, B: 1, Want: "2:1:0:true:true:true:false:false"}, "1:0:0:true:true:false:false:false"},
		{row{Op: 1, A: 0, B: 2, Want: "0:0:2:true:true:false:false:false"}, "assertion"},
		{row{Op: 1, A: 2, Want: "assertion"}, "2:0:0:true:true:false:false:false"},
		{row{Op: 2, B: 2, Values: []byte("x\xff,"), Want: encoded("bytes:", "x\xff, ")}, encoded("bytes:", "x\xff,")},
		{row{Op: 2, A: 1, B: 2, Values: []byte("x\xff "), Want: encoded("bytes:", "x\xff#")}, encoded("bytes:", "x\xff ")},
		{row{Op: 2, A: 1, Values: []byte(";"), Want: encoded("bytes:", ";")}, encoded("bytes:", "; ")},
		{row{Op: 2, B: -1, Values: []byte{0}, Want: "buffer:"}, "bytes:0"},
		{row{Op: 3, A: 1, B: 1, Values: []byte("p ,;\x00\xff"), Want: encoded("bytes:", "p ,;\x00\xff")}, encoded("bytes:", "p#, ; \x00�")},
		{row{Op: 4, B: 1, Values: []byte("p\x00\xff"), Want: encoded("bytes:", "p<\x00\xff>")}, encoded("bytes:", "p\x00\xff")},
		{row{Op: 4, A: 1, B: -1, Values: []byte("\x00\xff"), Want: encoded("hash:", "\x00\xff")}, "buffer:"},
		{row{Op: 5, A: 9, Want: "1"}, "2"},
		{row{Op: 5, A: 10, Want: "2"}, "1"},
		{row{Op: 5, A: 99, Want: "2"}, "3"},
		{row{Op: 5, A: 100, Want: "3"}, "2"},
		{row{Op: 5, A: math.MinInt, Want: "1"}, "3"},
	}
	f, err := os.CreateTemp("", "golean-writer-bytes-review-*.gob")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	must(enc.Encode(len(rows)))
	var input bytes.Buffer
	for _, r := range rows {
		must(enc.Encode(r.row))
		if r.Op == 5 {
			fmt.Fprintln(&input, r.Op, r.A)
			continue
		}
		fmt.Fprint(&input, r.Op, " ", r.A, " ", r.B)
		for _, b := range r.Values {
			fmt.Fprint(&input, " ", b)
		}
		fmt.Fprintln(&input)
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_WRITER_BYTES", f.Name()))
	must(os.Setenv("GOLEAN_WRITER_BYTES_COUNT", strconv.Itoa(len(rows))))
	must(check.TestInPackage("go/types", "TestGoLeanWriterBytes", "difftest/go/types/writer-bytes/testdata/writer_test.go"))
	for i, got := range check.LeanRows("godiff-go-types-writer-bytes", len(rows), &input) {
		r := rows[i]
		if got != r.Want || got == r.reject {
			log.Fatalf("row %d: Lean %q, want %q, reject %q", i, got, r.Want, r.reject)
		}
	}
	fmt.Printf("%d literal writer controls rejected %d altered outcomes\n", len(rows), len(rows))
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
