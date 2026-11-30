package main

import (
	"encoding/gob"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type window struct {
	Storage, Size, Start, End int
}

type fixture struct {
	X, Y window
	Want string
}

func main() {
	cases := []fixture{
		{window{}, window{}, "false:false"},
		{window{1, 5, 0, 0}, window{1, 5, 4, 4}, "true:false"},
		{window{1, 5, 0, 0}, window{1, 5, 5, 5}, "false:false"},
		{window{1, 5, 1, 3}, window{1, 5, 1, 3}, "true:true"},
		{window{1, 5, 1, 3}, window{1, 5, 1, 4}, "true:false"},
		{window{1, 5, 1, 3}, window{1, 5, 2, 4}, "true:false"},
		{window{1, 5, 1, 3}, window{2, 5, 1, 3}, "false:false"},
	}
	f, err := os.CreateTemp("", "review-nat-window-")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input strings.Builder
	for _, c := range cases {
		must(enc.Encode(c))
		x, y := c.X, c.Y
		fmt.Fprintln(&input, x.Storage, x.Start, x.End-x.Start, x.Size-x.Start, y.Storage, y.Start, y.End-y.Start, y.Size-y.Start)
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_NAT_WINDOW", f.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanNatWindow", "difftest/math/big/nat-window/testdata/window_test.go"))
	rows := check.LeanRows("godiff-math-big-nat-window", len(cases), strings.NewReader(input.String()))
	for i, row := range rows {
		if row != cases[i].Want {
			log.Fatalf("row %d gave %q, want %q", i, row, cases[i].Want)
		}
	}
	for _, m := range []struct {
		row   int
		wrong string
	}{
		{0, "true:true"}, {1, "false:false"}, {2, "true:false"}, {3, "true:false"},
		{4, "true:true"}, {5, "true:true"}, {6, "false:true"}, {6, "true:false"},
	} {
		if rows[m.row] == m.wrong {
			log.Fatalf("row %d accepted mutant %q", m.row, m.wrong)
		}
	}
	log.Print("seven literal slice windows passed with Go and Lean, rejecting eight wrong observations")
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
