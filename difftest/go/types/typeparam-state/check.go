package main

import (
	"bufio"
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"os"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Obj, Initial, Replacement, Index, Linked int
	Want                                     string
}

func (c fixture) expected() string {
	identity := []int{0, 1, 2, 3, 4, 7, 7}
	under := []string{"panic", "0", "2", "2", "0", "7", "7"}
	objectType := c.Obj
	if c.Linked != 0 {
		objectType = 99
	}
	final := c.Replacement
	if final == 0 {
		final = c.Initial
	}
	embedded := 0
	if final >= 5 {
		embedded = final
	}
	return fmt.Sprintf("%d|-1|%d|%d|%d|%s|%t|%d|%s|%d", c.Obj, identity[c.Initial], objectType, c.Index, under[c.Initial], c.Replacement == 0, identity[final], under[final], embedded)
}

func main() {
	f, err := os.CreateTemp("", "golean-typeparam-*.gob")
	must(err)
	defer os.Remove(f.Name())
	writer := bufio.NewWriter(f)
	enc := gob.NewEncoder(writer)
	var input bytes.Buffer
	var wants []string
	for obj := 1; obj <= 3; obj++ {
		for initial := range 7 {
			for replacement := range 7 {
				for index := -1; index <= 3; index++ {
					for linked := range 2 {
						c := fixture{Obj: obj, Initial: initial, Replacement: replacement, Index: index, Linked: linked}
						c.Want = c.expected()
						wants = append(wants, c.Want)
						must(enc.Encode(c))
						fmt.Fprintln(&input, obj, initial, replacement, index, linked)
					}
				}
			}
		}
	}
	must(writer.Flush())
	must(f.Close())
	for i, got := range check.LeanRows("godiff-go-types-typeparam-state", len(wants), &input) {
		if got != wants[i] {
			log.Fatalf("row %d: Lean %q, want %q", i, got, wants[i])
		}
	}
	fmt.Printf("%d exhaustive type parameter Lean receipts\n", len(wants))
	must(os.Setenv("GOLEAN_TYPEPARAM_STATE", f.Name()))
	must(check.TestInPackage("go/types", "TestGoLeanTypeParamState", "difftest/go/types/typeparam-state/testdata/typeparam_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
