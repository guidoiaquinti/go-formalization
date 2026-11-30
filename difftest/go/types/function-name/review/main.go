package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Op, Kind, Receiver, Package, Qualifier, Name, Initial int
	Want                                                  string
}

func main() {
	rows := []struct {
		fixture
		reject string
	}{
		{fixture{Package: 1, Qualifier: 1, Name: 1, Initial: 1, Want: "false:0:prefix:F"}, "false:1:prefix:qual.F"},
		{fixture{Kind: 1, Package: 1, Name: 1, Want: "false:0:domain/pkg.F"}, "false:0:different.F"},
		{fixture{Kind: 1, Package: 1, Qualifier: 2, Name: 1, Want: "false:1:F"}, "false:1:.F"},
		{fixture{Kind: 1, Receiver: 1, Package: 1, Qualifier: 1, Name: 1, Want: "false:0:(interface).F"}, "false:1:(interface{Method()}).F"},
		{fixture{Kind: 1, Receiver: 3, Package: 1, Qualifier: 1, Name: 1, Initial: 1, Want: "false:1:prefix:(*qual.T).F"}, "false:1:prefix:(qual.T).F"},
		{fixture{Kind: 1, Receiver: 4, Package: 1, Name: 1, Want: "false:0:(lib/recv.Alias).F"}, "false:0:(lib/recv.T).F"},
		{fixture{Kind: 1, Receiver: 6, Package: 1, Qualifier: 3, Name: 2, Initial: 2, Want: "false:2:→(map[λ.T]λ.T).λ.限"}, "false:1:→(map[λ.T]λ.T).λ.限"},
		{fixture{Kind: 2, Package: 1, Qualifier: 1, Name: 1, Initial: 1, Want: "true:0:prefix:"}, "true:1:prefix:qual."},
		{fixture{Op: 1, Kind: 1, Receiver: 3, Package: 1, Name: 1, Want: "false:0:(*lib/recv.T).F"}, "false:0:domain/pkg.F"},
		{fixture{Op: 1, Kind: 2, Package: 1, Name: 1, Want: "true:0:"}, "false:0:F"},
	}
	f, err := os.CreateTemp("", "golean-func-name-review-*.gob")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	must(enc.Encode(len(rows)))
	var input bytes.Buffer
	for _, r := range rows {
		must(enc.Encode(r.fixture))
		fmt.Fprintln(&input, r.Op, r.Kind, r.Receiver, r.Package, r.Qualifier, r.Name, r.Initial)
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_FUNCTION_NAME", f.Name()))
	must(check.TestInPackage("go/types", "TestGoLeanFunctionName", "difftest/go/types/function-name/testdata/name_test.go"))
	for i, got := range check.LeanRows("godiff-go-types-function-name", len(rows), &input) {
		r := rows[i]
		if got != r.Want || got == r.reject {
			log.Fatalf("row %d: Lean %q, want %q, reject %q", i, got, r.Want, r.reject)
		}
	}
	fmt.Printf("%d literal function name controls rejected %d altered outcomes\n", len(rows), len(rows))
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
