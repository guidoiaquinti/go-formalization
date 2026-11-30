package main

import (
	"bufio"
	"encoding/gob"
	"fmt"
	"log"
	"math/big"
	"math/rand"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Limit string
	Draws []uint32
	Want  string
}

func makeRow(limit *big.Int, attempts int, rng *rand.Rand) fixture {
	n := limit.BitLen()
	words := (n + strconv.IntSize - 1) / strconv.IntSize * (strconv.IntSize / 32)
	draws := make([]uint32, words*attempts)
	magnitude := new(big.Int).Abs(limit)
	for j := 0; j < words; j++ {
		// A first candidate equal to the limit must be rejected.
		draws[j] = uint32(magnitude.Uint64())
		magnitude.Rsh(magnitude, 32)
	}
	for i := words; i < len(draws)-words; i++ {
		draws[i] = rng.Uint32()
	}
	// The final all-zero candidate terminates every positive-limit row.
	return fixture{Limit: limit.String(), Draws: draws}
}

func main() {
	file, err := os.CreateTemp("", "golean-nat-random-*")
	must(err)
	defer os.Remove(file.Name())
	writer := bufio.NewWriter(file)
	enc := gob.NewEncoder(writer)
	compare := func(label string, rows []fixture) {
		var input strings.Builder
		for _, row := range rows {
			limit, _ := new(big.Int).SetString(row.Limit, 10)
			n := limit.BitLen()
			words := (n + strconv.IntSize - 1) / strconv.IntSize * (strconv.IntSize / 32)
			attempts := 0
			if words > 0 {
				attempts = len(row.Draws) / words
			}
			fmt.Fprint(&input, row.Limit, " ", n, " ", words, " ", attempts)
			for _, draw := range row.Draws {
				fmt.Fprint(&input, " ", draw)
			}
			input.WriteByte('\n')
		}
		for i, got := range check.LeanRows("godiff-math-big-nat-random", len(rows), strings.NewReader(input.String())) {
			rows[i].Want = got
			must(enc.Encode(rows[i]))
		}
		fmt.Printf("%s: %d random transition rows\n", label, len(rows))
	}
	fixedRNG := rand.New(rand.NewSource(17))
	values := []*big.Int{big.NewInt(0), big.NewInt(1), big.NewInt(-1)}
	for _, bits := range []uint{1, 31, 32, 33, 63, 64, 65, 127, 128, 129, 191, 192, 193} {
		power := new(big.Int).Lsh(big.NewInt(1), bits)
		values = append(values, power, new(big.Int).Sub(power, big.NewInt(1)), new(big.Int).Add(power, big.NewInt(1)), new(big.Int).Neg(power))
	}
	var fixed []fixture
	for _, value := range values {
		for attempts := 2; attempts <= 5; attempts++ {
			fixed = append(fixed, makeRow(value, attempts, fixedRNG))
		}
	}
	compare("fixed", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		rng := rand.New(rand.NewSource(seed))
		for block := range 4 {
			rows := make([]fixture, 5000)
			for i := range rows {
				data := make([]byte, rng.Intn(33))
				_, _ = rng.Read(data)
				value := new(big.Int).SetBytes(data)
				if rng.Intn(5) == 0 {
					value.Neg(value)
				}
				rows[i] = makeRow(value, 2+rng.Intn(5), rng)
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(writer.Flush())
	must(file.Close())
	must(os.Setenv("GOLEAN_NAT_RANDOM", file.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanNatRandom", "difftest/math/big/nat-random/testdata/random_test.go"))
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
