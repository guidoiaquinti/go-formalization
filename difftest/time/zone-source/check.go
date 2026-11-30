package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"os"
	"runtime"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Raw  []byte
	Want string
}

func main() {
	f, err := os.CreateTemp("", "golean-zone-source-*")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	regular := 1
	if runtime.GOOS == "android" || runtime.GOOS == "ios" {
		regular = 0
	}
	compare := func(label string, raw [][]byte) {
		var input bytes.Buffer
		for _, r := range raw {
			fmt.Fprint(&input, regular)
			for _, b := range r {
				fmt.Fprint(&input, " ", b)
			}
			fmt.Fprintln(&input)
		}
		for i, want := range check.LeanRows("godiff-time-zone-source", len(raw), &input) {
			must(enc.Encode(fixture{Raw: raw[i], Want: want}))
		}
		fmt.Printf("zone source %s: %d rows\n", label, len(raw))
	}
	fixed := [][]byte{nil, []byte("zone"), []byte("root/"), []byte("zone...name")}
	for a := range 256 {
		fixed = append(fixed, []byte{byte(a)}, []byte{'.', byte(a), '.'}, []byte{byte(a), '.', '.'}, []byte{'.', '.', byte(a)})
	}
	compare("fixed", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for block := range 4 {
			rows := make([][]byte, 5000)
			for i := range rows {
				raw := make([]byte, rng.Intn(96))
				rng.Read(raw)
				if i%2 == 0 && len(raw) >= 2 {
					j := rng.Intn(len(raw) - 1)
					raw[j], raw[j+1] = '.', '.'
				}
				rows[i] = raw
			}
			compare(fmt.Sprintf("%d/%d", seed, block), rows)
		}
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_TIME_ZONE_SOURCE", f.Name()))
	must(check.TestInPackage("time", "TestGoLeanZoneSource", "difftest/time/zone-source/testdata/export_test.go", "difftest/time/zone-source/testdata/source_test.go"))
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
