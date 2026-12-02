package json

import (
	"bytes"
	"encoding/gob"
	"encoding/json/internal/jsonopts"
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"
)

func TestGoLeanInternalMarshalEncode(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_INTERNAL_MARSHAL_ENCODE"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var rows []struct {
		Shape, Mode, Initial int
		Expected             string
	}
	if err := gob.NewDecoder(f).Decode(&rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 48 {
		t.Fatalf("got %d cases, want 48", len(rows))
	}
	sentinel := errors.New("callback error")
	for _, row := range rows {
		value := row.Initial
		var input any
		switch row.Shape {
		case 1:
			input = (*int)(nil)
		case 2:
			input = value
		case 3:
			input = &value
		}
		var out bytes.Buffer
		e := jsontext.NewEncoder(&out)
		opts := e.Options().(*jsonopts.Struct)
		calls := 0
		if row.Mode != 0 {
			opts.Marshalers = MarshalToFunc(func(e *jsontext.Encoder, seen *int) error {
				calls++
				if *seen != row.Initial || (seen == &value) != (row.Shape == 3) {
					t.Fatalf("row %+v: wrong callback argument", row)
				}
				switch row.Mode {
				case 3:
					return errors.ErrUnsupported
				case 2:
					*seen++
					return sentinel
				default:
					*seen++
					return e.WriteToken(jsontext.Int(int64(*seen)))
				}
			})
		}
		err := marshalEncode(e, input, opts)
		output := strings.TrimSuffix(out.String(), "\n")
		if err != nil {
			if !errors.Is(err, sentinel) || out.Len() != 0 {
				t.Fatalf("row %+v: output %q, error %v", row, out.String(), err)
			}
			output = "callback"
		}
		if got := fmt.Sprintf("%d|%t|%s", value, calls == 1, output); got != row.Expected || calls > 1 {
			t.Fatalf("row %+v: got %q with %d calls", row, got, calls)
		}
	}
	t.Logf("%d marshalEncode cases passed", len(rows))
}
