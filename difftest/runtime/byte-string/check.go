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
	Mode    int
	Scratch bool
	Input   []byte
	Want    string
}

func main() {
	f, err := os.CreateTemp("", "golean-runtime-byte-string-*.gob")
	must(err)
	defer os.Remove(f.Name())
	writer := bufio.NewWriter(f)
	enc := gob.NewEncoder(writer)
	compare := func(label string, rows []fixture) {
		var input bytes.Buffer
		for _, c := range rows {
			flag := 0
			if c.Scratch {
				flag = 1
			}
			fmt.Fprint(&input, c.Mode, " ", flag)
			for _, b := range c.Input {
				fmt.Fprint(&input, " ", b)
			}
			fmt.Fprintln(&input)
		}
		for i, got := range check.LeanRows("godiff-runtime-byte-string", len(rows), &input) {
			rows[i].Want = got
			must(enc.Encode(rows[i]))
		}
		fmt.Printf("%s: %d Lean rows\n", label, len(rows))
	}
	var fixed []fixture
	for mode := range 3 {
		for _, scratch := range []bool{false, true} {
			for i := range 256 {
				fixed = append(fixed, fixture{mode, scratch, []byte{byte(i)}, ""})
			}
			for _, length := range []int{0, 2, 31, 32, 33, 64, 127} {
				fixed = append(fixed, fixture{mode, scratch, bytes.Repeat([]byte{0xad}, length), ""})
			}
		}
	}
	compare("boundaries", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for block := range 4 {
			rows := make([]fixture, 5000)
			for i := range rows {
				data := make([]byte, rng.Intn(81))
				rng.Read(data)
				rows[i] = fixture{i % 3, rng.Intn(2) == 0, data, ""}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(writer.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_RUNTIME_BYTE_STRING", f.Name()))
	const dir = "difftest/runtime/byte-string/testdata/"
	must(check.TestInPackage("runtime", "TestGoLeanByteString", dir+"export_test.go", dir+"conversion_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
