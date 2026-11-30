package main

import (
	"encoding/gob"
	"fmt"
	"log"
	"math/rand"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	N, Want          string
	Repetitions      int
	ForceTwo, Public bool
}
type literal struct {
	fixture
	altered string
}

func main() {
	maxInt := int(^uint(0) >> 1)
	cases := []literal{
		{fixture{"0", "underflow", 0, true, false}, "true"},
		{fixture{"2", "underflow", 0, false, false}, "true"},
		{fixture{"3", "true", 0, false, false}, "empty limit"},
		{fixture{"3", "true", 1, true, false}, "empty limit"},
		{fixture{"3", "empty limit", 1, false, false}, "true"},
		{fixture{"3", "empty limit", 2, true, false}, "true"},
		{fixture{"2047", "true", 1, true, false}, "false"},
		{fixture{"91", "false", 1, true, false}, "true"},
		{fixture{"-23", "negative repetitions", -1, false, true}, "false"},
		{fixture{"-23", "false", 0, false, true}, "true"},
		{fixture{"61", "true", maxInt, false, true}, "false"},
		{fixture{"5777", "false", maxInt, false, true}, "true"},
		{fixture{"10877", "false", 0, false, true}, "true"},
		{fixture{"10877", "true", maxInt, false, true}, "false"},
		{fixture{"65537", "true", 2, false, true}, "false"},
	}
	if strconv.IntSize == 64 {
		rng := rand.New(rand.NewSource(91))
		draw := func() uint64 { return (uint64(rng.Uint32()) | uint64(rng.Uint32())<<32) & 127 }
		if first, second := draw(), draw(); first != 121 || second != 80 {
			log.Fatalf("unexpected native rejected/accepted samples: %d, %d", first, second)
		}

		cases = append(cases,
			literal{fixture{"91", "true", 1, false, false}, "false"},
			literal{fixture{"91", "false", 2, true, false}, "true"},
			literal{fixture{"2047", "false", 1, false, false}, "true"},
			literal{fixture{"3277", "false", 1, false, false}, "true"},
		)
	}
	f, err := os.CreateTemp("", "go-lean-primality-review-*.gob")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input strings.Builder
	bit := func(b bool) int {
		if b {
			return 1
		}
		return 0
	}
	for _, c := range cases {
		fmt.Fprintln(&input, strconv.IntSize, bit(c.Public), c.N, c.Repetitions, bit(c.ForceTwo))
		must(enc.Encode(c.fixture))
	}
	must(f.Close())
	for i, got := range check.LeanRows("godiff-math-big-miller-rabin", len(cases), strings.NewReader(input.String())) {
		if got != cases[i].Want || got == cases[i].altered {
			log.Fatalf("row %d: Lean %q, literal %q, altered %q", i, got, cases[i].Want, cases[i].altered)
		}
	}
	must(os.Setenv("GOLEAN_BIG_MILLER_RABIN", f.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanMillerRabin", "difftest/math/big/miller-rabin/testdata/miller_rabin_test.go"))
	fmt.Printf("passed %d literal primality outcomes and rejected %d altered results\n", len(cases), len(cases))
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
