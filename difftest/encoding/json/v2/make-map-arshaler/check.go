package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Existing        bool
	Mask            int
	Input, Expected string
}

func expected(index int, existing bool, mask int) string {
	if index == 0 {
		return "nil|ok"
	}
	merge, legacy, allow := mask&1 != 0, mask&2 != 0, mask&4 != 0
	entries := make(map[int]int)
	if existing {
		entries[0], entries[9] = 7, 8
	}
	status := "ok"
	switch index {
	case 2:
		entries[0] = 1
	case 3, 7:
		if allow {
			entries[0] = 2
		} else {
			entries[0], status = 1, "duplicate"
		}
	case 4:
		status = "key"
		if legacy {
			entries[1] = 2
		}
	case 5, 6:
		if merge || !existing {
			entries[0] = 0
		}
		status = "value"
		if legacy {
			if index == 5 {
				entries[1] = 2
			} else if allow {
				entries[0] = 2
			} else {
				status = "duplicate"
			}
		}
	}
	var fields []string
	for _, key := range []int{0, 1, 9} {
		if value, ok := entries[key]; ok {
			fields = append(fields, fmt.Sprintf("%d:%d", key, value))
		}
	}
	return "{" + strings.Join(fields, ",") + "}|" + status
}

func run() error {
	var rows []fixture
	var wire bytes.Buffer
	inputs := []string{"null", "{}", `{"0":1}`, `{"0":1,"-0":2}`, `{"bad":1,"1":2}`,
		`{"0":true,"1":2}`, `{"0":true,"-0":2}`, `{"0":1,"0":2}`}
	for index, input := range inputs {
		for existing := range 2 {
			for mask := range 8 {
				rows = append(rows, fixture{existing == 1, mask, input, expected(index, existing == 1, mask)})
				fmt.Fprintln(&wire, index, existing, mask&1, mask>>1&1, mask>>2&1)
			}
		}
	}
	for i, got := range check.LeanRows("godiff-json-v2-make-map-arshaler", len(rows), &wire) {
		if row := rows[i]; got != row.Expected {
			return fmt.Errorf("row %d %+v: Lean %q", i, row, got)
		}
	}
	f, err := os.CreateTemp("", "golean-make-map-arshaler-*")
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
	if err := os.Setenv("GOLEAN_MAKE_MAP_ARSHALER", f.Name()); err != nil {
		return err
	}
	return check.TestInPackage("encoding/json/v2", "TestGoLeanMakeMapArshaler", "difftest/encoding/json/v2/make-map-arshaler/testdata/map_test.go")
}
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
