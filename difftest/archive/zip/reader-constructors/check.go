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
	Mode, Input, Secure, SizeMode, Status int
	Name, Comment, Want                   string
}

func main() {
	var rows []fixture
	names := []string{"", "leaf", "path/leaf", "path/", "../leaf", "/absolute", "some\\name", "é"}
	comments := []string{"", "end-marker\x00", "comment with unicode \U0001f642"}
	for mode := range 2 {
		for secure := range 2 {
			for _, name := range names {
				for _, comment := range comments {
					status := 0
					if secure == 1 && (name == "../leaf" || name == "/absolute" || name == "some\\name") {
						status = 1
					}
					rows = append(rows, fixture{Mode: mode, Secure: secure, Status: status, Name: name, Comment: comment})
				}
			}
		}
	}
	for _, size := range []int{0, 1, 2, 3} {
		for kind := range 3 {
			status := 0
			if kind == 1 || size == 2 {
				status = 2
			}
			if kind == 2 {
				status = 3
			}
			rows = append(rows, fixture{Mode: 0, Input: kind, SizeMode: size, Status: status, Name: "entry"})
		}
	}
	rows = append(rows, fixture{Mode: 1, Input: 1, Status: 2}, fixture{Mode: 1, Input: 2})
	for status := range 3 {
		rows = append(rows, fixture{Mode: 2, Status: status})
	}

	file, err := os.CreateTemp("", "zip-reader-constructors-*.gob")
	must(err)
	defer os.Remove(file.Name())
	var input bytes.Buffer
	for _, c := range rows {
		size := 1
		if c.SizeMode == 1 || c.SizeMode == 3 {
			size = -1
		}
		if c.SizeMode == 2 {
			size = 0
		}
		opened := 1
		if c.Mode == 1 && c.Input == 2 {
			opened = 0
		}
		fmt.Fprintln(&input, c.Mode, size, opened, 1, c.Status)
	}
	encoder := gob.NewEncoder(file)
	for i, result := range check.LeanRows("godiff-zip-reader-constructors", len(rows), &input) {
		rows[i].Want = result
		must(encoder.Encode(rows[i]))
	}
	must(file.Close())
	fmt.Printf("%d fixed reader constructor and close fixtures\n", len(rows))
	must(os.Setenv("GOLEAN_ZIP_READER_CONSTRUCTORS", file.Name()))
	must(check.TestInPackage("archive/zip", "TestGoLeanReaderConstructors", "difftest/archive/zip/reader-constructors/testdata/reader_test.go"))
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
