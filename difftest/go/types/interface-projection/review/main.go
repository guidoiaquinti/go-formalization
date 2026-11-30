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
	Type int
	Want string
}

func main() {
	rows := []struct {
		fixture
		reject string
	}{
		{fixture{2, "0|false|true|true|2|false|2"}, "0|false|true|true|0|false|2"},
		{fixture{6, "0|true|true|false|0|false|2"}, "0|true|true|false|2|false|2"},
		{fixture{7, "0|false|true|true|0|false|7"}, "0|false|false|false|0|false|0"},
		{fixture{8, "0|false|false|false|0|false|8"}, "0|false|false|false|0|panic|8"},
		{fixture{12, "0|false|false|false|0|true|12"}, "0|false|false|false|0|false|12"},
		{fixture{14, "0|false|false|false|0|panic|14"}, "0|false|false|false|0|false|14"},
		{fixture{15, "0|false|false|false|0|true|15"}, "0|false|false|false|0|false|15"},
		{fixture{20, "0|true|panic|false|0|panic|panic"}, "0|true|panic|false|panic|panic|panic"},
		{fixture{26, "26|false|true|true|2|false|0"}, "26|false|true|true|2|false|2"},
		{fixture{27, "28|false|true|true|2|false|0"}, "28|false|true|true|2|false|2"},
	}
	f, err := os.CreateTemp("", "golean-interface-projection-review-*.gob")
	must(err)
	defer os.Remove(f.Name())
	var input bytes.Buffer
	enc := gob.NewEncoder(f)
	for _, r := range rows {
		must(enc.Encode(r.fixture))
		fmt.Fprintln(&input, r.Type)
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_INTERFACE_PROJECTION", f.Name()))
	must(os.Setenv("GOLEAN_INTERFACE_PROJECTION_COUNT", strconv.Itoa(len(rows))))
	must(check.TestInPackage("go/types", "TestGoLeanInterfaceProjection", "difftest/go/types/interface-projection/testdata/projection_test.go"))
	for i, got := range check.LeanRows("godiff-go-types-interface-projection", len(rows), &input) {
		row := rows[i]
		if got != row.Want || got == row.reject {
			log.Fatalf("row %d: Lean %q, want %q, reject %q", i, got, row.Want, row.reject)
		}
	}
	fmt.Printf("%d interface projection controls rejected %d altered outcomes\n", len(rows), len(rows))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
