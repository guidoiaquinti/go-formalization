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
	Fields [11]int
	Data   []byte
	Want   string
}

func indexedName(n, size int) []byte {
	return append([]byte(fmt.Sprintf("%d:", n)), bytes.Repeat([]byte{byte('a' + n%26)}, size)...)
}

func newCase(op, index, count, size, seed, mapping, extra int) fixture {
	oc := count + 3
	bc := count*(5+size) + 3
	depth := (op + index + 8) % 5
	sc := depth + extra%2
	if op == 8 && extra%5 == 0 {
		sc += 1025
	}
	c := fixture{Fields: [11]int{op, index, count, size, seed, mapping, oc, bc, depth, sc, extra % 2}}
	newName := indexedName(seed+max(index, 0), size)
	if op == 4 && extra%2 == 1 || op == 5 {
		switch extra % 7 {
		case 0, 1:
			c.Data = []byte(fmt.Sprintf("%q", newName))
		case 2:
			c.Data = []byte(`"\u0061"`)
		case 3:
			c.Data = []byte(`"\uD800"`)
		case 4:
			c.Data = []byte{'"'}
		case 5:
			c.Data = []byte(`""`)
		default:
			c.Data = []byte{'"', 0xff, '"'}
		}
	} else if extra%7 != 4 {
		c.Data = newName
	}
	return c
}

func main() {
	var cases []fixture
	for op := range 12 {
		for _, count := range []int{0, 1, 2, 63, 64, 65, 66} {
			for _, size := range []int{0, 1, 10, 15, 16, 17, 1020, 1021, 1022} {
				if size > 1000 && count > 2 {
					continue
				}
				for _, index := range []int{-1, 0, max(count-1, 0), count} {
					for mapping := range 2 {
						for extra := range 7 {
							cases = append(cases, newCase(op, index, count, size, 19, mapping, extra))
						}
					}
				}
			}
		}
	}
	for _, capOffsets := range []int{-1, 0, 63, 64, 65} {
		for _, capBytes := range []int{-1, 0, 1023, 1024, 1025} {
			cases = append(cases, fixture{Fields: [11]int{0, 0, 0, 0, 0, 1, capOffsets, capBytes, 0, -1, 0}})
		}
	}
	for _, capacity := range []int{-1, 0, 1023, 1024, 1025} {
		cases = append(cases, fixture{Fields: [11]int{8, 0, 0, 0, 0, 0, 20, 30, 0, capacity, 0}})
	}
	fixed := len(cases)
	for _, seed := range []int64{17, 2718, 65537} {
		r := rand.New(rand.NewSource(seed))
		for i := range 20_000 {
			count := r.Intn(19)
			size := r.Intn(12)
			if i%19 == 0 {
				count = r.Intn(70)
			}
			if i%31 == 0 {
				size = 60 + r.Intn(20)
			}
			c := newCase(i%12, r.Intn(count+3)-1, count, size, r.Intn(800), r.Intn(2), r.Intn(21))
			if i%17 == 0 && c.Fields[0] == 6 {
				c.Data = make([]byte, r.Intn(33))
				r.Read(c.Data)
			}
			cases = append(cases, c)
		}
	}
	f, err := os.CreateTemp("", "jsontext-namespace-*.gob")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	for start := 0; start < len(cases); start += 4000 {
		batch := cases[start:min(start+4000, len(cases))]
		var input bytes.Buffer
		for _, c := range batch {
			for i, v := range c.Fields {
				if i > 0 {
					input.WriteByte(' ')
				}
				fmt.Fprint(&input, v)
			}
			for _, v := range c.Data {
				fmt.Fprint(&input, " ", v)
			}
			input.WriteByte('\n')
		}
		for i, row := range check.LeanRows("godiff-jsontext-object-namespace", len(batch), &input) {
			batch[i].Want = row
			must(enc.Encode(batch[i]))
		}
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_JSONTEXT_NAMESPACE", f.Name()))
	must(check.TestInPackage("encoding/json/jsontext", "TestGoLeanObjectNamespace",
		"difftest/encoding/json/jsontext/object-namespace/testdata/namespace_test.go"))
	fmt.Printf("%d namespace observations, including %d boundaries and seeds 17, 2718, 65537\n", len(cases), fixed)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
