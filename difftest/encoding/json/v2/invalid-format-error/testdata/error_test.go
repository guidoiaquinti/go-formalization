package json

import (
	"bytes"
	"encoding/gob"
	"encoding/json/internal/jsonflags"
	"encoding/json/internal/jsonopts"
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"os"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanInvalidFormatError(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_INVALID_FORMAT_ERROR"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var rows []struct {
		Format, Expected string
		Mode             int
	}
	if err := gob.NewDecoder(f).Decode(&rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 20 {
		t.Fatalf("got %d cases, want 20", len(rows))
	}
	for _, row := range rows {
		var c coder
		var offset func() int64
		if row.Mode == 0 {
			e := jsontext.NewEncoder(new(bytes.Buffer))
			c, offset = e, e.OutputOffset
		} else {
			input := " true false"
			if row.Mode == 3 {
				input = " tX"
			}
			d := jsontext.NewDecoder(strings.NewReader(input))
			c, offset = d, d.InputOffset
		}
		opts := c.Options().(*jsonopts.Struct)
		opts.Format = row.Format
		if row.Mode >= 2 {
			opts.Flags.Set(jsonflags.ReportErrorsWithLegacySemantics | 1)
		}

		err := newInvalidFormatError(c, reflect.TypeFor[bool]())
		var semantic *SemanticError
		var syntax *jsontext.SyntacticError
		var got string
		switch {
		case errors.As(err, &semantic):
			var octets []string
			for _, b := range []byte(semantic.Err.Error()) {
				octets = append(octets, strconv.Itoa(int(b)))
			}
			got = fmt.Sprintf("%s %v %d %d %d|%s|%s", semantic.action, semantic.GoType,
				byte(semantic.JSONKind), semantic.ByteOffset, offset(), semantic.JSONPointer, strings.Join(octets, ","))
		case errors.As(err, &syntax):
			got = fmt.Sprintf("syntax %d", offset())
		default:
			t.Fatalf("row %+v: unexpected error %v", row, err)
		}
		if got != row.Expected {
			t.Fatalf("row %+v: got %q", row, got)
		}
	}
	t.Logf("%d newInvalidFormatError cases passed", len(rows))
}
