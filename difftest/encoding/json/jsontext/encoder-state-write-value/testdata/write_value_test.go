package jsontext

import (
	"encoding/gob"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"
)

type goLeanValueWriter struct {
	accepted int
	err      error
	calls    int
	output   []byte
}

func (w *goLeanValueWriter) Write(p []byte) (int, error) {
	w.calls++
	n := min(len(p), w.accepted)
	w.output = append(w.output, p[:n]...)
	return n, w.err
}

func TestGoLeanEncoderStateValue(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_ENCODER_STATE_VALUE"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var rows []struct {
		Input    string
		Accepted int
		Failed   bool
		Expected string
	}
	if err := gob.NewDecoder(f).Decode(&rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) == 0 {
		t.Fatal("missing fixtures")
	}
	sentinel := errors.New("scripted token write error")
	for _, row := range rows {
		writer := &goLeanValueWriter{accepted: row.Accepted}
		if row.Failed {
			writer.err = sentinel
		}
		e := &NewEncoder(writer).s
		e.maxValue = 2
		err := e.WriteValue(Value(row.Input))
		status, calls := "ok", 1
		var wrapped *ioError
		var syntax *SyntacticError
		switch {
		case err == nil:
		case errors.As(err, &syntax):
			status, calls = "syntax", 0
		case errors.As(err, &wrapped) && errors.Is(err, sentinel):
			status = "io"
		default:
			t.Fatalf("fixture %+v: error %v", row, err)
		}
		octets := func(data []byte) string {
			fields := make([]string, 0, len(data))
			for _, b := range data {
				fields = append(fields, strconv.Itoa(int(b)))
			}
			return strings.Join(fields, ",")
		}
		_, length := e.Tokens.DepthLength()
		got := fmt.Sprintf("%s %d %d %d|%s|%s", status, e.maxValue, length, e.baseOffset,
			octets(e.Buf), octets(writer.output))
		if got != row.Expected || writer.calls != calls {
			t.Fatalf("fixture %+v: got %q and %d calls", row, got, writer.calls)
		}
	}
}
