package jsontext

import (
	"encoding/gob"
	"encoding/json/internal/jsonwire"
	"fmt"
	"io"
	"os"
	"strings"
	"testing"
)

func TestGoLeanConsumeArray(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_CONSUME_ARRAY"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var rows []struct {
		Input, Expected string
		Depth           int
	}
	if err := gob.NewDecoder(f).Decode(&rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 60007 {
		t.Fatalf("got %d cases, want 60007", len(rows))
	}
	for i, row := range rows {
		var d decoderState
		d.buf = []byte("p:" + row.Input)
		var flags jsonwire.ValueFlags
		pos, err := d.consumeArray(&flags, 2, row.Depth)
		status := "ok"
		switch {
		case err == nil:
		case err == io.ErrUnexpectedEOF:
			status = "eof"
		case err == errMaxDepth:
			status = "depth"
		default:
			if suffix, ok := err.(*pointerSuffixError); ok {
				status = "element" + string(suffix.appendPointer(nil))
			} else if strings.Contains(err.Error(), "after array element") {
				status = "delimiter"
			} else {
				t.Fatalf("row %d %+v: unexpected error %v", i, row, err)
			}
		}
		if got := fmt.Sprintf("%d|%s", pos, status); got != row.Expected || d.previousOffsetEnd() != 0 {
			t.Fatalf("row %d %+v: got %q with committed offset %d", i, row, got, d.previousOffsetEnd())
		}
	}
	t.Logf("%d decoderState.consumeArray cases passed", len(rows))
}
