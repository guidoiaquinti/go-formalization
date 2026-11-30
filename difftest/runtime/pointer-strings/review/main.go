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
	Mode, Explicit, Length int
	Present, CrossPage     bool
	Input                  []byte
	Wide                   []uint16
	Want                   string
}

func main() {
	rows := []struct {
		fixture
		wrong string
	}{
		{fixture{Want: "0|||false:||"}, "0|||true:||"},
		{fixture{Length: -1, Want: "0|||false:||negative"}, "0|||false:||"},
		{fixture{Present: true, CrossPage: true, Explicit: 3, Length: 3, Input: []byte{0, 0xff, 65}, Want: "0|||false:|0,255,65|0,255,65"}, "0|||false:||"},
		{fixture{Present: true, CrossPage: true, Explicit: 3, Length: 3, Input: []byte{0xff, 0, 1}, Want: "1|255|255|true:255|255,0,1|255,0,1"}, "1|255|255|false:255|255,0,1|255,0,1"},
		{fixture{Present: true, CrossPage: true, Explicit: 7, Length: 2, Input: []byte{1, 2, 3, 4, 5, 0, 6}, Want: "5|1,2,3,4,5|1,2,3,4,5|true:1,2,3,4,5|1,2,3,4,5,0,6|1,2"}, "4|1,2,3,4|1,2,3,4|true:1,2,3,4|1,2,3,4,5,0,6|1,2"},
		{fixture{Present: true, CrossPage: true, Explicit: 4, Length: 5, Input: []byte{1, 2, 3, 4, 0}, Want: "4|1,2,3,4|1,2,3,4|true:1,2,3,4|1,2,3,4|1,2,3,4,0"}, "5|1,2,3,4,0|1,2,3,4,0|true:1,2,3,4,0|1,2,3,4|1,2,3,4,0"},
		{fixture{Mode: 1, Wide: []uint16{0}, Want: "0|"}, "1|"},
		{fixture{Mode: 1, Present: true, Wide: []uint16{65, 0, 66}, Want: "1|65"}, "2|65,66"},
		{fixture{Mode: 1, Present: true, Wide: []uint16{0xd800, 0xdc00, 0}, Want: "2|239,191,189,239,191,189"}, "2|240,144,128,128"},
		{fixture{Mode: 1, Present: true, Wide: []uint16{0x07ff, 0x0800, 0xffff, 0}, Want: "3|223,191,224,160,128,239,191,191"}, "3|223,191,224,160,128,239,191,189"},
	}
	f, err := os.CreateTemp("", "golean-pointer-string-review-*.gob")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var wire bytes.Buffer
	for _, r := range rows {
		must(enc.Encode(r.fixture))
		present := 0
		if r.Present {
			present = 1
		}
		fmt.Fprint(&wire, r.Mode, " ", present)
		if r.Mode == 0 {
			fmt.Fprint(&wire, " ", r.Explicit, " ", r.Length)
			for _, v := range r.Input {
				fmt.Fprint(&wire, " ", v)
			}
		} else {
			for _, v := range r.Wide {
				fmt.Fprint(&wire, " ", v)
			}
		}
		fmt.Fprintln(&wire)
	}
	must(f.Close())
	must(os.Setenv("GOLEAN_RUNTIME_POINTER_STRINGS", f.Name()))
	const base = "difftest/runtime/pointer-strings/testdata/"
	must(check.TestInPackage("runtime", "TestGoLeanPointerStrings", base+"export_test.go", base+"strings_test.go"))
	for i, got := range check.LeanRows("godiff-runtime-pointer-strings", len(rows), &wire) {
		if r := rows[i]; got != r.Want || got == r.wrong {
			log.Fatalf("row %d got %q, want %q, reject %q", i, got, r.Want, r.wrong)
		}
	}
	fmt.Printf("%d pinned pointer/string controls rejected %d altered outcomes\n", len(rows), len(rows))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
