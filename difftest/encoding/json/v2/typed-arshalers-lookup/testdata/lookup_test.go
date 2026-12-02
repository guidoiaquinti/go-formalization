package json

import (
	"encoding/gob"
	"encoding/json/internal/jsonopts"
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"os"
	"reflect"
	"strconv"
	"testing"
)

func TestGoLeanTypedArshalersLookup(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_TYPED_ARSHALERS_LOOKUP"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var rows []struct {
		NilTable bool
		Codes    [3]int
		Expected string
	}
	if err := gob.NewDecoder(f).Decode(&rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 217 {
		t.Fatalf("got %d cases, want 217", len(rows))
	}
	failure := errors.New("callback failure")
	boolType := reflect.TypeFor[bool]()
	for _, row := range rows {
		var table *typedMarshalers
		var trace string
		if !row.NilTable {
			table = new(typedMarshalers)
			for index, code := range row.Codes {
				target := boolType
				if code == 0 {
					target = reflect.TypeFor[string]()
				}
				table.fncVals = append(table.fncVals, typedMarshaler{
					typ:     target,
					maySkip: code >= 3,
					fnc: func(*jsontext.Encoder, addressableValue, *jsonopts.Struct) error {
						trace += strconv.Itoa(index)
						switch code {
						case 2, 5:
							return failure
						case 3:
							return fmt.Errorf("skip: %w", errors.ErrUnsupported)
						default:
							return nil
						}
					},
				})
			}
		}
		var outputs [2]string
		for i := range outputs {
			trace = ""
			fn, found := table.lookup(func(*jsontext.Encoder, addressableValue, *jsonopts.Struct) error {
				trace += strconv.Itoa(i + 3)
				return nil
			}, boolType)
			err := fn(nil, addressableValue{}, nil)
			if err != nil && err != failure {
				t.Fatalf("row %+v: unexpected error %v", row, err)
			}
			outputs[i] = fmt.Sprintf("%t:%s:%t", found, trace, err == nil)
		}
		if got := outputs[0] + "|" + outputs[1]; got != row.Expected {
			t.Fatalf("row %+v: got %q", row, got)
		}
	}
	t.Logf("%d typedArshalers.lookup cases passed", len(rows))
}
