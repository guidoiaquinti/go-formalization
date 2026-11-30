package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type witness struct {
	Op, List, Span, Variant uint8
	Left, Right             []uint8
	Want, Alternative       string
}

func main() {
	rows := []witness{
		{0, 1, 1, 0, []uint8{1, 3}, []uint8{2}, "- 0:0 2:2 3:0:1 0:0:2 0:1:1 0:0:0 0:0:0", "- 0:0 2:2 0:0:0 0:0:2 0:0:0 0:0:0 0:0:0"},
		{1, 2, 1, 3, []uint8{1}, nil, "true 1:1 0:5 0:0:1 0:0:0 0:0:0 0:0:0 0:0:0", "false 1:1 0:5 0:0:1 0:0:0 0:0:0 0:0:0 0:0:0"},
		{2, 1, 2, 0, nil, []uint8{2}, "true 0:0 2:2 0:0:0 0:0:2 0:0:0 0:0:0 0:0:0", "false 0:0 2:2 0:0:0 0:0:2 0:0:0 0:0:0 0:0:0"},
		{2, 1, 3, 1, nil, nil, "false 0:0 0:0 0:0:0 0:0:0 5:0:0 0:0:0 0:0:0", "true 0:0 0:0 0:0:0 0:0:0 5:0:0 0:0:0 0:0:0"},
		{3, 1, 4, 0, []uint8{1, 3}, []uint8{2}, "- 4:3 2:2 3:4:1 0:0:2 0:1:1 1:0:1 0:0:0", "- 4:3 2:2 3:0:1 0:0:2 0:1:1 1:0:1 0:0:0"},
		{4, 2, 4, 0, []uint8{1, 3}, []uint8{2}, "- 1:3 2:4 3:0:1 4:0:2 0:1:1 0:2:2 0:0:0", "- 1:3 2:4 3:0:1 0:0:2 0:1:1 0:2:2 0:0:0"},
		{5, 1, 3, 0, []uint8{1, 3, 5}, []uint8{2, 4}, "- 1:5 2:4 5:0:1 4:0:2 0:0:0 0:2:2 0:1:1", "- 1:5 2:4 5:0:1 4:0:2 5:1:1 0:2:2 0:1:1"},
		{6, 2, 1, 0, []uint8{1, 3}, []uint8{2, 4}, "- 0:0 1:4 3:0:2 4:3:2 2:1:2 0:2:2 0:0:0", "- 0:0 1:4 3:0:1 4:3:2 2:1:1 0:2:2 0:0:0"},
		{6, 1, 1, 3, []uint8{1}, nil, "- 1:1 0:5 0:0:1 0:0:0 0:0:0 0:0:0 0:0:0", "- 1:1 0:0 0:0:1 0:0:0 0:0:0 0:0:0 0:0:0"},
		{3, 1, 4, 1, nil, nil, "fatal error: mSpanList.insert", "- 4:4 0:0 0:0:0 0:0:0 0:0:0 0:0:1 0:0:0"},
		{4, 2, 4, 2, nil, nil, "fatal error: mSpanList.insertBack", "- 0:0 4:4 0:0:0 0:0:0 0:0:0 0:0:2 0:0:0"},
		{5, 1, 3, 0, nil, []uint8{3}, "fatal error: mSpanList.remove", "- 0:0 3:3 0:0:0 0:0:0 0:0:0 0:0:0 0:0:0"},
	}
	f, err := os.CreateTemp("", "golean-span-list-review-*.gob")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	must(enc.Encode(len(rows)))
	var wire bytes.Buffer
	for _, r := range rows {
		must(enc.Encode(r))
		fmt.Fprint(&wire, r.Op, " ", r.List, " ", r.Span, " ", r.Variant, " ", len(r.Left))
		for _, list := range [][]uint8{r.Left, r.Right} {
			for _, span := range list {
				fmt.Fprint(&wire, " ", span)
			}
		}
		fmt.Fprintln(&wire)
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_SPAN_LIST_REVIEW", f.Name()))
	const dir = "difftest/runtime/span-list/"
	must(check.TestInPackage("runtime", "TestGoLeanSpanListIndependent", dir+"testdata/export_test.go", dir+"review/testdata/list_test.go"))
	for i, got := range check.LeanRows("godiff-runtime-span-list", len(rows), &wire) {
		r := rows[i]
		if got != r.Want || got == r.Alternative {
			log.Fatalf("row %d: got %q, want %q, alternative %q", i, got, r.Want, r.Alternative)
		}
	}
	log.Printf("%d exact comparisons rejected %d alternate receipts", len(rows), len(rows))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
