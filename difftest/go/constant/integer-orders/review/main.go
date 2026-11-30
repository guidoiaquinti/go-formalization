package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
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

func main() {
	cases := []fixture{
		{"-3", false, 1, 1, -2, 2, "small:-2|true"},
		{"-9223372036854775809", false, 1, 1, 0, 3, "small:-4611686018427387905|true"},
		{"9223372036854775808", false, 2, 0, 0, 5, "large:9223372036854775808|true"},
		{"-5", false, 2, 2, -17, 6, "panic:invalid shift -5 + 2|panic:invalid comparison -17 + 0"},
		{"-5", true, 2, 183, 0, 4, "unknown|false"},
		{"4611686018427387904", false, 0, 1, 1, 1, "large:9223372036854775808|true"},
		{"9223372036854775807", false, 1, 63, 0, 0, "small:0|true"},
		{"-1", false, 1, 191, 1, 2, "small:-1|false"},
	}
	file, err := os.CreateTemp("", "constant-orders-review-*")
	must(err)
	defer os.Remove(file.Name())
	enc := gob.NewEncoder(file)
	var input bytes.Buffer
	for _, c := range cases {
		unknown := 0
		if c.Unknown {
			unknown = 1
		}
		fmt.Fprintln(&input, c.Value, unknown, c.Direction, c.Count, c.Candidate, c.Comparison)
		must(enc.Encode(c))
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_CONSTANT_ORDERS", file.Name()))
	must(check.TestInPackage("go/constant", "TestGoLeanIntegerOrders", "difftest/go/constant/integer-orders/testdata/orders_test.go"))
	rows := check.LeanRows("godiff-go-constant-integer-orders", len(cases), &input)
	for i, got := range rows {
		if got != cases[i].Want {
			log.Fatalf("row %d: got %q, want %q", i, got, cases[i].Want)
		}
	}
	for _, m := range []struct {
		row, col int
		wrong    string
	}{
		{0, 0, "small:-1"}, {1, 0, "small:-4611686018427387904"}, {2, 0, "panic:invalid shift 9223372036854775808 + 0"},
		{3, 0, "panic:invalid shift -5 + 0"}, {3, 1, "false"}, {4, 0, "panic:invalid shift unknown + 183"},
		{4, 1, "true"}, {5, 0, "small:-9223372036854775808"}, {7, 0, "small:0"},
	} {
		if strings.Split(rows[m.row], "|")[m.col] == m.wrong {
			log.Fatalf("row %d column %d accepted mutant", m.row, m.col)
		}
	}
	fmt.Println("Eight pinned Go and Lean fixtures reject nine incorrect observations.")
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
