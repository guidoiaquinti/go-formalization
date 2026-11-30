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
	Lo, Hi             uint32
	Enabled            bool
	Current, Old, Want string
}

func main() {
	f, err := os.CreateTemp("", "go-lean-jsonv2-intern-*.gob")
	must(err)
	defer os.Remove(f.Name())
	writer := bufio.NewWriter(f)
	enc := gob.NewEncoder(writer)
	compare := func(label string, rows []row) {
		var wire bytes.Buffer
		for _, r := range rows {
			enabled := 0
			if r.Enabled {
				enabled = 1
			}
			fmt.Fprint(&wire, r.Lo, " ", r.Hi, " ", enabled)
			for _, s := range []string{r.Current, r.Old} {
				fmt.Fprint(&wire, " -2")
				for _, b := range []byte(s) {
					fmt.Fprint(&wire, " ", b)
				}
			}
			fmt.Fprintln(&wire)
		}
		for i, got := range check.LeanRows("godiff-jsonv2-intern", len(rows), &wire) {
			rows[i].Want = got
			must(enc.Encode(rows[i]))
		}
		fmt.Printf("%s: %d string intern cases\n", label, len(rows))
	}
	var fixed []row
	for _, size := range []int{0, 1, 2, 3, 4, 7, 8, 9, 16, 17, 255, 256, 257, 258} {
		current := strings.Repeat("\xff", size)
		for _, old := range []string{"", current, strings.Repeat("\xff", size/2) + "a" + strings.Repeat("\xff", size-size/2)} {
			for _, word := range []uint32{0, 1, 1 << 31, ^uint32(0)} {
				for _, enabled := range []bool{false, true} {
					fixed = append(fixed, row{Lo: word, Hi: ^word, Enabled: enabled, Current: current, Old: old})
				}
			}
		}
	}
	compare("boundaries", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		opaque := func() []byte {
			n := rng.Intn(32)
			if rng.Intn(10) == 0 {
				n = 248 + rng.Intn(15)
			}
			b := make([]byte, n)
			rng.Read(b)
			return b
		}
		for block := range 4 {
			rows := make([]row, 5000)
			for i := range rows {
				current, old := opaque(), opaque()
				if i%3 == 0 {
					old = bytes.Clone(current)
				}
				if i%5 == 0 && len(current) > 16 {
					old = bytes.Clone(current)
					old[len(old)/2] ^= 0x80
				}
				rows[i] = row{Lo: rng.Uint32(), Hi: rng.Uint32(), Enabled: rng.Intn(3) != 0, Current: string(current), Old: string(old)}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(writer.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_JSONV2_INTERN", f.Name()))
	must(check.TestInPackage("encoding/json/v2", "TestGoLeanIntern", "difftest/encoding/json/v2/intern/testdata/intern_test.go"))
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
