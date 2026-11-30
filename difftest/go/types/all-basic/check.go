package main

import (
	"bufio"
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Mode, Left, Right, Mask int
	Want                    string
}

func shared(info, mask int) bool {
	for range 7 {
		if info%2 == 1 && mask%2 == 1 {
			return true
		}
		info /= 2
		mask /= 2
	}
	return false
}

func (r fixture) expected() string {
	parts := make([]string, 0, 8)
	for _, mask := range []int{r.Mask, 1, 2, 4, 26, 32, 42, 58} {
		matches := false
		switch r.Mode {
		case 0, 1, 2, 6:
			matches = shared(r.Left, mask)
		case 7, 8:
			matches = shared(r.Left, mask) && shared(r.Right, mask)
		case 11, 12:
			parts = append(parts, "panic")
			continue
		case 13:
			matches = shared(2, mask) && shared(32, mask)
		}
		parts = append(parts, strconv.FormatBool(matches))
	}
	return strings.Join(parts, "|")
}

func main() {
	f, err := os.CreateTemp("", "golean-types-all-basic-*.gob")
	must(err)
	defer os.Remove(f.Name())
	writer := bufio.NewWriter(f)
	enc := gob.NewEncoder(writer)
	count := 0
	for mode := range 14 {
		var input bytes.Buffer
		var wants []string
		add := func(row fixture) {
			row.Want = row.expected()
			wants = append(wants, row.Want)
			must(enc.Encode(row))
			fmt.Fprintln(&input, row.Mode, row.Left, row.Right, row.Mask)
		}
		switch mode {
		case 0, 1, 2, 6:
			for left := range 128 {
				for mask := range 128 {
					add(fixture{Mode: mode, Left: left, Mask: mask})
				}
			}
		case 7, 8:
			for left := range 128 {
				for right := range 128 {
					add(fixture{Mode: mode, Left: left, Right: right, Mask: (left + 3*right) % 128})
				}
			}
		default:
			for mask := range 128 {
				add(fixture{Mode: mode, Left: 127, Mask: mask})
			}
		}
		for i, got := range check.LeanRows("godiff-go-types-all-basic", len(wants), &input) {
			if got != wants[i] {
				log.Fatalf("mode %d row %d: Lean %q, want %q", mode, i, got, wants[i])
			}
		}
		count += len(wants)
	}
	must(writer.Flush())
	must(f.Close())
	fmt.Printf("%d exhaustive Lean allBasic receipts\n", count)
	must(os.Setenv("GOLEAN_ALL_BASIC", f.Name()))
	must(check.TestInPackage("go/types", "TestGoLeanAllBasic", "difftest/go/types/all-basic/testdata/all_basic_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
