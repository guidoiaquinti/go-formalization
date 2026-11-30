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
	Mode int
	Data []byte
	Want string
}

func main() {
	payload := []byte{0x80, 0xff, 0, 1}
	rows := []struct {
		fixture
		input string
		wrong string
	}{
		{fixture{0, payload, "0:true:true"}, "0 0 0 1 1", "0:true:false"},
		{fixture{1, payload, "1:false:false"}, "1 3 6 1 1", "3:true:false"},
		{fixture{2, payload, "2:false:false"}, "2 0 0 1 1", "2:true:true"},
		{fixture{3, payload, "3:false:false"}, "0 3 6 0 1", "6:false:true"},
		{fixture{4, payload, "4:true:false"}, "0 4 0 1 1", "4:false:false"},
		{fixture{5, payload, "5:true:true"}, "0 0 5 1 1", "0:true:true"},
		{fixture{6, payload, "6:true:true"}, "0 0 6 1 1", "6:false:true"},
		{fixture{7, payload, "7:true:true"}, "0 0 7 1 1", "0:true:true"},
		{fixture{8, payload, "0:true:true"}, "0 0 0 1 1", "5:true:true"},
		{fixture{0, nil, "0:true:false"}, "0 0 0 1 0", "0:true:true"},
	}
	f, err := os.CreateTemp("", "golean-zip-writer-copy-review-*.gob")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input bytes.Buffer
	for _, row := range rows {
		must(enc.Encode(row.fixture))
		fmt.Fprintln(&input, row.input)
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_ZIP_WRITER_COPY", f.Name()))
	must(check.TestInPackage("archive/zip", "TestGoLeanWriterCopyIndependent",
		"difftest/archive/zip/writer-copy/testdata/copy_test.go",
		"difftest/archive/zip/writer-copy/review/testdata/order_test.go"))
	for i, got := range check.LeanRows("godiff-zip-writer-copy", len(rows), &input) {
		if got != rows[i].Want || got == rows[i].wrong {
			log.Fatalf("row %d: got %q, want %q, alternative %q", i, got, rows[i].Want, rows[i].wrong)
		}
	}
	log.Print("10 independent cases rejected 10 alternatives; two native state checks passed")
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
