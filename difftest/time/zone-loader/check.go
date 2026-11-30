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
	Mode, Env, First, Second, Embedded int
	Name, Want                         string
}

const fixtureName = "GoLeanRegion/UniqueZone"
const shippedName = "Etc/UTC"

func boundaries() []fixture {
	var rows []fixture
	for mode := range 2 {
		for env := range 4 {
			for first := range 4 {
				for second := range 4 {
					for embedded := range 5 {
						for _, name := range []string{fixtureName, shippedName} {
							rows = append(rows, fixture{mode, env, first, second, embedded, name, ""})
						}
					}
				}
			}
		}
	}
	for _, name := range []string{"", "UTC", "Local", "/zone", "\\zone", "a..b"} {
		rows = append(rows, fixture{1, 3, 3, 3, 3, name, ""})
	}
	for _, token := range []int{0, 1, 17, 101} {
		rows = append(rows, fixture{Mode: 2, Embedded: token, Name: fixtureName})
	}
	return rows
}

func main() {
	f, err := os.CreateTemp("", "golean-time-zone-loader-*.gob")
	must(err)
	defer os.Remove(f.Name())
	writer := bufio.NewWriter(f)
	enc := gob.NewEncoder(writer)
	compare := func(label string, rows []fixture) {
		var input bytes.Buffer
		for _, c := range rows {
			shipped := 0
			if c.Name == shippedName {
				shipped = 1
			}
			fmt.Fprint(&input, c.Mode, " ", c.Env, " ", c.First, " ", c.Second, " ", c.Embedded, " ", shipped)
			for _, b := range []byte(c.Name) {
				fmt.Fprint(&input, " ", b)
			}
			fmt.Fprintln(&input)
		}
		for i, got := range check.LeanRows("godiff-time-zone-loader", len(rows), &input) {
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
				names := []string{fixtureName, shippedName}
				c := fixture{Mode: rng.Intn(3), Env: rng.Intn(4), First: rng.Intn(4),
					Second: rng.Intn(4), Embedded: rng.Intn(5), Name: names[rng.Intn(len(names))]}
				if c.Mode == 2 {
					c.Embedded = rng.Intn(65536)
				}
				rows[i] = c
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(writer.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_TIME_ZONE_LOADER", f.Name()))
	must(check.TestInPackage("time", "TestGoLeanZoneLoader", "difftest/time/zone-loader/testdata/export_test.go",
		"difftest/time/zone-loader/testdata/loader_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
