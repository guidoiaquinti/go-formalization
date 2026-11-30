package main

import (
	"encoding/gob"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	V    [11]int
	Want string
}

func main() {
	cases := []fixture{
		{[11]int{0, 0, 0, 0, 57, 0, 0, 0, 2, 1, 1}, "0,0,10,57|0:0:|false:0|2:a,alpha:0:0,2,1,7,0,2"},
		{[11]int{0, 3, 1, 1, 14, 2, 2, 1, 3, 1, 1}, "0,0,10,57,2,1,11,24,2,2,26,39,2,3,41,54,3,1,14,17|3:5:3|true:6|3:A,_,alpha:2:0,2,0,7,0,2"},
		{[11]int{1, 1, 1, 4, 17, 0, 0, 1, 0, 0, 0}, "1,0,0,0,2,1,11,24,3,1,14,17|1:3:3|false:3|2:A,a:1:0,2,0,2,1,0"},
		{[11]int{0, 2, 0, 0, 24, 1, 3, 3, 3, 3, 0}, "0,0,10,57,2,1,11,24,2,2,26,39|2:4:|true:2|1:_:1:0,2,1,0,1,0"},
		{[11]int{1, 0, 0, 2, 0, 0, 1, 0, 2, 3, 1}, "1,0,0,0|0:0:|false:0|3:A,a,alpha:0:0,2,0,7,0,2"},
		{[11]int{0, 1, 0, 2, 11, 0, 1, 1, 0, 0, 0}, "0,0,10,57,2,1,11,24|1:3:3|true:3|2:A,a:3:0,2,1,0,0,2"},
	}
	f, err := os.CreateTemp("", "scope-meta-review-*")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input strings.Builder
	for _, c := range cases {
		must(enc.Encode(c))
		for i, v := range c.V {
			if i > 0 {
				input.WriteByte(' ')
			}
			fmt.Fprint(&input, v)
		}
		input.WriteByte('\n')
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_SCOPE_METADATA", f.Name()))
	must(check.TestInPackage("go/types", "TestGoLeanScopeMetadata", "difftest/go/types/scope-meta/testdata/scope_test.go"))
	rows := check.LeanRows("godiff-go-types-scope-metadata", len(cases), strings.NewReader(input.String()))
	for i, got := range rows {
		if got != cases[i].Want {
			log.Fatalf("row %d got %q want %q", i, got, cases[i].Want)
		}
	}
	for _, m := range []struct {
		row, field int
		wrong      string
	}{
		{0, 2, "true:2"}, {0, 3, "3:a,alpha:0:0,2,1,2,0,2"},
		{1, 0, "0,0,10,57,2,0,11,24,2,1,26,39,2,2,41,54,3,0,14,17"},
		{1, 1, "3:5:3,4,5"}, {1, 2, "true:3"}, {1, 3, "3:_,A,alpha:2:0,2,0,2,0,2"},
		{2, 0, "0,0,0,0,2,1,11,24,3,1,14,17"}, {2, 2, "false:0"},
		{1, 0, "0,0,11,57,2,1,11,24,2,2,26,39,2,3,41,54,3,1,14,17"}, // Pos
		{1, 0, "0,0,10,56,2,1,11,24,2,2,26,39,2,3,41,54,3,1,14,17"}, // End
		{1, 1, "4:5:3"},                     // NumChildren includes grandchild
		{1, 1, "3:4:3"},                     // Child uses the preceding index
		{1, 3, "3:A,_,alpha:2:0,2,0,7,0,7"}, // Insert fails to adopt a fresh object
		{3, 2, "true:3"}, {4, 2, "true:2"}, {5, 3, "2:A,a:0:0,2,1,0,0,2"},
	} {
		if strings.Split(rows[m.row], "|")[m.field] == m.wrong {
			log.Fatalf("row %d field %d accepted incorrect scope metadata", m.row, m.field)
		}
	}
	fmt.Println("Six pinned Go and Lean scope metadata fixtures reject sixteen incorrect observations")
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
