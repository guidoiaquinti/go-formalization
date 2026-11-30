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

type input struct {
	X, Y window
	Want string
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

func main() {
	f, err := os.CreateTemp("", "golean-nat-window-*")
	must(err)
	defer os.Remove(f.Name())
	encoder := gob.NewEncoder(f)
	var windows []window
	windows = append(windows, window{})
	for identity := 1; identity <= 2; identity++ {
		for size := 0; size <= 5; size++ {
			for start := 0; start <= size; start++ {
				for end := start; end <= size; end++ {
					windows = append(windows, window{identity, size, start, end})
				}
			}
		}
	}
	var rows []input
	var text strings.Builder
	for _, x := range windows {
		for _, y := range windows {
			if x.Storage != 0 && x.Storage == y.Storage && x.Size != y.Size {
				continue
			}
			sameArray := x.Storage != 0 && x.Storage == y.Storage
			alias := sameArray && x.Start != x.Size && y.Start != y.Size
			same := sameArray && x.Start != x.End && x.Start == y.Start && x.End == y.End
			rows = append(rows, input{x, y, fmt.Sprintf("%t:%t", alias, same)})
			fmt.Fprintln(&text, x.Storage, x.Start, x.End-x.Start, x.Size-x.Start,
				y.Storage, y.Start, y.End-y.Start, y.Size-y.Start)
		}
	}
	for i, got := range check.LeanRows("godiff-math-big-nat-window", len(rows), strings.NewReader(text.String())) {
		if got != rows[i].Want {
			log.Fatalf("%+v got %q", rows[i], got)
		}
		must(encoder.Encode(rows[i]))
	}
	fmt.Printf("%d exhaustive finite slice-window configurations\n", len(rows))
	must(f.Close())
	must(os.Setenv("GOLEAN_NAT_WINDOW", f.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanNatWindow", "difftest/math/big/nat-window/testdata/window_test.go"))
}
