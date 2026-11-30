package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Writer, Live                     int
	ReadCount, ReadError, CloseError int
	Data                             []byte
}

type receipt struct {
	Count, OperationError, CloseError int
	CloseCalled, Retained, Remaining  bool
}

func main() {
	rows := []struct {
		fixture     fixture
		want, wrong string
	}{
		{fixture{ReadCount: 2, ReadError: 1, CloseError: 1, Data: []byte{0x80, 0xff}}, "0:1:false:0:false:false", "2:2:false:0:false:false"},
		{fixture{Live: 1, ReadCount: 2, ReadError: 1, Data: []byte{0x80, 0xff, 0x19}}, "2:2:true:0:false:true", "0:2:true:0:false:true"},
		{fixture{Live: 1, ReadCount: 1, CloseError: 1, Data: []byte{0x78}}, "1:0:true:2:false:true", "1:0:true:2:true:true"},
		{fixture{Writer: 1, Data: []byte{0x20}}, "0:1:false:0:false:false", "1:0:false:0:false:false"},
		{fixture{Writer: 1, Live: 1, Data: []byte{0, 0xff, 0x80, 0x5a}}, "4:0:true:0:false:true", "0:0:true:0:false:true"},
		{fixture{Writer: 1, Live: 1, CloseError: 1, Data: []byte{0x42}}, "1:0:true:2:false:true", "1:0:true:0:false:true"},
	}
	in, err := os.CreateTemp("", "golean-flate-pool-control-in-")
	must(err)
	defer os.Remove(in.Name())
	out, err := os.CreateTemp("", "golean-flate-pool-control-out-")
	must(err)
	defer os.Remove(out.Name())
	enc := gob.NewEncoder(in)
	var input bytes.Buffer
	for _, row := range rows {
		f := row.fixture
		must(enc.Encode(f))
		count, opErr := f.ReadCount, 2*f.ReadError
		if f.Writer != 0 {
			count, opErr = len(f.Data), 0
		}
		fmt.Fprintln(&input, f.Writer, f.Live, count, opErr, 2*f.CloseError)
	}
	must(in.Close())
	must(os.Setenv("GOLEAN_ZIP_FLATE_POOL_IN", in.Name()))
	must(os.Setenv("GOLEAN_ZIP_FLATE_POOL_OUT", out.Name()))
	const base = "difftest/archive/zip/flate-pool-methods/testdata/"
	must(check.TestInPackage("archive/zip", "TestGoLeanFlatePoolMethods", base+"pool_test.go", base+"review_test.go"))
	must(check.TestInPackage("archive/zip", "TestGoLeanFlatePoolWriterReview", base+"pool_test.go", base+"review_test.go"))
	dec := gob.NewDecoder(out)
	for i, row := range rows {
		var got receipt
		must(dec.Decode(&got))
		native := fmt.Sprintf("%d:%d:%t:%d:%t:%t", got.Count, got.OperationError, got.Retained, got.CloseError, got.Remaining, got.CloseCalled)
		if native != row.want || native == row.wrong {
			log.Fatalf("row %d: Go %q, want %q, reject %q", i, native, row.want, row.wrong)
		}
	}
	// The dedicated native review poisons a live writer by flushing to a failed sink.
	fmt.Fprintln(&input, "1 1 0 2 2")
	for i, got := range check.LeanRows("godiff-zip-flate-pool-methods", len(rows)+1, &input) {
		want, wrong := "0:2:true:2:false:true", "4:0:true:2:false:true"
		if i < len(rows) {
			want, wrong = rows[i].want, rows[i].wrong
		}
		if got != want || got == wrong {
			log.Fatalf("row %d: Lean %q, want %q, reject %q", i, got, want, wrong)
		}
	}
	fmt.Printf("%d pinned flate-pool controls rejected %d altered receipts\n", len(rows)+1, len(rows)+1)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
