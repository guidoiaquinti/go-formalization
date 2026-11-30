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
	Kind, Length, Mode, Iface int
	Named                     bool
	Bytes, Want               string
}

func main() {
	f, err := os.CreateTemp("", "go-lean-value-meta-*.gob")
	must(err)
	defer os.Remove(f.Name())
	writer := bufio.NewWriter(f)
	enc := gob.NewEncoder(writer)
	bit := func(b bool) int {
		if b {
			return 1
		}
		return 0
	}
	compare := func(label string, rows []row) {
		var wire bytes.Buffer
		for _, r := range rows {
			zero := r.Mode == 0 || (r.Kind == 13 || r.Kind == 14) && r.Mode == 2
			methods := max(0, r.Iface-1)
			fmt.Fprint(&wire, r.Kind, " ", r.Length, " ", bit(zero), " ", bit(r.Mode == 0), " ", bit(r.Named), " ", methods)
			for _, b := range []byte(r.Bytes) {
				fmt.Fprint(&wire, " ", b)
			}
			fmt.Fprintln(&wire)
		}
		for i, got := range check.LeanRows("godiff-jsonv2-value-meta", len(rows), &wire) {
			rows[i].Want = got
			must(enc.Encode(rows[i]))
		}
		fmt.Printf("%s: %d JSON reflected value cases\n", label, len(rows))
	}
	var fixed []row
	for k := 1; k <= 26; k++ {
		for _, size := range []int{0, 1, 2, 31} {
			for mode := range 4 {
				for iface := range 4 {
					for _, named := range []bool{false, true} {
						fixed = append(fixed, row{Kind: k, Length: size, Mode: mode, Iface: iface, Named: named, Bytes: "a\x00\xff😀"})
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
				b := make([]byte, rng.Intn(25))
				rng.Read(b)
				rows[i] = row{Kind: 1 + rng.Intn(26), Length: rng.Intn(32), Mode: rng.Intn(4), Iface: rng.Intn(4), Named: rng.Intn(2) == 1, Bytes: string(b)}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(writer.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_JSONV2_VALUE_META", f.Name()))
	must(os.Unsetenv("GOLEAN_JSONV2_VALUE_META_COUNT"))
	must(check.TestInPackage("encoding/json/v2", "TestGoLeanValueMeta", "difftest/encoding/json/v2/value-meta/testdata/meta_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
