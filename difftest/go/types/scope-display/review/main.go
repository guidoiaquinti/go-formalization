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
	Mode, A, B, C, D int
	Want             string
}

func receipt(writer, text string) string {
	encode := func(s string) string {
		if s == "panic" {
			return s
		}
		parts := make([]string, len(s))
		for i, c := range []byte(s) {
			parts[i] = strconv.Itoa(int(c))
		}
		return strings.Join(parts, ",")
	}
	return encode(writer) + "|" + encode(text)
}

func main() {
	const empty = "root scope @root {\n}\n"
	const sorted = "root scope @root {\n.  var A int\n.  var k int\n.  var Ω int\n}\n"
	const tree = "root scope @root {\n.  first scope @first {\n.  .  var K int\n.  .  var Ω int\n.  .  var K int\n.  .  grand scope @grand {\n.  .  .  var A int\n.  .  }\n.  }\n.  seconde é scope @second {\n.  .  var a int\n.  }\n}\n"
	const indented = ".  root scope @root {\n.  .  var A int\n.  .  var k int\n.  .  var Ω int\n.  }\n"
	rows := []struct {
		fixture
		reject string
	}{
		{fixture{A: 127, B: 0, Want: "6,1,4"}, "6,1"},
		{fixture{A: 127, B: 3, C: 1, Want: "6,4"}, "6,1,4"},
		{fixture{A: 127, B: 6, Want: "2,7"}, "7,2"},
		{fixture{A: 127, B: 8, Want: ""}, "1"},
		{fixture{Mode: 1, A: 7, C: 1, Want: receipt(indented, sorted)}, receipt(sorted, indented)},
		{fixture{Mode: 1, B: 3, D: 1, Want: receipt(tree, empty)}, receipt(tree, tree)},
		{fixture{Mode: 1, B: 3, Want: receipt(empty, empty)}, receipt(tree, empty)},
		{fixture{Mode: 1, A: 7, B: 3, C: -1, D: 1, Want: receipt("panic", sorted)}, receipt(sorted, sorted)},
	}
	f, err := os.CreateTemp("", "golean-types-scope-display-review-*.gob")
	must(err)
	defer os.Remove(f.Name())
	var input bytes.Buffer
	enc := gob.NewEncoder(f)
	for _, row := range rows {
		must(enc.Encode(row.fixture))
		fmt.Fprint(&input, row.Mode, " ", row.A, " ", row.B, " ", row.C)
		if row.Mode == 1 {
			fmt.Fprint(&input, " ", row.D)
		}
		fmt.Fprintln(&input)
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_TYPES_SCOPE_DISPLAY", f.Name()))
	must(os.Setenv("GOLEAN_TYPES_SCOPE_DISPLAY_COUNT", strconv.Itoa(len(rows))))
	must(check.TestInPackage("go/types", "TestGoLeanScopeDisplay", "difftest/go/types/scope-display/testdata/display_test.go"))
	for i, got := range check.LeanRows("godiff-go-types-scope-display", len(rows), &input) {
		row := rows[i]
		if got != row.Want || got == row.reject {
			log.Fatalf("row %d: Lean %q, want %q, reject %q", i, got, row.Want, row.reject)
		}
	}
	fmt.Printf("%d literal scope display controls rejected %d altered outcomes\n", len(rows), len(rows))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
