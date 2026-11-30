package main

import (
	"encoding/gob"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type state struct {
	Kind, Exp, Precision, Mode, Accuracy int
	Sig                                  uint64
	Negative                             bool
}

type fixture struct {
	X, Z        state
	Alias, Sign bool
	Mode        int
	Want        string
}

func main() {
	rows := []fixture{
		{state{1, 0, 3, 5, -1, 5, true}, state{0, 0, 2, 0, 1, 0, false}, false, true, 2,
			"4/1:true:2:0:1|5/1:true:3:5:-1|4/1:false:2:0:1|4/1:false:2:0:1|inf:true:2:0:0|0:false:2:2:0"},
		{state{1, 0, 3, 5, 1, 5, true}, state{0, 0, 2, 4, -1, 0, true}, false, false, 0,
			"6/1:true:2:4:-1|5/1:true:3:5:1|6/1:false:2:4:-1|6/1:false:2:4:-1|inf:false:2:4:0|0:true:2:0:0"},
		{state{0, 0, 7, 5, -1, 0, true}, state{}, true, false, 3,
			"0:true:7:5:0|0:true:7:5:-1|0:false:7:5:0|0:false:7:5:0|inf:false:7:5:0|0:true:7:3:0"},
		{state{1, -4, 12, 2, -1, 8, false}, state{2, 0, 0, 4, 1, 0, true}, false, true, 5,
			"1/2:false:12:4:0|1/2:false:12:2:-1|1/2:false:12:4:0|1/2:true:12:4:0|inf:true:0:4:0|inf:true:0:5:0"},
		{state{1, 0, 3, 2, 1, 7, false}, state{0, 0, 2, 0, 0, 0, false}, false, false, 1,
			"8/1:false:2:0:1|7/1:false:3:2:1|8/1:false:2:0:1|8/1:true:2:0:1|inf:false:2:0:0|0:false:2:1:0"},
	}
	f, err := os.CreateTemp("", "golean-float-review-*.gob")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input strings.Builder
	rawSign := func(sign bool) int {
		if sign {
			return 1
		}
		return 0
	}
	for _, row := range rows {
		for _, s := range []state{row.X, row.Z} {
			fmt.Fprint(&input, s.Kind, " ", rawSign(s.Negative), " ", s.Sig, " ", s.Exp, " ", s.Precision, " ", s.Mode, " ", s.Accuracy, " ")
		}
		fmt.Fprintln(&input, rawSign(row.Alias), row.Mode, rawSign(row.Sign))
		must(enc.Encode(row))
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_BIG_FLOAT_STATE", f.Name()))
	must(check.TestInPackage("math/big", "TestGoLeanFloatState", "difftest/math/big/float-state/testdata/float_test.go"))
	names := []string{"Set", "Copy", "Abs", "Neg", "SetInf", "SetMode"}
	var failures [6]int
	for i, got := range check.LeanRows("godiff-math-big-float-state", len(rows), strings.NewReader(input.String())) {
		fields := strings.Split(got, "|")
		want := strings.Split(rows[i].Want, "|")
		if len(fields) != len(names) {
			log.Fatalf("row %d: got %d fields", i, len(fields))
		}
		for j := range names {
			if fields[j] != want[j] {
				failures[j]++
				fmt.Printf("row %d %s: got %s, want %s\n", i+1, names[j], fields[j], want[j])
			}
		}
	}
	fmt.Printf("five literal Float fixtures for %v, Lean mismatches %v\n", names, failures)
	if failures != [6]int{} {
		os.Exit(1)
	}
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
