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
	Mode, Target, Table, Def, Use int
	Want                          string
}

func main() {
	f, err := os.CreateTemp("", "golean-info-lookups-*.gob")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	var input bytes.Buffer
	var wants []string
	add := func(c fixture) {
		wants = append(wants, c.Want)
		must(enc.Encode(c))
		if c.Mode == 0 {
			fmt.Fprintln(&input, 0, c.Target, c.Table, c.Def, c.Use)
		} else {
			fmt.Fprintln(&input, 1, c.Target, c.Def, c.Use)
		}
	}
	types := []string{"0", "0", "1", "3", "panic", "3", "3", "panic", "2"}
	for expr := range 4 {
		for table := range 5 {
			for def := range 9 {
				for use := range 9 {
					obj := def
					if obj < 2 {
						obj = use
					}
					if obj < 2 {
						obj = 0
					}
					ty := "0"
					switch {
					case table == 3:
						ty = "2"
					case table != 2 && expr == 0:
						ty = types[obj]
					}
					add(fixture{Mode: 0, Target: expr, Table: table, Def: def, Use: use, Want: fmt.Sprintf("%t|%d|%s", table != 0, obj, ty)})
				}
			}
		}
	}
	for name := range 4 {
		for def := range 9 {
			for imp := range 9 {
				result := def
				if name == 0 {
					result = imp
				}
				if result != 5 && result != 6 {
					result = 0
				}
				add(fixture{Mode: 1, Target: name, Def: def, Use: imp, Want: fmt.Sprint(result)})
			}
		}
	}
	must(f.Close())
	for i, got := range check.LeanRows("godiff-go-types-info-lookups", len(wants), &input) {
		if got != wants[i] {
			log.Fatalf("row %d: Lean %q, want %q", i, got, wants[i])
		}
	}
	fmt.Printf("%d exhaustive Lean Info lookup rows\n", len(wants))
	must(os.Setenv("GOLEAN_INFO_LOOKUPS", f.Name()))
	must(check.TestInPackage("go/types", "TestGoLeanInfoLookups", "difftest/go/types/info-lookups/testdata/info_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
