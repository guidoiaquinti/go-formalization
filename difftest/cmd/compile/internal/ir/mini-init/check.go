package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type view struct{ ID, Len, Cap int }
type row struct {
	A, B view
	Tag  int
	Want string
}

func (v view) String() string { return fmt.Sprintf("%d:%d:%d", v.ID, v.Len, v.Cap) }

func main() {
	file, err := os.CreateTemp("", "golean-ir-mini-init-*")
	must(err)
	defer os.Remove(file.Name())
	enc := gob.NewEncoder(file)
	views := []view{{}, {ID: 1}}
	for cap := 1; cap <= 8; cap++ {
		for len := 0; len <= cap; len++ {
			views = append(views, view{2, len, cap})
		}
	}
	var input bytes.Buffer
	var rows []row
	for tag := 0; tag < 30; tag++ {
		for _, a := range views {
			for _, b := range views {
				if b.ID == 2 {
					b.ID = 3
				}
				one := fmt.Sprintf("%s/%s/%d/%d/%s/%s/%d", a, b, tag, tag, a, b, tag)
				r := row{a, b, tag, one + "/" + one}
				must(enc.Encode(r))
				fmt.Fprintf(&input, "%d %d %d %d %d %d %d\n", a.ID, a.Len, a.Cap, b.ID, b.Len, b.Cap, tag)
				rows = append(rows, r)
			}
		}
	}
	must(file.Close())
	for i, got := range check.LeanRows("godiff-compiler-ir-mini-init", len(rows), &input) {
		if got != rows[i].Want {
			log.Fatalf("row %d got %q, want %q", i, got, rows[i].Want)
		}
	}
	must(os.Setenv("GOLEAN_IR_MINI_INIT", file.Name()))
	must(check.TestInPackage("cmd/compile/internal/ir", "TestGoLeanMiniInit", "difftest/cmd/compile/internal/ir/mini-init/testdata/init_test.go"))
}
func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
