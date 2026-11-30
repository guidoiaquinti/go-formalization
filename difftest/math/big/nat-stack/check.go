package main

import (
	"bufio"
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"os"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Top, Count, Installed, PoolHit int
	Backing                        []uint64
	Want                           string
}

func main() {
	file, err := os.CreateTemp("", "golean-nat-stack-*")
	must(err)
	defer os.Remove(file.Name())
	writer := bufio.NewWriter(file)
	enc := gob.NewEncoder(writer)
	compare := func(label string, rows []fixture) {
		var input strings.Builder
		for _, row := range rows {
			fmt.Fprint(&input, row.Top, " ", row.Count, " ", row.Installed, " ", row.PoolHit)
			for _, word := range row.Backing {
				fmt.Fprint(&input, " ", word)
			}
			input.WriteByte('\n')
		}
		for i, result := range check.LeanRows("godiff-math-big-nat-stack", len(rows), strings.NewReader(input.String())) {
			rows[i].Want = result
			must(enc.Encode(rows[i]))
		}
		fmt.Printf("%s: %d stack transition rows\n", label, len(rows))
	}

	var fixed []fixture
	for _, capacity := range []int{0, 1, 4, 8, 16, 20} {
		backing := make([]uint64, capacity)
		for i := range backing {
			backing[i] = uint64(101 + i)
		}
		for top := 0; top <= capacity; top++ {
			for _, count := range []int{0, 1, 3, 4, 5, 7, 8, 9, 19, 20} {
				for installed := range 2 {
					for poolHit := range 2 {
						fixed = append(fixed, fixture{top, count, installed, poolHit, backing, ""})
					}
				}
			}
		}
	}
	compare("fixed", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for block := range 4 {
			rows := make([]fixture, 5000)
			for i := range rows {
				backing := make([]uint64, rng.Intn(40))
				for j := range backing {
					backing[j] = uint64(1 + rng.Intn(1000000))
				}
				rows[i] = fixture{rng.Intn(len(backing) + 1), rng.Intn(40), rng.Intn(2), rng.Intn(2), backing, ""}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(writer.Flush())
	must(file.Close())
	must(os.Setenv("GOLEAN_NAT_STACK", file.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanNatStack", "difftest/math/big/nat-stack/testdata/stack_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
