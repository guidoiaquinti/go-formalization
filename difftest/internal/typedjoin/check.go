// Package typedjoin checks the finite callback-list matrix shared by the join declarations.
package typedjoin

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	Codes    [3]int
	Expected string
}

func Run(binary, name string, overlay ...string) error {
	var rows []fixture
	var wire bytes.Buffer
	for a := range 6 {
		for b := range 6 {
			for c := range 6 {
				codes := [3]int{a, b, c}
				var callbacks []string
				fromAny := false
				for i, code := range codes {
					fromAny = fromAny || code == 2 || code == 4
					if code >= 3 {
						callbacks = append(callbacks, strconv.Itoa(2*i))
					}
					if code == 5 {
						callbacks = append(callbacks, strconv.Itoa(2*i+1))
					}
				}
				expected := "nil"
				if len(callbacks) != 0 {
					expected = fmt.Sprintf("%t|%s", fromAny, strings.Join(callbacks, ","))
				}
				rows = append(rows, fixture{codes, expected})
				fmt.Fprintln(&wire, a, b, c)
			}
		}
	}
	for i, got := range check.LeanRows(binary, len(rows), &wire) {
		if row := rows[i]; got != row.Expected {
			return fmt.Errorf("row %d %+v: Lean %q", i, row, got)
		}
	}
	f, err := os.CreateTemp("", "golean-new-typed-arshalers-*")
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
	if err := os.Setenv("GOLEAN_NEW_TYPED_ARSHALERS", f.Name()); err != nil {
		return err
	}
	return check.TestInPackage("encoding/json/v2", name, overlay...)
}
