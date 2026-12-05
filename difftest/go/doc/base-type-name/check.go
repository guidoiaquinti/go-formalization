package main

import (
	"fmt"
	"log"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type testCase struct {
	expr, name string
	imported   bool
}

func (c testCase) want() string {
	flag := 0
	if c.imported {
		flag = 1
	}
	return fmt.Sprintf("%d _%s", flag, c.name)
}

func cases() []testCase {
	cases := []testCase{
		{"i _", "", false},
		{"i _T", "T", false},
		{"q _ i _pkg", "", true},
		{"q _Τ i _包", "Τ", true},
		{"q _T q _pkg i _outer", "", false},
		{"q _T p i _pkg", "", false},
		{"q _T s i _pkg", "", false},
		{"q _T x i _pkg", "", false},
		{"q _T l i _pkg", "", false},
		{"q _T o", "", false},
		{"o", "", false},
		{"a", "", false},
		{"f", "", false},
		{"p x l s q _T i _pkg", "T", true},
	}
	wrappers := []string{"x ", "l ", "p ", "s "}
	for _, seed := range []uint64{17, 103, 2027} {
		random := rand.New(rand.NewPCG(seed, 0))
		for range 20000 {
			name := "T" + strconv.FormatUint(random.Uint64(), 36)
			var c testCase
			switch random.IntN(6) {
			case 0:
				c = testCase{"i _" + name, name, false}
			case 1:
				c = testCase{"q _" + name + " i _pkg", name, true}
			case 2:
				wrapper := wrappers[random.IntN(len(wrappers))]
				c = testCase{"q _" + name + " " + wrapper + "i _pkg", "", false}
			case 3:
				c = testCase{"q _" + name + " q _pkg i _outer", "", false}
			case 4:
				c = testCase{"a", "", false}
			case 5:
				c = testCase{"f", "", false}
			}
			for range random.IntN(17) {
				c.expr = wrappers[random.IntN(len(wrappers))] + c.expr
			}
			cases = append(cases, c)
		}
	}
	return cases
}

func compare() error {
	cases := cases()
	var input, withExpected strings.Builder
	for _, c := range cases {
		fmt.Fprintln(&input, c.expr)
		fmt.Fprintf(&withExpected, "%s\t%s\n", c.expr, c.want())
	}
	dir, err := os.MkdirTemp("", "golean-doc-base-type-name-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "cases")
	if err := os.WriteFile(path, []byte(withExpected.String()), 0600); err != nil {
		return err
	}
	if err := os.Setenv("GOLEAN_DOC_BASE_TYPE_CASES", path); err != nil {
		return err
	}
	defer os.Unsetenv("GOLEAN_DOC_BASE_TYPE_CASES")
	const fixture = "difftest/go/doc/base-type-name/testdata/base_type_name_test.go"
	if err := check.TestInPackage("go/doc", "TestGoLeanBaseTypeName", fixture); err != nil {
		return err
	}
	for i, got := range check.LeanRows("godiff-doc-base-type-name", len(cases), strings.NewReader(input.String())) {
		if c := cases[i]; got != c.want() {
			return fmt.Errorf("%s: Lean returned %q, want %q", c.expr, got, c.want())
		}
	}
	fmt.Printf("go/doc.baseTypeName: %s (%s/%s) and Lean agree on %d AST cases (PCG seeds 17, 103, 2027, stream 0)\n",
		runtime.Version(), runtime.GOOS, runtime.GOARCH, len(cases))
	return nil
}

func main() {
	if err := compare(); err != nil {
		log.Fatal(err)
	}
}
