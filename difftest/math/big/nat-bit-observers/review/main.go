package main

import (
	"encoding/gob"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Words [4]uint64
	N, I  int
	Want  string
}

func main() {
	const w = strconv.IntSize
	cases := []fixture{
		{[4]uint64{}, 0, 0, fmt.Sprintf("%d:0:0:0:0:0:0", w)},
		{[4]uint64{1, 0, 57, 91}, 0, w, fmt.Sprintf("%d:0:0:0:0:0:0", w-1)},
		{[4]uint64{1 << (w - 1)}, 1, w - 1, fmt.Sprintf("0:%d:%d:%d:1:1:0", w, w-1, w-1)},
		{[4]uint64{0, 8}, 2, w + 3, fmt.Sprintf("%d:%d:%d:%d:1:1:0", w, w+4, w+3, w+3)},
		{[4]uint64{0, 8}, 2, w + 4, fmt.Sprintf("%d:%d:%d:%d:1:0:1", w, w+4, w+3, w+3)},
		{[4]uint64{1, 1}, 2, w, fmt.Sprintf("%d:%d:0:0:0:1:1", w-1, w+1)},
		{[4]uint64{0, 0, 0, 3}, 4, 4*w + 1, fmt.Sprintf("%d:%d:%d:0:0:0:1", w, 3*w+2, 3*w)},
	}
	f, err := os.CreateTemp("", "review-nat-bit-observers-")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input strings.Builder
	for _, c := range cases {
		must(enc.Encode(c))
		fmt.Fprintln(&input, w, c.I, c.N, c.Words[0], c.Words[1], c.Words[2], c.Words[3])
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_NAT_BIT_OBSERVERS", f.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanNatBitObservers", "difftest/math/big/nat-bit-observers/testdata/observers_test.go"))
	rows := check.LeanRows("godiff-math-big-nat-bit-observers", len(cases), strings.NewReader(input.String()))
	for i, row := range rows {
		if row != cases[i].Want {
			log.Fatalf("row %d gave %q, want %q", i, row, cases[i].Want)
		}
	}
	for _, m := range []struct {
		row, field int
		wrong      string
	}{
		{0, 0, "0"}, {1, 1, "1"}, {3, 1, "4"}, {3, 2, "3"}, {3, 3, "3"}, {5, 4, "1"},
		{3, 5, "0"}, {3, 6, "1"}, {6, 6, "0"},
	} {
		if strings.Split(rows[m.row], ":")[m.field] == m.wrong {
			log.Fatalf("row %d field %d accepted %q", m.row, m.field, m.wrong)
		}
	}
	log.Print("seven literal bit-observer rows passed with Go and Lean, rejecting nine wrong observations")
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
