package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	source string
	wire   string
	want   string
}

var witnesses = []fixture{
	{"X.F", "0 0 10 0 1 1 0 2", "field:1:1:0:false:true"},
	{"D.F", "0 0 11 0 1 1 0 2", "field:1:1:0,0:false:true"},
	{"PD.F", "0 0 12 0 1 1 0 3", "field:1:1:0,0:true:true"},
	{"Deep.F", "0 0 13 0 1 1 0 5", "field:1:1:1,0,0:true:true"},
	{"B.F", "0 0 15 0 1 1 0 2", "ambiguous@2"},
	{"H.F", "0 0 16 0 1 1 0 2", "field:13:2:1:false:true"},
	{"L.F", "0 0 17 0 1 1 0 2", "field:9:2:1,0:false:true"},
	{"(T{}).F", "0 0 10 0 0 1 0 6", "field:1:1:0:false:false"},
	{"T.W", "0 1 10 0 0 9 0 2", "method:4:2:false:true:10,2:1"},
	{"T.N", "0 1 10 0 0 3 0 2", "pointer@2"},
	{"P.N", "0 0 10 1 1 3 0 2", "method:3:1:true:false::3"},
	{"q.C", "1 11 0 2", "constant:18:5:17"},
	{"q.K", "1 12 0 2", "constant:19:5:-9"},
	{"q.Missing", "1 10 0 2", "import@2"},

	{"A[2]", "2 0 1 3 1 0 2 2 4", "var:1"},
	{"A0[0]", "2 0 2 0 1 0 0 2 5", "var:2:bounds@5"},
	{"R5[5]", "2 1 2 5 1 0 5 2 5", "var:2:bounds@5"},
	{"Result()[4]", "2 0 2 5 0 0 4 2 11", "value:2"},
	{"S[-1]", "2 2 2 0 1 0 -1 2 4", "var:2:negative@4"},
	{"ST[I]", "2 3 4 -1 1 1 1 2 5", "value:4"},
	{"MU[256]", "2 4 3 4 1 0 256 2 5", "map:3:overflow@5"},
	{"MU[2]", "2 4 3 4 1 0 2 2 5", "map:3"},
	{"MI[J]", "2 4 2 1 1 1 4 2 5", "map:2:key@5"},
	{"MU[J]", "2 4 3 4 1 1 4 2 5", "map:3"},
	{"MB[true]", "2 4 3 2 1 4 0 2 5", "map:3"},
	{"M[true]", "2 4 1 3 1 4 0 2 4", "map:1:key@4"},
	{"M[\"key\"]", "2 4 1 3 1 3 0 2 4", "map:1"},
	{"I[0]", "2 5 0 0 1 0 0 2 4", "invalid:nonindexable@2"},
}

func run() error {
	dir, err := os.MkdirTemp("", "golean-checker-access-review-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "go-rows")
	if err := os.Setenv("GOLEAN_TYPES_CHECKER_ACCESS", path); err != nil {
		return err
	}
	defer os.Unsetenv("GOLEAN_TYPES_CHECKER_ACCESS")
	const native = "difftest/go/types/checker-access/testdata/checker_access_test.go"
	if err := check.TestInPackage("go/types", "TestGoLeanTypesCheckerAccess", native); err != nil {
		return err
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}

	rows := make([]string, len(witnesses))
	for line := range strings.SplitSeq(strings.TrimSuffix(string(raw), "\n"), "\n") {
		row, outcome, ok := strings.Cut(line, "|")
		if !ok {
			return fmt.Errorf("malformed fixture row")
		}
		for i, w := range witnesses {
			if row != w.wire && !strings.HasPrefix(row, w.wire+" ") {
				continue
			}
			if rows[i] != "" {
				return fmt.Errorf("%s matched multiple Go rows", w.source)
			}
			if outcome != w.want {
				return fmt.Errorf("%s: Go %q, want %q", w.source, outcome, w.want)
			}
			rows[i] = row
		}
	}
	for i, row := range rows {
		if row == "" {
			return fmt.Errorf("%s: no matching native witness row %s", witnesses[i].source, witnesses[i].wire)
		}
	}
	for i, got := range check.LeanRows("godiff-go-types-checker-access", len(witnesses), strings.NewReader(strings.Join(rows, "\n")+"\n")) {
		if w := witnesses[i]; got != w.want {
			return fmt.Errorf("%s: Lean %q, want %q", w.source, got, w.want)
		}
	}
	fmt.Printf("Go and Lean passed %d independent selector and index witnesses.\n", len(witnesses))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
