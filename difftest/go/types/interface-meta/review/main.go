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
	Old, Mask, Quota, Mark int
	Methods, Embeds        []int
	Want                   string
}

func main() {
	cases := []fixture{
		{0, 0, 1, 1, nil, nil, "1:1:false:false|0:0:::|0:0:0:"},
		{1, 0, 1, 0, nil, nil, "1:1:false:false|0:0:::|0:0:0:"},
		{1, 1, 1, 1, []int{1, 2}, []int{2, 1}, "2:2:false:true|2:1:2:2,1:2,3|2:1:1:2"},
		{0, 2, 3, 0, []int{3, 1, 2}, []int{4, 3}, "2:2:false:false|3:2:2,3,1:2,3,1:3,2,2|2:3:0:4,3"},
		{0, 0, 2, 1, nil, []int{4, 3}, "2:2:false:true|0:0:::|2:4:1:4,3"},
	}
	file, err := os.CreateTemp("", "review-interface-metadata-")
	must(err)
	defer os.Remove(file.Name())
	enc := gob.NewEncoder(file)
	var input strings.Builder
	for _, c := range cases {
		must(enc.Encode(c))
		fmt.Fprint(&input, c.Old, " ", c.Mask, " ", c.Quota, " ", c.Mark, " ", len(c.Methods))
		for _, id := range c.Methods {
			fmt.Fprint(&input, " ", id)
		}
		for _, id := range c.Embeds {
			fmt.Fprint(&input, " ", id)
		}
		fmt.Fprintln(&input)
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_INTERFACE_METADATA", file.Name()))
	must(check.TestInPackage("go/types", "TestGoLeanInterfaceMetadata", "difftest/go/types/interface-meta/testdata/interface_test.go"))
	rows := check.LeanRows("godiff-go-types-interface-metadata", len(cases), strings.NewReader(input.String()))
	for i, row := range rows {
		if row != cases[i].Want {
			log.Fatalf("row %d gave %q, want %q", i, row, cases[i].Want)
		}
	}
	for _, m := range []struct {
		row, field int
		wrong      string
	}{
		{0, 0, "2:2:false:false"},
		{1, 0, "2:2:false:false"},       // NewInterface allocates on empty input
		{2, 0, "2:1:false:true"},        // Underlying returns the shared empty interface
		{3, 0, "2:2:true:true"},         // IsImplicit always reports true
		{3, 1, "2:2:2,3,1:2,3,1:3,2,2"}, // NumExplicitMethods loses first method
		{4, 2, "1:4:1:4,3"},             // NumEmbeddeds deduplicates storage
		{2, 0, "2:2:false:false"},
		{2, 1, "2:2:1:1,2:3,2"},
		{2, 1, "2:1:2,1:2,1:2,3"},
		{2, 1, "2:1:2:2,1:2,2"},
		{2, 2, "2:1:1:2,1"},
		{3, 2, "2:3:3:4,3"},
		{4, 2, "2:1:1:4,3"},
		{4, 2, "2:4:0:4,3"},
	} {
		if strings.Split(rows[m.row], "|")[m.field] == m.wrong {
			log.Fatalf("row %d field %d accepted %q", m.row, m.field, m.wrong)
		}
	}
	log.Print("five literal interface fixtures passed with Go and Lean, rejecting fourteen wrong expectations")
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
