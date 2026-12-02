package main

import (
	"bytes"
	"encoding/gob"
	"errors"
	"fmt"
	"log"
	"os"
	"strconv"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Bits            int
	Flags           [5]int
	Input, Expected string
}

func run() error {
	var rows []fixture
	var wire bytes.Buffer
	for _, bits := range []int{8, 16, 32, 64} {
		cutoff := uint64(1) << (bits - 1)
		forms := []string{strconv.FormatUint(cutoff-1, 10), strconv.FormatUint(cutoff, 10),
			"-" + strconv.FormatUint(cutoff, 10), "-" + strconv.FormatUint(cutoff+1, 10),
			"1.5", "18446744073709551616"}
		inputs := append([]string{"null", "true"}, forms...)
		for _, form := range append(forms, "+7", "07", "null", "-0") {
			inputs = append(inputs, strconv.Quote(form))
		}
		for mask := range 32 {
			var flags [5]int
			for i := range flags {
				flags[i] = mask >> i & 1
			}
			stringify := flags[0] == 1 || flags[1] == 1
			legacy, merge, format := flags[2] == 1, flags[3] == 1, flags[4] == 1
			for index, input := range inputs {
				output, value, status := "-7", int64(-7), "type"
				if stringify {
					output = strconv.Quote(output)
				}
				quoted := index >= 8
				switch {
				case format:
					output, status = "format", "format"
				case index == 0 || (quoted && stringify && legacy && index == 16):
					status = "ok"
					if !merge {
						value = 0
					}
				case index >= 2 && quoted == stringify:
					text := input
					if quoted {
						text, _ = strconv.Unquote(input)
					}
					n, err := strconv.ParseInt(text, 10, bits)
					switch {
					case quoted && !legacy && (index == 14 || index == 15):
						status = "syntax"
					case err == nil:
						value, status = n, "ok"
					case errors.Is(err, strconv.ErrRange):
						status = "range"
					default:
						status = "syntax"
					}
				}
				rows = append(rows, fixture{bits, flags, input, fmt.Sprintf("%s|%d|%s", output, value, status)})
				fmt.Fprintln(&wire, bits, flags[0], flags[1], flags[2], flags[3], flags[4], index)
			}
		}
	}
	for i, got := range check.LeanRows("godiff-json-v2-make-int-arshaler", len(rows), &wire) {
		if row := rows[i]; got != row.Expected {
			return fmt.Errorf("row %d %+v: Lean %q", i, row, got)
		}
	}
	f, err := os.CreateTemp("", "golean-make-int-arshaler-*")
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
	if err := os.Setenv("GOLEAN_MAKE_INT_ARSHALER", f.Name()); err != nil {
		return err
	}
	return check.TestInPackage("encoding/json/v2", "TestGoLeanMakeIntArshaler", "difftest/encoding/json/v2/make-int-arshaler/testdata/int_test.go")
}
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
