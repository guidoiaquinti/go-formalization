package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"math"
	"os"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Table bool
	Words []uint64
	Want  string
}

func pair(exp, norm string) string { return exp + "|" + norm + "|" + exp + "|" + norm }

func main() {
	const half = 1 << 52
	const max = (1 << 53) - 1
	cases := []fixture{
		{Words: nil, Want: pair("source:1", "source:1")},
		{Words: []uint64{2<<32 | 1}, Want: pair("4448103643048050688:1", "4460596942166032384:1")},
		{Words: []uint64{1 << 32, 0}, Want: pair("0:2", "0:2")},
		{Words: []uint64{(2 << 32) - 1, max, 0}, Want: pair("0:3", "0:3")},
		{Words: []uint64{0xffffffff, half, half}, Want: pair("4620912917149057376:2", "13699303993858064384:1")},
		{Words: []uint64{0x80000000, half, half}, Want: pair("4616582060490883072:1", "13838759930384938369:3")},
	}
	fastExp := math.Float64bits(float64(float32(2.4409617e-11)))
	fastNorm := math.Float64bits(float64(float32(1.6897518e-10)))
	if cases[1].Want != pair(fmt.Sprintf("%d:1", fastExp), fmt.Sprintf("%d:1", fastNorm)) {
		log.Fatal("fast-path literals disagree with the third strip scales")
	}
	for _, profile := range []int{0, 1, 2} {
		var input bytes.Buffer
		for _, c := range cases {
			fmt.Fprintf(&input, "1 %d", profile)
			for _, w := range c.Words {
				fmt.Fprint(&input, " ", w)
			}
			fmt.Fprintln(&input)
		}
		for i, got := range check.LeanRows("godiff-rand-v2-ziggurat", len(cases), &input) {
			if got != cases[i].Want {
				log.Fatalf("profile %d row %d: got %q, want %q", profile, i, got, cases[i].Want)
			}
			fields := strings.Split(got, "|")
			switch i {
			case 1:
				if fields[2] == fields[1] || fields[3] == fields[0] {
					log.Fatal("using the other sampler in a global wrapper survived")
				}
			case 3:
				for j, got := range fields {
					if strings.HasSuffix(got, ":2") {
						log.Fatalf("declaration %d accepted without retry", j)
					}
				}
			case 4:
				noTail := fmt.Sprintf("%d:1", math.Float64bits(float64(0xffffffff)*float64(float32(2.0249555e-09))))
				if fields[0] == noTail || fields[2] == noTail {
					log.Fatal("exponential no-tail mutation survived")
				}
			case 5:
				positive := fmt.Sprintf("%d:3", uint64(13838759930384938369)&^(1<<63))
				if fields[1] == positive || fields[3] == positive {
					log.Fatal("normal tail sign mutation survived")
				}
			}
		}
	}
	file, err := os.CreateTemp("", "golean-ziggurat-review-*.gob")
	must(err)
	defer os.Remove(file.Name())
	encoder := gob.NewEncoder(file)
	table := check.LeanRows("godiff-rand-v2-ziggurat", 1, strings.NewReader("0 0\n"))[0]
	must(encoder.Encode(fixture{Table: true, Want: table}))
	for _, c := range cases {
		must(encoder.Encode(c))
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_ZIGGURAT", file.Name()))
	must(check.TestInPackage("math/rand/v2", "TestGoLeanZiggurat", "difftest/math/rand/v2/ziggurat/testdata/ziggurat_test.go"))
	fmt.Println("Six native rows and six Lean rows per profile passed; first-pass acceptance, omitted exponential tail and omitted normal sign rejected for method and global calls.")
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
