package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math"
	"math/rand"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Subscript bool
	Value     uint64
	Text      string
	Want      string
}

func main() {
	var rows []fixture
	for i := range 256 {
		rows = append(rows, fixture{Text: string([]byte{byte(i)})})
	}
	fragments := []string{"", "#", "\x00", "GO", "₀", "₉", "ⁿ", "\u207f", "\u208a", "𝄞", "�", "\xff", "\xe2", "\x82", "\xc0\xaf", "\xed\xa0\x80"}
	for _, a := range fragments {
		for _, b := range fragments {
			for _, c := range fragments {
				rows = append(rows, fixture{Text: a + b + c})
			}
		}
	}
	for value := range uint64(1024) {
		rows = append(rows, fixture{Subscript: true, Value: value})
	}
	for power := uint64(10); ; power *= 10 {
		for _, value := range []uint64{power - 1, power, power + 1} {
			rows = append(rows, fixture{Subscript: true, Value: value})
		}
		if power > math.MaxUint64/10 {
			break
		}
	}
	rows = append(rows, fixture{Subscript: true, Value: math.MaxUint64})
	boundaries := len(rows)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for range 5000 {
			raw := make([]byte, rng.Intn(64))
			_, _ = rng.Read(raw)
			if rng.Intn(2) == 0 {
				raw = append(raw, []byte("₁₂₃")...)
			}
			rows = append(rows, fixture{Text: string(raw)}, fixture{Subscript: true, Value: rng.Uint64()})
		}
	}
	var wire bytes.Buffer
	for _, row := range rows {
		if row.Subscript {
			fmt.Fprintln(&wire, 1, row.Value)
		} else {
			fmt.Fprint(&wire, 0)
			for _, value := range []byte(row.Text) {
				fmt.Fprint(&wire, " ", value)
			}
			fmt.Fprintln(&wire)
		}
	}
	f, err := os.CreateTemp("", "golean-annotation-text-*.gob")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	must(enc.Encode(len(rows)))
	for i, got := range check.LeanRows("godiff-go-types-annotation-text", len(rows), &wire) {
		rows[i].Want = got
		must(enc.Encode(rows[i]))
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_ANNOTATION_TEXT", f.Name()))
	must(check.TestInPackage("go/types", "TestGoLeanAnnotationText", "difftest/go/types/annotation-text/testdata/annotation_test.go"))
	fmt.Printf("%d boundary and %d seeded annotation rows\n", boundaries, len(rows)-boundaries)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
