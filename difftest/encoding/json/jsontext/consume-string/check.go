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
	Data, Want   string
	Split        int
	Strict, Fail bool
}

func run() error {
	var rows []fixture
	var wire bytes.Buffer
	add := func(data string) {
		for split := 0; split <= len(data); split++ {
			for strict := range 2 {
				for fail := range 2 {
					rows = append(rows, fixture{Data: data, Split: split, Strict: strict != 0, Fail: fail != 0})
					fmt.Fprint(&wire, split, " ", strict, " ", fail)
					for _, b := range []byte(data) {
						fmt.Fprint(&wire, " ", b)
					}
					fmt.Fprintln(&wire)
				}
			}
		}
	}
	for _, input := range []string{`""`, `"abc"`, `"a\t\u0061"`, `"\ud83d\ude00"`, `"\ud800x"`, `"\u12x4"`, `"é☀😀"x`, "bad"} {
		for i := 0; i <= len(input); i++ {
			add(input[:i])
		}
	}
	for b := range 256 {
		add("\"" + string([]byte{byte(b)}) + "\"")
		add("\"\\" + string([]byte{byte(b)}) + "\"")
	}
	for i, got := range check.LeanRows("godiff-jsontext-consume-string", len(rows), &wire) {
		rows[i].Want = got
	}
	f, err := os.CreateTemp("", "golean-json-string-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	err = gob.NewEncoder(f).Encode(rows)
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	if err := os.Setenv("GOLEAN_DECODER_STRING", f.Name()); err != nil {
		return err
	}
	return check.TestInPackage("encoding/json/jsontext", "TestGoLeanDecoderString", "difftest/encoding/json/jsontext/consume-string/testdata/string_test.go")
}
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
