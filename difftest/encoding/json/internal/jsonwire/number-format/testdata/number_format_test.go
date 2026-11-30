package jsonwire_test

import (
	"encoding/gob"
	"encoding/json/internal/jsonflags"
	"encoding/json/internal/jsonwire"
	"encoding/json/jsontext"
	"fmt"
	"io"
	"math"
	"os"
	"strings"
	"testing"
)

type numberFormatFixture struct {
	Bits                                        uint64
	Width, Flags                                int
	Dst, Src, Wire, Public, Reformatted, Status string
	End                                         int
}

func appendResult(fn func([]byte, float64, int) []byte, c numberFormatFixture) (output string) {
	defer func() {
		if value := recover(); value != nil {
			output = fmt.Sprint(value)
		}
	}()
	return string(fn([]byte(c.Dst), math.Float64frombits(c.Bits), c.Width))
}

func formatError(err error) string {
	switch {
	case err == nil:
		return "ok"
	case err == io.ErrUnexpectedEOF:
		return "eof"
	case strings.HasPrefix(err.Error(), "invalid character ") && strings.HasSuffix(err.Error(), " in number (expecting digit)"):
		return "invalid"
	default:
		return err.Error()
	}
}

func TestGoLeanNumberFormat(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_JSONWIRE_NUMBER_FORMAT"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()

	decoder := gob.NewDecoder(file)
	for i := 0; ; i++ {
		var c numberFormatFixture
		if err := decoder.Decode(&c); err != nil {
			if err == io.EOF {
				t.Logf("%d pinned observations per declaration", i)
				return
			}
			t.Fatal(err)
		}
		if got := appendResult(jsonwire.AppendFloat, c); got != c.Wire {
			t.Fatalf("case %d %+v: wire got %q, want %q", i, c, got, c.Wire)
		}
		if got := appendResult(jsontext.AppendFloat, c); got != c.Public {
			t.Fatalf("case %d %+v: public got %q, want %q", i, c, got, c.Public)
		}
		var flags jsonflags.Flags
		if c.Flags&1 != 0 {
			flags.Set(jsonflags.CanonicalizeRawInts | 1)
		}
		if c.Flags&2 != 0 {
			flags.Set(jsonflags.CanonicalizeRawFloats | 1)
		}
		out, n, err := jsonwire.ReformatNumber([]byte(c.Dst), []byte(c.Src), &flags)
		if string(out) != c.Reformatted || n != c.End || formatError(err) != c.Status {
			t.Fatalf("case %d %+v: reformat got %q, %d, %v", i, c, out, n, err)
		}
	}
}
