package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Old, Current, Length1, Salt1, Length2, Salt2, Status int
	Want                                                 string
}

func main() {
	var cases []fixture
	presets := []int{0, 1, 2, 17, 18, 1023, 1024, 32767, 32768, 32769, 32771}
	for old := range 3 {
		for current := range 3 {
			for i, a := range presets {
				for j, b := range presets {
					cases = append(cases, fixture{Old: old, Current: current, Length1: a, Salt1: 41,
						Length2: b, Salt2: 211, Status: (i + j) % 5})
				}
			}
		}
	}
	fixed := len(cases)
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for range 20_000 {
			cases = append(cases, fixture{Old: random.Intn(3), Current: random.Intn(3), Length1: random.Intn(500),
				Length2: random.Intn(500), Salt1: random.Intn(256), Salt2: random.Intn(256), Status: random.Intn(5)})
		}
	}
	var input bytes.Buffer
	for _, c := range cases {
		fmt.Fprintf(&input, "%d %d %d %d %d %d %d\n", c.Old, c.Current, c.Length1, c.Salt1, c.Length2, c.Salt2, c.Status)
	}
	file, err := os.CreateTemp("", "golean-flate-reader-lifecycle")
	must(err)
	defer os.Remove(file.Name())
	defer file.Close()
	encoder := gob.NewEncoder(file)
	for i, lean := range check.LeanRows("godiff-flate-reader-lifecycle", len(cases), &input) {
		c := cases[i]
		c.Want = lean
		must(encoder.Encode(c))
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_READER_LIFECYCLE", file.Name()))
	must(check.TestInPackage("compress/flate", "TestGoLeanReaderLifecycle",
		"difftest/compress/flate/reader-lifecycle/testdata/reader_lifecycle_test.go"))
	fmt.Printf("%d reader lifecycle cases agree, including %d boundaries and seeds 17, 2718, 65537\n", len(cases), fixed)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
