package main

import (
	"encoding/gob"
	"fmt"
	"log"
	"math"
	"os"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fields struct {
	Op     uint8
	Offset int64
	Flags  uint16
}
type fixture struct {
	Before, Replacement fields
	Tag                 int
	Want                string
}

func main() {
	cases := []fixture{
		{fields{255, math.MinInt64, 65535}, fields{0, math.MaxInt64, 0}, 0,
			"0/255:-9223372036854775808:65535/0:-9223372036854775808:65535/255:9223372036854775807:65535/255:-9223372036854775808:0"},
		{fields{129, -1, 32768}, fields{127, 0, 1}, 1, "1/129:-1:32768/127:-1:32768/129:0:32768/129:-1:1"},
		{fields{129, -1, 32768}, fields{127, 0, 1}, 2, "2/129:-1:32768/127:-1:32768/129:0:32768/129:-1:1"},
		{fields{0, 7, 1}, fields{255, -7, 65534}, 2, "2/0:7:1/255:7:1/0:-7:1/0:7:65534"},
	}
	file, err := os.CreateTemp("", "compiler-name-fields-review-*")
	must(err)
	defer os.Remove(file.Name())
	enc := gob.NewEncoder(file)
	var input strings.Builder
	for _, c := range cases {
		must(enc.Encode(c))
		a, b := c.Before, c.Replacement
		fmt.Fprintln(&input, a.Op, a.Offset, a.Flags, b.Op, b.Offset, b.Flags, c.Tag)
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_IR_NAME_FIELDS", file.Name()))
	must(check.TestInPackage("cmd/compile/internal/ir", "TestGoLeanNameFields", "difftest/cmd/compile/internal/ir/name-fields/testdata/fields_test.go"))
	rows := check.LeanRows("godiff-compiler-ir-name-fields", len(cases), strings.NewReader(input.String()))
	for i, got := range rows {
		if got != cases[i].Want {
			log.Fatalf("row %d got %q want %q", i, got, cases[i].Want)
		}
	}
	for _, m := range []struct {
		row, col int
		wrong    string
	}{
		{0, 0, "1"}, {1, 0, "2"}, {2, 0, "1"}, {1, 1, "-127:-1:-32768"},
		{0, 1, "255:0:65535"}, {1, 2, "127:0:1"}, {1, 3, "127:0:32768"},
		{1, 4, "129:-1:32769"}, {3, 4, "0:7:65535"},
	} {
		if strings.Split(rows[m.row], "/")[m.col] == m.wrong {
			log.Fatalf("row %d column %d accepted mutant", m.row, m.col)
		}
	}
	fmt.Println("Four pinned Go and Lean scalar metadata fixtures reject nine incorrect observations")
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
