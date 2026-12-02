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
		maximum := (uint64(1) << bits) - 1
		overflow := "18446744073709551616"
		next := overflow
		if bits < 64 {
			next = strconv.FormatUint(maximum+1, 10)
		}
		forms := []string{"0", strconv.FormatUint(maximum, 10), next, "-1", "-0", "1.5"}
		inputs := append([]string{"null", "true"}, forms...)
		for _, form := range append(forms, "+7", "07", "null", overflow) {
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
				output, value, status := "7", uint64(7), "type"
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
					n, err := strconv.ParseUint(text, 10, bits)
					switch {
					case quoted && !legacy && index == 15:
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
	for i, got := range check.LeanRows("godiff-json-v2-make-uint-arshaler", len(rows), &wire) {
		if row := rows[i]; got != row.Expected {
			return fmt.Errorf("row %d %+v: Lean %q", i, row, got)
		}
	}
	f, err := os.CreateTemp("", "golean-make-uint-arshaler-*")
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
	if err := os.Setenv("GOLEAN_MAKE_UINT_ARSHALER", f.Name()); err != nil {
		return err
	}
	return check.TestInPackage("encoding/json/v2", "TestGoLeanMakeUintArshaler", "difftest/encoding/json/v2/make-uint-arshaler/testdata/uint_test.go")
}
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
