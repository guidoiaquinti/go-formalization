package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"os"
	"strconv"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Op, Kind, Full, Cached, Checker, Index, Stop int
	Want                                         string
}

func main() {
	rows := []struct {
		fixture
		reject string
	}{
		{fixture{Kind: 1, Checker: 1, Want: "0|false|0|true|true"}, "2|false|2|true|true"},
		{fixture{Kind: 1, Cached: 1, Want: "2|false|2|false|false"}, "0|false|0|false|false"},
		{fixture{Op: 1, Kind: 6, Checker: 1, Want: "self|true|7|true|true"}, "self|false|0|true|true"},
		{fixture{Op: 2, Kind: 1, Full: 1, Checker: 1, Want: "ok|true|2|false|false"}, "ok|true|0|true|true"},
		{fixture{Op: 2, Kind: 1, Checker: 1, Want: "ok|false|0|false|false"}, "ok|true|2|false|false"},
		{fixture{Op: 3, Kind: 1, Full: 1, Want: "3|true|2|false|false"}, "2|true|2|false|false"},
		{fixture{Op: 4, Kind: 1, Full: 1, Want: "1|true|2|false|false"}, "2|true|2|false|false"},
		{fixture{Op: 4, Kind: 1, Full: 1, Index: 3, Want: "panic|true|2|false|false"}, "3|true|2|false|false"},
		{fixture{Op: 5, Kind: 1, Full: 1, Stop: 0, Want: "1|true|2|false|false"}, "1,2,3|true|2|false|false"},
		{fixture{Op: 5, Kind: 1, Full: 1, Stop: 3, Want: "1,2,3|true|2|false|false"}, "2,3|true|2|false|false"},
		{fixture{Op: 6, Kind: 3, Full: 1, Want: "false|true|4|false|false"}, "true|true|4|false|false"},
		{fixture{Op: 7, Kind: 2, Full: 1, Want: "false|true|3|false|false"}, "true|true|3|false|false"},
		{fixture{Op: 8, Kind: 5, Full: 1, Want: "false|true|6|false|false"}, "true|true|6|false|false"},
		{fixture{Op: 8, Kind: 6, Full: 1, Want: "true|true|7|false|false"}, "false|true|7|false|false"},
	}
	f, err := os.CreateTemp("", "golean-interface-methods-review-*.gob")
	must(err)
	defer os.Remove(f.Name())
	var input bytes.Buffer
	enc := gob.NewEncoder(f)
	for _, row := range rows {
		must(enc.Encode(row.fixture))
		fmt.Fprintln(&input, row.Op, row.Kind, row.Full, row.Cached, row.Checker, row.Index, row.Stop)
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_INTERFACE_METHODS", f.Name()))
	must(os.Setenv("GOLEAN_INTERFACE_METHODS_COUNT", strconv.Itoa(len(rows))))
	must(check.TestInPackage("go/types", "TestGoLeanInterfaceMethods", "difftest/go/types/interface-methods/testdata/interface_test.go"))
	for i, got := range check.LeanRows("godiff-go-types-interface-methods", len(rows), &input) {
		row := rows[i]
		if got != row.Want || got == row.reject {
			log.Fatalf("row %d: Lean %q, want %q, reject %q", i, got, row.Want, row.reject)
		}
	}
	fmt.Printf("%d literal interface method controls rejected %d altered outcomes\n", len(rows), len(rows))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
