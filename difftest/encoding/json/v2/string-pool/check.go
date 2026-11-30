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

type row struct {
	Cap, Len, Need, Cold, Nil, Tag int
	Want                           string
}

func main() {
	f, err := os.CreateTemp("", "go-lean-jsonv2-string-pool-*.gob")
	must(err)
	defer os.Remove(f.Name())
	writer := bufio.NewWriter(f)
	enc := gob.NewEncoder(writer)
	compare := func(label string, rows []row) {
		var wire bytes.Buffer
		for _, r := range rows {
			fmt.Fprintln(&wire, r.Cap, r.Len, r.Need, r.Cold, r.Nil, r.Tag)
		}
		for i, got := range check.LeanRows("godiff-jsonv2-string-pool", len(rows), &wire) {
			rows[i].Want = got
			must(enc.Encode(rows[i]))
		}
		fmt.Printf("%s: %d string pool cases\n", label, len(rows))
	}
	var fixed []row
	for _, cap := range []int{0, 1, 2, 19, 1023, 1024, 1025} {
		for _, length := range []int{0, cap / 2, cap} {
			for _, need := range []int{0, 1, cap / 2, cap, cap + 1} {
				for cold := range 2 {
					for tag := range 2 {
						nilSlice := 0
						if cap == 0 && tag == 0 {
							nilSlice = 1
						}
						fixed = append(fixed, row{Cap: cap, Len: length, Need: need, Cold: cold, Nil: nilSlice, Tag: tag})
					}
				}
			}
		}
	}
	compare("boundaries", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for block := range 4 {
			rows := make([]row, 5000)
			for i := range rows {
				cap := rng.Intn(33)
				if i%500 == 0 {
					cap = 1020 + rng.Intn(11)
				}
				nilSlice := 0
				if cap == 0 && i%2 == 0 {
					nilSlice = 1
				}
				rows[i] = row{Cap: cap, Len: rng.Intn(cap + 1), Need: rng.Intn(cap + 5), Cold: rng.Intn(2), Nil: nilSlice, Tag: rng.Intn(31)}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(writer.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_JSONV2_STRING_POOL", f.Name()))
	must(check.TestInPackage("encoding/json/v2", "TestGoLeanStringPool", "difftest/encoding/json/v2/string-pool/testdata/pool_test.go"))
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
