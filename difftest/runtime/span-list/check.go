package main

import (
	"bufio"
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Op, List, Span, Variant uint8
	Left, Right             []uint8
	Want                    string
}

func main() {
	var rows []fixture
	var visit func([]uint8, uint8)
	visit = func(order []uint8, used uint8) {
		for split := 0; split <= len(order); split++ {
			left := append([]uint8(nil), order[:split]...)
			right := append([]uint8(nil), order[split:]...)
			add := func(op, list, span uint8) {
				rows = append(rows, fixture{Op: op, List: list, Span: span, Left: left, Right: right})
			}
			for list := uint8(1); list <= 2; list++ {
				add(0, list, 0)
				add(1, list, 0)
				add(6, list, 0)
				for id := uint8(1); id <= 5; id++ {
					if used&(1<<id) == 0 {
						add(3, list, id)
						add(4, list, id)
					}
				}
			}
			for id := uint8(1); id <= 5; id++ {
				add(2, 1, id)
			}
			for _, id := range left {
				add(5, 1, id)
			}
			for _, id := range right {
				add(5, 2, id)
			}
		}
		for id := uint8(1); id <= 5; id++ {
			if used&(1<<id) == 0 {
				visit(append(order, id), used|(1<<id))
			}
		}
	}
	visit(nil, 0)
	rows = append(rows,
		fixture{Op: 1, List: 2, Variant: 3},
		fixture{Op: 0, List: 2, Variant: 3},
		fixture{Op: 2, List: 1, Span: 1, Variant: 1},
		fixture{Op: 2, List: 1, Span: 1, Variant: 2},
		fixture{Op: 3, List: 1, Span: 1, Variant: 1},
		fixture{Op: 3, List: 1, Span: 1, Variant: 2},
		fixture{Op: 3, List: 1, Span: 1, Left: []uint8{1}},
		fixture{Op: 4, List: 1, Span: 1, Variant: 1},
		fixture{Op: 4, List: 1, Span: 1, Variant: 2},
		fixture{Op: 4, List: 1, Span: 1, Right: []uint8{1}},
		fixture{Op: 5, List: 1, Span: 1},
		fixture{Op: 5, List: 1, Span: 1, Right: []uint8{1}},
	)
	f, err := os.CreateTemp("", "golean-span-list-*.gob")
	must(err)
	defer os.Remove(f.Name())
	w := bufio.NewWriter(f)
	enc := gob.NewEncoder(w)
	must(enc.Encode(len(rows)))
	const batch = 3000
	for start := 0; start < len(rows); start += batch {
		part := rows[start:min(start+batch, len(rows))]
		var input bytes.Buffer
		for _, row := range part {
			fmt.Fprint(&input, row.Op, " ", row.List, " ", row.Span, " ", row.Variant, " ", len(row.Left))
			for _, seq := range [][]uint8{row.Left, row.Right} {
				for _, id := range seq {
					fmt.Fprint(&input, " ", id)
				}
			}
			fmt.Fprintln(&input)
		}
		for i, got := range check.LeanRows("godiff-runtime-span-list", len(part), &input) {
			part[i].Want = got
			must(enc.Encode(part[i]))
		}
	}
	must(w.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_SPAN_LIST_ROWS", f.Name()))
	must(os.Unsetenv("GOLEAN_SPAN_LIST_FATAL_ROW"))
	const dir = "difftest/runtime/span-list/testdata/"
	must(check.TestInPackage("runtime", "TestGoLeanSpanList", dir+"export_test.go", dir+"list_test.go"))
	fmt.Printf("%d exhaustive span-list fixtures\n", len(rows))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
