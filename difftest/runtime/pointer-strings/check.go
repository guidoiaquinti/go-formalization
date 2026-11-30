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
	Mode, Explicit, Length int
	Present, CrossPage     bool
	Input                  []byte
	Wide                   []uint16
	Want                   string
}

func boundaries() []fixture {
	var out []fixture
	for _, payload := range [][]byte{{0}, {1, 0}, {0xff, 0, 1}, {1, 2, 3, 4, 5, 6, 0, 7}} {
		for _, cross := range []bool{false, true} {
			for _, explicit := range []int{0, 1, len(payload)} {
				for _, length := range []int{-7, 0, 1, len(payload)} {
					out = append(out, fixture{Present: true, CrossPage: cross, Input: payload, Explicit: explicit, Length: length})
				}
			}
		}
	}
	out = append(out, fixture{}, fixture{Length: -1})
	for _, wide := range [][]uint16{{0}, {65, 0}, {65, 0, 66}, {0x7ff, 0x800, 0xffff, 0}, {0xd800, 0xdc00, 0}} {
		out = append(out, fixture{Mode: 1, Present: true, Wide: wide})
	}
	return append(out, fixture{Mode: 1, Wide: []uint16{0}})
}

func sample(rng *rand.Rand, mode int) fixture {
	if mode == 0 {
		data := make([]byte, rng.Intn(80)+1)
		rng.Read(data)
		data[rng.Intn(len(data))] = 0
		length := rng.Intn(len(data) + 1)
		if rng.Intn(7) == 0 {
			length = -1 - rng.Intn(255)
		}
		return fixture{Present: true, Input: data, Explicit: rng.Intn(len(data) + 1), Length: length, CrossPage: rng.Intn(7) == 0}
	}
	data := make([]uint16, rng.Intn(48)+1)
	for i := range data {
		data[i] = uint16(rng.Uint32())
	}
	data[rng.Intn(len(data))] = 0
	return fixture{Mode: 1, Present: true, Wide: data}
}

func main() {
	f, err := os.CreateTemp("", "golean-runtime-pointer-strings-*.gob")
	must(err)
	defer os.Remove(f.Name())
	writer := bufio.NewWriter(f)
	enc := gob.NewEncoder(writer)
	compare := func(label string, rows []fixture) {
		var input bytes.Buffer
		for _, c := range rows {
			present := 0
			if c.Present {
				present = 1
			}
			fmt.Fprint(&input, c.Mode, " ", present)
			if c.Mode == 0 {
				fmt.Fprint(&input, " ", c.Explicit, " ", c.Length)
				for _, value := range c.Input {
					fmt.Fprint(&input, " ", value)
				}
			} else {
				for _, value := range c.Wide {
					fmt.Fprint(&input, " ", value)
				}
			}
			fmt.Fprintln(&input)
		}
		for i, got := range check.LeanRows("godiff-runtime-pointer-strings", len(rows), &input) {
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
				rows[i] = sample(rng, i%2)
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(writer.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_RUNTIME_POINTER_STRINGS", f.Name()))
	const dir = "difftest/runtime/pointer-strings/testdata/"
	must(check.TestInPackage("runtime", "TestGoLeanPointerStrings", dir+"export_test.go", dir+"strings_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
