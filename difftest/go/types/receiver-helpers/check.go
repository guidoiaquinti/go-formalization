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
	Which, Signature, Fallback int
	Want                       string
}

func main() {
	f, err := os.CreateTemp("", "golean-receiver-helpers-*.gob")
	must(err)
	defer os.Remove(f.Name())
	enc := gob.NewEncoder(f)
	paths := []struct {
		direct, underlying, structBase string
		pointer                        bool
	}{
		{"0", "panic", "panic", false}, {"1", "false", "1", false}, {"2", "false", "2", false},
		{"1", "true", "3", true}, {"2", "true", "2", true}, {"2", "true", "2", true},
		{"6", "true", "2", false}, {"7", "true", "7", false}, {"90", "true", "panic", true},
		{"9", "false", "9", false}, {"10", "panic", "panic", false}, {"12", "true", "12", true},
		{"12", "false", "12", false}, {"13", "true", "13", false},
	}
	var input bytes.Buffer
	var wants []string
	for which, typeInfo := range paths {
		for signature := range 4 {
			for fallback := range 2 {
				recv := fallback != 0
				if signature == 3 {
					recv = typeInfo.pointer
				}
				want := fmt.Sprintf("%s:%t|%s|%s|%t", typeInfo.direct, typeInfo.pointer, typeInfo.underlying, typeInfo.structBase, recv)
				wants = append(wants, want)
				must(enc.Encode(fixture{which, signature, fallback, want}))
				fmt.Fprintln(&input, which, signature, fallback)
			}
		}
	}
	must(f.Close())
	for i, got := range check.LeanRows("godiff-go-types-receiver-helpers", len(wants), &input) {
		if got != wants[i] {
			log.Fatalf("row %d: Lean %q, want %q", i, got, wants[i])
		}
	}
	fmt.Printf("%d exhaustive Lean receiver helper rows\n", len(wants))
	must(os.Setenv("GOLEAN_RECEIVER_HELPERS", f.Name()))
	must(check.TestInPackage("go/types", "TestGoLeanReceiverHelpers", "difftest/go/types/receiver-helpers/testdata/helpers_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
