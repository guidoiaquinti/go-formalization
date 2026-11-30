package main

import (
	"encoding/gob"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Operation                  int
	Mode                       bool
	A, B, U0, U1, V0, V1, Want string
}

func main() {
	cases := []struct {
		fixture
		altered string
	}{
		{fixture{0, false, "51", "-8", "19", "-7", "0", "0", "-8|3|51|19|-7|-6"}, "-8|-5|51|19|-7|-7"},
		{fixture{0, true, "-51", "-8", "19", "-7", "0", "0", "-8|-3|-51|-7|61|-42"}, "-8|-3|-51|19|-7|6"},
		{fixture{0, true, "-3", "8", "-17", "31", "0", "0", "8|-3|-3|31|-17|0"}, "8|5|-3|31|14|-31"},
		{fixture{0, false, "0", "0", "19", "-7", "0", "0", "divide by zero"}, "0|0|0|19|-7|0"},
		{fixture{0, true, "51", "0", "19", "-7", "0", "0", "divide by zero"}, "0|51|51|-7|19|0"},
		{fixture{1, false, "-3", "4", "2", "5", "7", "11", "34|-59|28|-15|false|true"}, "34|-59|28|-15|true|false"},
		{fixture{1, true, "-3", "0", "2", "0", "7", "11", "-6|0|0|0|true|false"}, "-6|0|0|0|false|false"},
		{fixture{1, false, "0", "-4", "0", "11", "0", "2", "0|8|0|0|true|false"}, "0|8|0|0|false|false"},
		{fixture{1, true, "17", "17", "5", "5", "5", "5", "0|0|-85|-85|true|true"}, "0|0|85|85|false|false"},
	}
	if strconv.IntSize == 64 {
		cases = append(cases, struct {
			fixture
			altered string
		}{
			fixture{1, true, "2", "1", "18446744073709551615", "0", "0", "0", "36893488147419103230|0|0|0|true|true"}, "-2|0|0|0|true|true"})
	}
	f, err := os.CreateTemp("", "go-lean-gcd-updates-review-*.gob")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input strings.Builder
	for _, c := range cases {
		mode := 0
		if c.Mode {
			mode = 1
		}
		fmt.Fprintln(&input, c.Operation, mode, c.A, c.B, c.U0, c.U1, c.V0, c.V1)
		must(enc.Encode(c.fixture))
	}
	must(f.Close())
	for i, got := range check.LeanRows("godiff-math-big-gcd-updates", len(cases), strings.NewReader(input.String())) {
		if got != cases[i].Want || got == cases[i].altered {
			log.Fatalf("literal %d: Lean %q, want %q, altered %q", i, got, cases[i].Want, cases[i].altered)
		}
	}
	must(os.Setenv("GOLEAN_BIG_GCD_UPDATES", f.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanGCDUpdates", "difftest/math/big/gcd-updates/testdata/updates_test.go"))
	fmt.Printf("passed %d literal GCD updates and rejected %d altered results\n", len(cases), len(cases))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
