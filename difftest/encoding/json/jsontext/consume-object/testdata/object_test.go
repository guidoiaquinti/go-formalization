package jsontext

import (
	"encoding/gob"
	"encoding/json/internal/jsonflags"
	"encoding/json/internal/jsonwire"
	"fmt"
	"io"
	"os"
	"strings"
	"testing"
)

func TestGoLeanConsumeObject(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_CONSUME_OBJECT"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var rows []struct {
		Input, Expected string
		Depth, Allow    int
	}
	if err := gob.NewDecoder(f).Decode(&rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 60008 {
		t.Fatalf("got %d cases, want 60008", len(rows))
	}
	for i, row := range rows {
		var d decoderState
		d.buf = []byte("p:" + row.Input)
		if row.Allow == 1 {
			d.Flags.Set(jsonflags.AllowDuplicateNames | 1)
		}
		var flags jsonwire.ValueFlags
		pos, err := d.consumeObject(&flags, 2, row.Depth)
		status, pointer := "ok", ""
		switch {
		case err == nil:
		case err == io.ErrUnexpectedEOF:
			status = "eof"
		case err == errMaxDepth:
			status = "depth"
		default:
			if suffix, ok := err.(*pointerSuffixError); ok {
				pointer = string(suffix.appendPointer(nil))
				switch {
				case suffix.error == ErrDuplicateName:
					status = "duplicate"
				case strings.Contains(suffix.Error(), "after object name"):
					status = "colon"
				default:
					status = "value"
				}
			} else if strings.Contains(err.Error(), "after object value") {
				status = "delimiter"
			} else {
				t.Fatalf("row %d %+v: unexpected error %v", i, row, err)
			}
		}
		if got := fmt.Sprintf("%d|%s|%s", pos, status, pointer); got != row.Expected ||
			d.previousOffsetEnd() != 0 || len(d.Namespaces) != 0 {
			t.Fatalf("row %d %+v: got %q with committed offset %d and %d namespaces",
				i, row, got, d.previousOffsetEnd(), len(d.Namespaces))
		}
	}
	t.Logf("%d decoderState.consumeObject cases passed", len(rows))
}
