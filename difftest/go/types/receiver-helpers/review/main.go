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
	Which, Signature, Fallback int
	Want                       string
}

func main() {
	rows := []struct {
		fixture
		alternative string
	}{
		{fixture{0, 3, 1, "0:false|panic|panic|false"}, "0:false|false|0|true"},
		{fixture{3, 3, 0, "1:true|true|3|true"}, "1:true|true|1|false"},
		{fixture{5, 3, 0, "2:true|true|2|true"}, "5:false|true|2|false"},
		{fixture{6, 3, 1, "6:false|true|2|false"}, "2:true|true|2|true"},
		{fixture{7, 3, 1, "7:false|true|7|false"}, "7:false|false|panic|true"},
		{fixture{8, 3, 0, "90:true|true|panic|true"}, "0:true|true|8|true"},
		{fixture{9, 2, 1, "9:false|false|9|true"}, "1:false|false|1|false"},
		{fixture{10, 1, 1, "10:false|panic|panic|true"}, "10:false|false|10|false"},
		{fixture{11, 2, 0, "12:true|true|12|false"}, "12:true|true|2|true"},
		{fixture{13, 0, 1, "13:false|true|13|true"}, "7:false|false|7|false"},
	}
	f, err := os.CreateTemp("", "golean-receiver-helpers-review-*.gob")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input bytes.Buffer
	for _, row := range rows {
		must(enc.Encode(row.fixture))
		fmt.Fprintln(&input, row.Which, row.Signature, row.Fallback)
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_RECEIVER_HELPERS", f.Name()))
	must(check.TestInPackage("go/types", "TestGoLeanReceiverHelpers",
		"difftest/go/types/receiver-helpers/testdata/helpers_test.go"))
	for i, got := range check.LeanRows("godiff-go-types-receiver-helpers", len(rows), &input) {
		if got != rows[i].Want || got == rows[i].alternative {
			log.Fatalf("row %d: got %q, want %q, alternative %q", i, got, rows[i].Want, rows[i].alternative)
		}
	}
	log.Printf("%d literal native and Lean cases rejected %d alternatives", len(rows), len(rows))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
