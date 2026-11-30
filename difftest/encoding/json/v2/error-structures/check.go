package main

import (
	"bufio"
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"os"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type row struct {
	Mode, Underlying         int
	Offset, InnerOffset      int64
	HasName                  bool
	Outer, Inner, Name, Want string
}

func main() {
	f, err := os.CreateTemp("", "go-lean-jsonv2-error-structures-*.gob")
	must(err)
	defer os.Remove(f.Name())
	writer := bufio.NewWriter(f)
	enc := gob.NewEncoder(writer)
	compare := func(label string, rows []row) {
		var wire bytes.Buffer
		for _, r := range rows {
			hasName := 0
			if r.HasName {
				hasName = 1
			}
			fmt.Fprint(&wire, r.Mode, " ", r.Offset, " ", r.InnerOffset, " ", hasName, " ", r.Underlying)
			for _, s := range []string{r.Outer, r.Inner, r.Name} {
				fmt.Fprint(&wire, " -2")
				for _, b := range []byte(s) {
					fmt.Fprint(&wire, " ", b)
				}
			}
			fmt.Fprintln(&wire)
		}
		for i, got := range check.LeanRows("godiff-jsonv2-error-structures", len(rows), &wire) {
			rows[i].Want = got
			must(enc.Encode(rows[i]))
		}
		fmt.Printf("%s: %d JSON error structure cases\n", label, len(rows))
	}
	var fixed []row
	edges := []int64{0, -1, 1, 1<<63 - 1, -1 << 63}
	for mode := range 4 {
		for _, a := range edges {
			for _, b := range edges {
				for _, name := range []string{"", "a/b", "~0~1", "\x00", "😀", "\n"} {
					for _, hasName := range []bool{false, true} {
						fixed = append(fixed, row{Mode: mode, Underlying: len(name) % 3, Offset: a, InnerOffset: b, HasName: hasName, Outer: "/foo", Inner: "/0/bar", Name: name})
					}
				}
			}
		}
	}
	compare("boundaries", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		opaque := func() string {
			b := make([]byte, rng.Intn(22))
			rng.Read(b)
			return string(b)
		}
		for block := range 4 {
			rows := make([]row, 5000)
			for i := range rows {
				name := strings.ToValidUTF8(opaque(), "\ufffd")
				if i%4 == 0 {
					name += "/~"
				}
				rows[i] = row{Mode: rng.Intn(4), Underlying: rng.Intn(3), Offset: int64(rng.Uint64()), InnerOffset: int64(rng.Uint64()), HasName: rng.Intn(2) == 1, Outer: opaque(), Inner: opaque(), Name: name}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(writer.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_JSONV2_ERROR_STRUCTURES", f.Name()))
	must(os.Unsetenv("GOLEAN_JSONV2_ERROR_STRUCTURES_COUNT"))
	must(check.TestInPackage("encoding/json/v2", "TestGoLeanErrorStructures", "difftest/encoding/json/v2/error-structures/testdata/error_structures_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
