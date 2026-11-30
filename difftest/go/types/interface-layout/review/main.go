package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Mode, A, B, C int
	Want          string
}

func text(value string) string {
	parts := make([]string, len(value))
	for i, c := range []byte(value) {
		parts[i] = strconv.Itoa(int(c))
	}
	return strings.Join(parts, ",")
}

func main() {
	rows := []struct {
		fixture
		reject string
	}{
		{fixture{Want: "false:false:false:false:0:0:"}, "false:false:false:false:0:0:99"},
		{fixture{A: 1, Want: "true:false:false:false:0:0:99"}, "true:true:false:false:0:0:99"},
		{fixture{A: 1, B: 3, Want: "true:false:false:false:0:0:0,1,2,99"}, "true:false:false:false:0:0:99,0,1,2"},
		{fixture{Mode: 1, Want: text("panic")}, text("interface{}")},
		{fixture{Mode: 1, A: 1, Want: text("interface{comparable}")}, text("interface{}")},
		{fixture{Mode: 1, A: 4, B: 1, C: 1, Want: text("interface{Z() bool; M()}")}, text("interface{M(); Z() bool}")},
		{fixture{Mode: 1, A: 6, B: 1, Want: text("interface{M(); example/p.X; A}")}, text("interface{M(); A; example/p.X}")},
		{fixture{Mode: 1, A: 7, C: 1, Want: text("~int | string")}, text("/* implicit */ interface{~int | string}")},
		{fixture{Mode: 1, A: 9, B: 1, C: 1, Want: text("/* implicit */ interface{int; string}")}, text("int; string")},
	}
	f, err := os.CreateTemp("", "golean-interface-layout-review-*.gob")
	must(err)
	defer os.Remove(f.Name())
	var input bytes.Buffer
	enc := gob.NewEncoder(f)
	for _, row := range rows {
		must(enc.Encode(row.fixture))
		fmt.Fprint(&input, row.Mode, " ", row.A, " ", row.B)
		if row.Mode == 1 {
			fmt.Fprint(&input, " ", row.C)
		}
		fmt.Fprintln(&input)
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_INTERFACE_LAYOUT", f.Name()))
	must(os.Setenv("GOLEAN_INTERFACE_LAYOUT_COUNT", strconv.Itoa(len(rows))))
	must(check.TestInPackage("go/types", "TestGoLeanInterfaceLayout", "difftest/go/types/interface-layout/testdata/layout_test.go"))
	for i, got := range check.LeanRows("godiff-go-types-interface-layout", len(rows), &input) {
		row := rows[i]
		if got != row.Want || got == row.reject {
			log.Fatalf("row %d: Lean %q, want %q, reject %q", i, got, row.Want, row.reject)
		}
	}
	fmt.Printf("%d literal interface layout controls rejected %d altered outcomes\n", len(rows), len(rows))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
