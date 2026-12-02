package json

import (
	"encoding/gob"
	"encoding/json/internal"
	"encoding/json/internal/jsonflags"
	"encoding/json/internal/jsonopts"
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"testing"
)

func TestGoLeanInternalUnmarshalDecode(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_INTERNAL_UNMARSHAL_DECODE"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var rows []struct {
		Valid, Legacy, Last, Custom int
		Input, Expected             string
	}
	if err := gob.NewDecoder(f).Decode(&rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 64 {
		t.Fatalf("got %d cases, want 64", len(rows))
	}
	for _, row := range rows {
		d := jsontext.NewDecoder(strings.NewReader(row.Input))
		opts := d.Options().(*jsonopts.Struct)
		if row.Legacy == 1 {
			opts.Flags.Set(jsonflags.ReportErrorsWithLegacySemantics | 1)
		}
		value, calls := 19, 0
		destination := &value
		if row.Valid == 0 {
			destination = nil
		}
		if row.Custom == 1 {
			opts.Unmarshalers = UnmarshalFunc(func(raw []byte, ptr *int) error {
				if ptr != &value || (string(raw) != "7" && string(raw) != `"wrong"`) {
					t.Fatalf("row %+v: unexpected callback argument %q", row, raw)
				}
				calls++
				*ptr = 42
				return nil
			})
		}
		err := unmarshalDecode(d, destination, opts, row.Last == 1)
		var syntax *jsontext.SyntacticError
		var semantic *SemanticError
		status := "ok"
		switch {
		case err == nil:
		case err == io.EOF:
			status = "eof"
		case errors.As(err, &syntax):
			status = "syntax"
			if errors.Is(err, io.ErrUnexpectedEOF) {
				status = "unexpected"
				if syntax.ByteOffset != int64(len(row.Input)) {
					t.Fatalf("row %+v: unexpected EOF offset %d", row, syntax.ByteOffset)
				}
			}
		case errors.Is(err, internal.ErrNonNilReference):
			status = "reference"
		case errors.As(err, &semantic):
			status = "type"
		default:
			t.Fatalf("row %+v: unexpected error %v", row, err)
		}
		if got := fmt.Sprintf("%d|%d|%t|%s", value, d.InputOffset(), calls == 1, status); got != row.Expected || calls > 1 {
			t.Fatalf("row %+v: got %q with %d calls", row, got, calls)
		}
	}
	t.Logf("%d unmarshalDecode cases passed", len(rows))
}
