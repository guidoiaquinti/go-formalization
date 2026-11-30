package time_test

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

func binaryBytes(raw []byte) string {
	cells := make([]string, len(raw))
	for i, b := range raw {
		cells[i] = strconv.Itoa(int(b))
	}
	return strings.Join(cells, ",")
}

func binaryResult(raw []byte, err error) string {
	if err != nil {
		if raw != nil {
			panic("marshal returned nonnil bytes on failure")
		}
		return err.Error()
	}
	return binaryBytes(raw)
}

func decodeBinary(data []byte, offset int, gob bool) string {
	words, o, err := time.GoLeanBinaryDecodeTime(data, offset, gob)
	if err != nil {
		return err.Error()
	}
	return fmt.Sprintf("%d,%d,%d,%d", words[0], words[1], words[2], o)
}

func TestGoLeanBinaryFormat(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_TIME_BINARY_FORMAT"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := json.NewDecoder(f)
	for i := 0; ; i++ {
		var row struct {
			Wall, Ext                 uint64
			UTC                       bool
			Offset, LocalOffset, Size int
			Back, Data                []byte
			Want                      string
		}
		if err := dec.Decode(&row); err != nil {
			if err == io.EOF && i > 0 {
				t.Logf("%d pinned rows per declaration", i)
				return
			}
			t.Fatal(err)
		}
		tm := time.GoLeanBinaryEncodeTime(row.Wall, row.Ext, row.UTC, row.Offset)
		old := slices.Clone(row.Back)
		initial := old[:row.Size:len(old)]
		out, err := tm.AppendBinary(initial)
		shared := len(old) == 0 && cap(out) == 0 || len(old) > 0 && cap(out) > 0 && &old[0] == &out[:1][0]
		message := ""
		if err != nil {
			if !shared || !slices.Equal(initial, out) || !slices.Equal(old, row.Back) {
				t.Fatal("append error changed destination")
			}
			message = err.Error()
		}
		appendWire := fmt.Sprintf("%s:%s:%t:%s", binaryBytes(out), binaryBytes(old), shared, message)
		got := strings.Join([]string{appendWire, binaryResult(tm.MarshalBinary()), binaryResult(tm.GobEncode()),
			decodeBinary(row.Data, row.LocalOffset, false), decodeBinary(row.Data, row.LocalOffset, true)}, "|")
		if got != row.Want {
			t.Fatalf("row %d %+v: Go %q, Lean %q", i, row, got, row.Want)
		}
	}
}
