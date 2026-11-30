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

type row struct {
	ID, Dynamic, MapMode, True, False int
	Want                              string
}

func seen(yes, no []int) string {
	var bits [28]byte
	for i := range bits {
		bits[i] = '-'
	}
	for _, i := range yes {
		bits[i] = '1'
	}
	for _, i := range no {
		bits[i] = '0'
	}
	return string(bits[:])
}

func main() {
	rows := []struct {
		row
		reject string
	}{
		{row{ID: 1, Want: "true|ok|-"}, "false|unadorned|-"},
		{row{ID: 2, Want: "false|unadorned|-"}, "true|ok|-"},
		{row{ID: 14, Dynamic: 1, Want: "true|ok|-"}, "false|empty|-"},
		{row{ID: 14, Want: "true|empty|-"}, "true|incomparable|-"},
		{row{ID: 21, Dynamic: 1, Want: "false|empty|-"}, "true|ok|-"},
		{row{ID: 19, Dynamic: 1, Want: "false|incomparable|-"}, "true|ok|-"},
		{row{ID: 22, MapMode: 1, Want: "true|ok|" + seen([]int{22}, nil)}, "false|incomparable|" + seen([]int{22}, nil)},
		{row{ID: 10, MapMode: 1, Want: "false|field:3|" + seen([]int{10, 0, 3}, nil)}, "false|unadorned|" + seen([]int{10, 0, 3}, nil)},
		{row{ID: 17, MapMode: 1, Want: "false|field:3|" + seen([]int{17, 0, 3}, nil)}, "false|field:3|" + seen([]int{10, 0, 3}, nil)},
		{row{ID: 11, MapMode: 1, Want: "false|field:3|" + seen([]int{11, 3}, nil)}, "false|field:3|" + seen([]int{11, 3, 0}, nil)},
		{row{ID: 27, MapMode: 1, Want: "false|array:27|" + seen([]int{27, 18}, nil)}, "false|array:18|" + seen([]int{27, 3}, nil)},
		{row{ID: 27, MapMode: 1, True: 1 << 18, Want: "false|ok|" + seen([]int{27, 18}, nil)}, "false|array:27|" + seen([]int{27, 18}, nil)},
		{row{ID: 27, MapMode: 1, False: 1 << 18, Want: "false|array:27|" + seen([]int{27, 18}, nil)}, "false|ok|" + seen([]int{27}, []int{18})},
		{row{ID: 23, Dynamic: 1, Want: "true|ok|-"}, "false|array:23|-"},
		{row{ID: 23, Want: "true|array:23|-"}, "true|incomparable|-"},
	}
	f, err := os.CreateTemp("", "golean-comparability-review-*.gob")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	must(enc.Encode(len(rows)))
	var input bytes.Buffer
	for _, r := range rows {
		must(enc.Encode(r.row))
		fmt.Fprintln(&input, r.ID, r.Dynamic, r.MapMode, r.True, r.False)
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_COMPARABILITY", f.Name()))
	must(os.Setenv("GOLEAN_COMPARABILITY_COUNT", strconv.Itoa(len(rows))))
	must(check.TestInPackage("go/types", "TestGoLeanComparability", "difftest/go/types/comparability/testdata/compare_test.go"))
	for i, got := range check.LeanRows("godiff-go-types-comparability", len(rows), &input) {
		r := rows[i]
		if got != r.Want || got == r.reject {
			log.Fatalf("row %d: Lean %q, want %q, reject %q", i, got, r.Want, r.reject)
		}
	}
	fmt.Printf("%d literal comparability controls rejected %d altered outcomes\n", len(rows), len(rows))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
