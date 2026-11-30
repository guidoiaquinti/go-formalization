package main

import (
	"bytes"
	"fmt"
	"log"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

func main() {
	rows := []struct {
		topology, want string
		unsorted       string
		closeErr       bool
	}{
		{"0 7 9 1 1 88", "1|nil|7", "", false},
		{"1 4 9 1 1 88", "3|nil|4", "", true},
		{"1 0 9 0", "3|0|", "", true},
		{"1 0 9 7 2 97 97 1 255 1 98 1 65 0 1 97 1 97", "3|7|;65;97;97;97,97;98;255", "3|7|97,97;255;98;65;;97;97", true},
		{"1 0 0 4 2 0 255 2 0 0 1 0 1 128", "3|4|0;0,0;0,255;128", "3|4|0,255;0,0;0;128", false},
	}
	var model bytes.Buffer
	for _, r := range rows {
		fmt.Fprintln(&model, r.topology)
	}
	var skipSort, reportClose int
	for i, got := range check.LeanRows("godiff-path-filepath-read-dir-names", len(rows), &model) {
		r := rows[i]
		if got != r.want {
			log.Fatalf("row %d: got %q want %q", i, got, r.want)
		}
		if r.unsorted != "" && r.unsorted != r.want {
			skipSort++
		}
		if r.closeErr && r.want != "3|nil|9" {
			reportClose++
		}
	}
	if skipSort != 2 || reportClose != 3 {
		log.Fatalf("mutant failures: skip sort=%d report close=%d, want 2 and 3",
			skipSort, reportClose)
	}
	const dir = "difftest/path/filepath/read-dir-names/testdata/"
	if err := check.TestInPackage("path/filepath", "TestGoLeanReadDirNames", dir+"bridge_test.go", dir+"read_dir_names_test.go"); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("readDirNames passed %d model outcomes and four host fixtures; mutants failed %d and %d\n",
		len(rows), skipSort, reportClose)
}
