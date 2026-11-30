package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	X, Y   int64
	B, Nil bool
	Raw    []byte
	Want   string
}

func main() {
	cases := []fixture{
		{-3, 5, true, false, []byte{255, 0}, "unit|true|255,0|-3|-1:2|-55340232221128654848|5:79|-3:5"},
		{11, -4, false, true, nil, "unit|false|nil|11|11:5|202914184810805067776|-4:79|11:-4"},
	}
	file, err := os.CreateTemp("", "constant-marker-review-*")
	must(err)
	defer os.Remove(file.Name())
	enc := gob.NewEncoder(file)
	var input bytes.Buffer
	for _, c := range cases {
		b, n := 0, 0
		if c.B {
			b = 1
		}
		if c.Nil {
			n = 1
		}
		fmt.Fprint(&input, c.X, " ", c.Y, " ", b, " ", n)
		for _, raw := range c.Raw {
			fmt.Fprint(&input, " ", raw)
		}
		fmt.Fprintln(&input)
		must(enc.Encode(c))
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_CONSTANT_MARKERS_ROWS", file.Name()))
	must(check.TestInPackage("go/constant", "TestGoLeanValueMarkers", "difftest/go/constant/value-markers/testdata/markers_test.go"))
	must(check.TestInPackage("go/constant", "TestGoLeanValueMarkerInterfaceControl", "difftest/go/constant/value-markers/review/testdata/interface_test.go"))
	rows := check.LeanRows("godiff-go-constant-value-markers", len(cases), &input)
	for i, got := range rows {
		if got != cases[i].Want {
			log.Fatalf("row %d: got %q, want %q", i, got, cases[i].Want)
		}
	}
	for _, m := range []struct {
		row, col int
		wrong    string
	}{
		{0, 0, "panic"}, {0, 1, "false"}, {0, 2, ""}, {1, 2, "0"}, {0, 3, "3"}, {0, 4, "-1:1"},
		{0, 5, "-3"}, {1, 6, "-4:64"}, {0, 7, "5:-3"},
	} {
		if strings.Split(rows[m.row], "|")[m.col] == m.wrong {
			log.Fatalf("row %d column %d accepted mutant", m.row, m.col)
		}
	}
	fmt.Println("Two fixed Go and Lean rows reject nine incorrect observations. Interface calls preserve the native controls.")
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
