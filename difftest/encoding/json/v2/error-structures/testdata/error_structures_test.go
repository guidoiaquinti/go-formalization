package json

import (
	"bufio"
	"encoding/gob"
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"io"
	"os"
	"reflect"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanErrorStructures(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_JSONV2_ERROR_STRUCTURES"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	count := 61200
	if override := os.Getenv("GOLEAN_JSONV2_ERROR_STRUCTURES_COUNT"); override != "" {
		count, err = strconv.Atoi(override)
		if err != nil || count <= 0 {
			t.Fatalf("invalid replay count %q", override)
		}
	}
	dec := gob.NewDecoder(bufio.NewReader(f))
	causes := []error{nil, io.EOF, errors.New("semantic fixture cause")}
	render := func(offset int64, pointer jsontext.Pointer) string {
		cells := make([]string, len(pointer))
		for i, b := range []byte(pointer) {
			cells[i] = strconv.Itoa(int(b))
		}
		return fmt.Sprintf("%d:%s", offset, strings.Join(cells, ","))
	}
	for n := 0; ; n++ {
		var r struct {
			Mode, Underlying                 int
			Offset, InnerOffset              int64
			HasName                          bool
			Outer, Inner, Name, Quoted, Want string
		}
		if err := dec.Decode(&r); err == io.EOF && n == count {
			t.Logf("%d pinned error structure rows", n)
			return
		} else if err != nil {
			t.Fatalf("row %d: %v", n, err)
		}
		cause := causes[r.Underlying]
		outer := &SemanticError{ByteOffset: r.Offset, JSONPointer: jsontext.Pointer(r.Outer), GoType: reflect.TypeFor[int](), action: "marshal", JSONKind: '{'}
		payload := jsontext.Value("531")
		inner := &SemanticError{ByteOffset: r.InnerOffset, JSONPointer: jsontext.Pointer(r.Inner), GoType: reflect.TypeFor[string](), action: "unmarshal", JSONKind: '0', JSONValue: payload, Err: cause}
		var input error
		switch r.Mode {
		case 0:
			outer.Err = inner
			input = outer
		case 1:
			outer.Err = fmt.Errorf("transparent wrapper: %w", inner)
			input = outer
		case 2:
			input = fmt.Errorf("wrapped outer: %w", outer)
			outer.Err = inner
		case 3:
			input = nil
		}
		oldOuterErr := outer.Err
		if result := collapseSemanticErrors(input); result != input {
			t.Fatalf("row %d: collapse changed interface identity", n)
		}
		if r.Mode == 0 {
			if inner.Err != cause || outer.Err != cause || outer.GoType != inner.GoType || outer.GoType != reflect.TypeFor[string]() ||
				outer.action != "unmarshal" || outer.JSONKind != '0' || len(outer.JSONValue) != len(payload) || &outer.JSONValue[0] != &payload[0] {
				t.Fatalf("row %d: collapse did not copy inner metadata", n)
			}
		} else if outer.Err != oldOuterErr || inner.Err != cause || outer.GoType != reflect.TypeFor[int]() || outer.action != "marshal" || outer.JSONKind != '{' || outer.JSONValue != nil {
			t.Fatalf("row %d: non-direct collapse mutated metadata", n)
		}

		unwrapped := func() (label string) {
			defer func() {
				if p := recover(); p != nil {
					failure, ok := p.(runtime.Error)
					if !ok || !strings.Contains(failure.Error(), "nil pointer dereference") {
						panic(p)
					}
					label = "nil pointer"
				}
			}()
			ptr := inner
			if r.Mode == 3 {
				ptr = nil
			}
			got := ptr.Unwrap()
			if got != cause {
				t.Fatalf("row %d: Unwrap lost error identity", n)
			}
			return strconv.Itoa(r.Underlying)
		}()
		var quotedName []byte
		if r.HasName && r.Quoted != "" {
			quotedName = []byte(r.Quoted)
		} else if r.HasName {
			var err error
			quotedName, err = Marshal(r.Name)
			if err != nil {
				t.Fatal(err)
			}
		}
		duplicate, ok := newDuplicateNameError(jsontext.Pointer(r.Outer), quotedName, r.Offset).(*jsontext.SyntacticError)
		if !ok || duplicate.Err != jsontext.ErrDuplicateName {
			t.Fatalf("row %d: invalid duplicate name error", n)
		}
		got := strings.Join([]string{render(outer.ByteOffset, outer.JSONPointer), render(inner.ByteOffset, inner.JSONPointer), unwrapped, render(duplicate.ByteOffset, duplicate.JSONPointer)}, "|")
		if got != r.Want {
			t.Fatalf("row %d: Go %q, Lean %q", n, got, r.Want)
		}
	}
}
