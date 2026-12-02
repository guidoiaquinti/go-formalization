package jsontext

import (
	"encoding/gob"
	"encoding/json/internal/jsonflags"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanReformatObject(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_REFORMAT_OBJECT"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var rows []struct {
		Input, Expected                 string
		Comma, Colon, Multi, Dup, Depth int
	}
	if err := gob.NewDecoder(f).Decode(&rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) == 0 {
		t.Fatal("missing fixtures")
	}
	for i, row := range rows {
		var e encoderState
		e.Indent = "  "
		for j, flag := range []jsonflags.Bools{jsonflags.SpaceAfterComma, jsonflags.SpaceAfterColon,
			jsonflags.Multiline, jsonflags.AllowDuplicateNames} {
			if [4]int{row.Comma, row.Colon, row.Multi, row.Dup}[j] == 1 {
				e.Flags.Set(flag | 1)
			}
		}
		out, n, err := e.reformatObject([]byte("p:"), Value(row.Input), row.Depth)
		status := "ok"
		switch {
		case err == nil:
		case err == errMaxDepth:
			status = "depth"
		case err == io.ErrUnexpectedEOF:
			status = "eof"
		default:
			suffix, ok := err.(*pointerSuffixError)
			if !ok {
				t.Fatalf("row %d: unexpected error %v", i, err)
			}
			switch {
			case suffix.error == ErrDuplicateName:
				status = "duplicate"
			case strings.Contains(suffix.Error(), "after object name"):
				status = "colon"
			default:
				status = "value"
			}
		}
		var octets []string
		for _, b := range out {
			octets = append(octets, strconv.Itoa(int(b)))
		}
		got := fmt.Sprintf("%d|%s|%s", n, status, strings.Join(octets, ","))
		if got != row.Expected || len(e.Namespaces) != 0 {
			t.Fatalf("row %d %+v: got %q with %d namespaces", i, row, got, len(e.Namespaces))
		}
	}
	t.Logf("%d encoderState.reformatObject cases passed", len(rows))
}
