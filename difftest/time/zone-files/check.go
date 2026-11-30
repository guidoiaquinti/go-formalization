package main

import (
	"bufio"
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Mode, Size, Initial, Offset, Requested int
	Exists                                 bool
	Want                                   string
}

var small = []int{0, 1, 4, 17, 4095, 4096, 4097, 8197}

func boundaries() []fixture {
	var rows []fixture
	for _, size := range small {
		for _, exists := range []bool{true, false} {
			for _, initial := range []int{0, size, size + 1} {
				for _, offset := range []int{-size - 1, -size, -1, 0, 1, size, size + 1} {
					for _, requested := range []int{0, 1, 2, 32} {
						rows = append(rows, fixture{Size: size, Initial: initial, Offset: offset,
							Requested: requested, Exists: exists})
					}
				}
			}
			rows = append(rows, fixture{Mode: 1, Size: size, Exists: exists})
		}
	}
	for _, size := range []int{10485759, 10485760, 10485761} {
		rows = append(rows, fixture{Mode: 1, Size: size, Exists: true})
	}
	return rows
}

func main() {
	f, err := os.CreateTemp("", "golean-time-zone-files-*.gob")
	must(err)
	defer os.Remove(f.Name())
	writer := bufio.NewWriter(f)
	enc := gob.NewEncoder(writer)
	compare := func(label string, rows []fixture) {
		var input bytes.Buffer
		for _, c := range rows {
			exists := 0
			if c.Exists {
				exists = 1
			}
			fmt.Fprintln(&input, c.Mode, exists, c.Size, c.Initial, c.Offset, c.Requested)
		}
		for i, got := range check.LeanRows("godiff-time-zone-files", len(rows), &input) {
			rows[i].Want = got
			must(enc.Encode(rows[i]))
		}
		fmt.Printf("%s: %d Lean rows\n", label, len(rows))
	}
	compare("boundaries", boundaries())
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for block := range 4 {
			rows := make([]fixture, 5000)
			for i := range rows {
				size := small[rng.Intn(len(small))]
				center := []int{-size, 0, size}[rng.Intn(3)]
				rows[i] = fixture{Mode: rng.Intn(2), Size: size, Initial: rng.Intn(size + 17),
					Offset: center + rng.Intn(33) - 16, Requested: rng.Intn(129), Exists: rng.Intn(4) != 0}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(writer.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_TIME_ZONE_FILES", f.Name()))
	must(check.TestInPackage("time", "TestGoLeanZoneFiles",
		"difftest/time/zone-files/testdata/export_test.go", "difftest/time/zone-files/testdata/files_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
