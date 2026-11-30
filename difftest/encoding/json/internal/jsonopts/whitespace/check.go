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

type options struct {
	Flags          [3]int
	IndentPresent  bool
	Indent, Prefix string
}

type row struct {
	A, B options
	Want string
}

func main() {
	f, err := os.CreateTemp("", "golean-jsonopts-whitespace-*.gob")
	must(err)
	defer os.Remove(f.Name())
	writer := bufio.NewWriter(f)
	enc := gob.NewEncoder(writer)
	compare := func(label string, samples []row) {
		var wire bytes.Buffer
		for _, r := range samples {
			fmt.Fprint(&wire, 0)
			for _, o := range []options{r.A, r.B} {
				present := 0
				if o.IndentPresent {
					present = 1
				}
				fmt.Fprint(&wire, " -2 ", o.Flags[0], " ", o.Flags[1], " ", o.Flags[2], " ", present)
				for _, s := range []string{o.Indent, o.Prefix} {
					fmt.Fprint(&wire, " -2")
					for _, b := range []byte(s) {
						fmt.Fprint(&wire, " ", b)
					}
				}
			}
			fmt.Fprintln(&wire)
		}
		for i, result := range check.LeanRows("godiff-jsonopts-whitespace", len(samples), &wire) {
			samples[i].Want = result
			must(enc.Encode(samples[i]))
		}
		fmt.Printf("%s: %d JSON whitespace options cases\n", label, len(samples))
	}
	var boundaries []row
	makeOptions := func(mask int, present bool, indent, prefix string) options {
		return options{Flags: [3]int{mask % 3, mask / 3 % 3, mask / 9 % 3}, IndentPresent: present, Indent: indent, Prefix: prefix}
	}
	for a := range 27 {
		for b := range 27 {
			for _, present := range []bool{false, true} {
				for _, stringsEqual := range []bool{false, true} {
					left := makeOptions(a, present, "\xff\t", "\x00")
					right := makeOptions(b, !present, "", " ")
					if stringsEqual {
						right.Indent, right.Prefix = left.Indent, left.Prefix
					}
					boundaries = append(boundaries, row{A: left, B: right})
				}
			}
		}
	}
	compare("boundaries", boundaries)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		opaque := func() string {
			b := make([]byte, rng.Intn(12))
			rng.Read(b)
			return string(b)
		}
		for block := range 4 {
			rows := make([]row, 5000)
			for i := range rows {
				left := makeOptions(rng.Intn(27), rng.Intn(2) == 1, opaque(), opaque())
				right := left
				switch i % 5 {
				case 0:
					right.Flags[rng.Intn(3)] = rng.Intn(3)
				case 1:
					right.Indent = opaque()
				case 2:
					right.Prefix = opaque()
				case 3:
					right.IndentPresent = !right.IndentPresent
				case 4:
					right = makeOptions(rng.Intn(27), rng.Intn(2) == 1, opaque(), opaque())
				}
				rows[i] = row{A: left, B: right}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(writer.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_JSONOPTS_WHITESPACE", f.Name()))
	must(check.TestInPackage("encoding/json/internal/jsonopts", "TestGoLeanWhitespaceOptions", "difftest/encoding/json/internal/jsonopts/whitespace/testdata/whitespace_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
