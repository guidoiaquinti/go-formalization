package main

import (
	"bufio"
	"encoding/gob"
	"fmt"
	"log"
	"math/big"
	"math/rand"
	"os"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Value                                   string
	Unknown                                 bool
	Direction, Count, Candidate, Comparison int
	Want                                    string
}

func oracle(c fixture) string {
	shifted := "unknown"
	if !c.Unknown {
		v, ok := new(big.Int).SetString(c.Value, 10)
		if !ok {
			log.Fatalf("invalid fixture integer %q", c.Value)
		}
		if c.Count > 0 && c.Direction == 2 {
			shifted = fmt.Sprintf("panic:invalid shift %s + %d", c.Value, c.Count)
		} else {
			factor := new(big.Int).Exp(big.NewInt(2), big.NewInt(int64(c.Count)), nil)
			switch c.Direction {
			case 0:
				v.Mul(v, factor)
			case 1:
				v.Div(v, factor)
			}
			tag := "large"
			if v.IsInt64() {
				tag = "small"
			}
			shifted = tag + ":" + v.String()
		}
	}
	x := c.Candidate
	if c.Comparison == 6 {
		return fmt.Sprintf("%s|panic:invalid comparison %d + 0", shifted, x)
	}
	sign := 0
	if x < 0 {
		sign = -1
	} else if x > 0 {
		sign = 1
	}
	matches := [7][3]bool{
		{false, true, false}, {true, false, true}, {true, false, false},
		{true, true, false}, {false, false, true}, {false, true, true},
	}
	return fmt.Sprintf("%s|%t", shifted, matches[c.Comparison][sign+1])
}

func main() {
	f, err := os.CreateTemp("", "golean-constant-orders-*")
	must(err)
	defer os.Remove(f.Name())
	w := bufio.NewWriter(f)
	enc := gob.NewEncoder(w)
	compare := func(label string, rows []fixture) {
		var input strings.Builder
		for i := range rows {
			c := &rows[i]
			c.Want = oracle(*c)
			flag := 0
			if c.Unknown {
				flag = 1
			}
			fmt.Fprintln(&input, c.Value, flag, c.Direction, c.Count, c.Candidate, c.Comparison)
			must(enc.Encode(c))
		}
		for i, got := range check.LeanRows("godiff-go-constant-integer-orders", len(rows), strings.NewReader(input.String())) {
			if got != rows[i].Want {
				log.Fatalf("%s row %+v got %q", label, rows[i], got)
			}
		}
		fmt.Printf("%s: %d exact integer rows\n", label, len(rows))
	}
	var fixed []fixture
	for _, value := range []string{"0", "1", "-3", "9223372036854775807", "9223372036854775808", "-9223372036854775808", "-9223372036854775809"} {
		for _, unknown := range []bool{false, true} {
			for direction := range 3 {
				for _, count := range []int{0, 1, 63, 64, 65, 130} {
					for comparison := range 7 {
						for _, candidate := range []int{-2147483648, 0, 2147483647} {
							fixed = append(fixed, fixture{value, unknown, direction, count, candidate, comparison, ""})
						}
					}
				}
			}
		}
	}
	compare("fixed", fixed)
	for _, seed := range []int64{17, 2718, 65537} {
		r := rand.New(rand.NewSource(seed))
		for block := range 4 {
			rows := make([]fixture, 5000)
			for i := range rows {
				v := big.NewInt(int64(r.Uint64()))
				v.Lsh(v, uint(r.Intn(5)*32))
				rows[i] = fixture{v.String(), i%11 == 0, r.Intn(3), r.Intn(192), int(int32(r.Uint32())), r.Intn(7), ""}
			}
			compare(fmt.Sprintf("seed=%d block=%d", seed, block), rows)
		}
	}
	must(w.Flush())
	must(f.Close())
	must(os.Setenv("GOLEAN_CONSTANT_ORDERS", f.Name()))
	must(check.TestInPackage("go/constant", "TestGoLeanIntegerOrders", "difftest/go/constant/integer-orders/testdata/orders_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
