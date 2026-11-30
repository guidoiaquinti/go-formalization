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
	Kind, Length, Mode, Iface int
	Named                     bool
	Bytes, Want               string
}

func bit(b bool) int {
	if b {
		return 1
	}
	return 0
}

func main() {
	rows := []struct {
		fixture
		reject string
	}{
		{fixture{Kind: 13, Mode: 2, Bytes: "\x00", Want: "1|0|0|1|1"}, "0|0|0|1|1"},
		{fixture{Kind: 14, Mode: 3, Iface: 1, Want: "0|0|0|1|0"}, "1|0|0|0|0"},
		{fixture{Kind: 20, Mode: 1, Iface: 2, Want: "0|0|0|0|0"}, "1|0|0|1|0"},
		{fixture{Kind: 20, Iface: 3, Want: "1|0|0|0|0"}, "0|0|0|1|0"},
		{fixture{Kind: 23, Mode: 1, Want: "1|0|0|1|0"}, "0|0|0|1|0"},
		{fixture{Kind: 23, Length: 3, Bytes: "é\x00\xff", Want: "0|3|0|1|4"}, "0|0|0|1|3"},
		{fixture{Kind: 17, Length: 1, Want: "0|0|0|1|0"}, "1|1|0|1|0"},
		{fixture{Kind: 22, Mode: 1, Want: "0|0|1|1|0"}, "0|0|0|1|0"},
		{fixture{Kind: 22, Named: true, Want: "1|0|0|1|0"}, "1|0|1|1|0"},
		{fixture{Kind: 25, Want: "0|0|0|1|0"}, "1|0|0|1|0"},
		{fixture{Kind: 18, Want: "0|0|0|1|0"}, "1|0|0|1|0"},
	}
	f, err := os.CreateTemp("", "golean-jsonv2-value-meta-review-*.gob")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input bytes.Buffer
	for _, r := range rows {
		must(enc.Encode(r.fixture))
		zero := r.Mode == 0 || (r.Kind == 13 || r.Kind == 14) && r.Mode == 2
		fmt.Fprint(&input, r.Kind, " ", r.Length, " ", bit(zero), " ", bit(r.Mode == 0), " ", bit(r.Named), " ", max(0, r.Iface-1))
		for _, b := range []byte(r.Bytes) {
			fmt.Fprint(&input, " ", b)
		}
		fmt.Fprintln(&input)
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_JSONV2_VALUE_META", f.Name()))
	must(os.Setenv("GOLEAN_JSONV2_VALUE_META_COUNT", strconv.Itoa(len(rows))))
	must(check.TestInPackage("encoding/json/v2", "TestGoLeanValueMeta", "difftest/encoding/json/v2/value-meta/testdata/meta_test.go"))
	for i, got := range check.LeanRows("godiff-jsonv2-value-meta", len(rows), &input) {
		r := rows[i]
		if got != r.Want || got == r.reject {
			log.Fatalf("row %d: Lean %q, want %q, reject %q", i, got, r.Want, r.reject)
		}
	}
	fmt.Printf("%d literal reflected meta controls rejected %d altered outcomes\n", len(rows), len(rows))
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
