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
	Present, Enable      bool
	ByteLimit            int64
	DepthLimit           int
	Indent, IndentPrefix string
	Want                 string
}

func bit(value bool) int {
	if value {
		return 1
	}
	return 0
}

func main() {
	var cases []fixture
	for _, present := range []bool{false, true} {
		for _, enable := range []bool{false, true} {
			for _, limit := range []int64{math.MinInt64, -1, 0, 1, math.MaxInt64} {
				for _, depth := range []int{math.MinInt, -1, 0, 1, math.MaxInt} {
					for _, indent := range []string{"", "\t", " ", "x\xff"} {
						cases = append(cases, fixture{Present: present, Enable: enable, ByteLimit: limit,
							DepthLimit: depth, Indent: indent, IndentPrefix: ":" + indent})
					}
				}
			}
		}
	}
	fixed := len(cases)
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		text := func() string {
			raw := make([]byte, random.Intn(13))
			random.Read(raw)
			return string(raw)
		}
		for i := range 20_000 {
			cases = append(cases, fixture{Present: i%2 == 0, Enable: i%4 < 2, ByteLimit: int64(random.Uint64()),
				DepthLimit: int(random.Uint64()), Indent: text(), IndentPrefix: text()})
		}
	}
	var input bytes.Buffer
	for _, c := range cases {
		fmt.Fprint(&input, bit(c.Present), " ", bit(c.Enable), " ", c.ByteLimit, " ", c.DepthLimit, " ", len(c.Indent))
		for _, field := range []string{c.Indent, c.IndentPrefix} {
			for i := range len(field) {
				fmt.Fprint(&input, " ", field[i])
			}
		}
		input.WriteByte('\n')
	}
	file, err := os.CreateTemp("", "golean-jsonopts-markers")
	must(err)
	defer os.Remove(file.Name())
	defer file.Close()
	encoder := gob.NewEncoder(file)
	for i, lean := range check.LeanRows("godiff-jsonopts-markers", len(cases), &input) {
		c := cases[i]
		c.Want = fmt.Sprintf("ok ok ok ok ok true true %t panic", c.Enable)
		if lean != c.Want {
			log.Fatalf("case %+v: Lean got %q", c, lean)
		}
		must(encoder.Encode(c))
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_JSONOPTS_MARKERS", file.Name()))
	must(check.TestInPackage("encoding/json/internal/jsonopts", "TestGoLeanOptionMarkers",
		"difftest/encoding/json/internal/jsonopts/markers/testdata/markers_test.go"))
	fmt.Printf("%d marker cases agree, including %d boundaries and seeds 17, 2718, 65537\n", len(cases), fixed)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
