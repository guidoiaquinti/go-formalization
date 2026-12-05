package gob

import (
	"errors"
	"fmt"
	"os"
	"reflect"
	"strings"
	"testing"
)

type leanGobRefError struct{ code int }

func (*leanGobRefError) Error() string { panic("error text unexpectedly requested") }

type leanGobSliceError []byte

func (leanGobSliceError) Error() string { panic("slice error text unexpectedly requested") }

type leanGobValueError struct{ code int }

func (leanGobValueError) Error() string { panic("value error text unexpectedly requested") }

func TestGoLeanGobError(t *testing.T) {
	first := errors.New("shared text")
	second := errors.New("shared text")
	cases := []error{
		nil, (*leanGobRefError)(nil), &leanGobRefError{code: 1}, &leanGobRefError{code: 2},
		first, second, fmt.Errorf("wrapped: %w", first), leanGobValueError{code: -7},
		leanGobSliceError(nil), leanGobSliceError{}, leanGobSliceError{1, 2, 3},
	}
	var rows strings.Builder
	for i, input := range cases {
		got := func() (value any) {
			defer func() { value = recover() }()
			error_(input)
			return nil
		}()
		wrapper, ok := got.(gobError)
		if !ok {
			t.Fatalf("case %d: recovered type %T, want gobError", i, got)
		}
		if source, ok := input.(leanGobSliceError); ok {
			recovered, ok := wrapper.err.(leanGobSliceError)
			if !ok || (recovered == nil) != (source == nil) ||
				len(recovered) != len(source) || cap(recovered) != cap(source) ||
				reflect.ValueOf(recovered).Pointer() != reflect.ValueOf(source).Pointer() {
				t.Fatalf("case %d: wrapped slice header changed", i)
			}
			if len(source) != 0 {
				recovered[0] ^= 0xff
				if source[0] != recovered[0] {
					t.Fatalf("case %d: wrapped slice lost its backing alias", i)
				}
			}
		} else if wrapper.err != input {
			t.Fatalf("case %d: wrapped error type %T or identity changed", i, wrapper.err)
		}
		fmt.Fprintf(&rows, "%d|gobError %d\n", i, i)
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_GOB_ERROR_ROWS"), []byte(rows.String()), 0o600); err != nil {
		t.Fatal(err)
	}
}
