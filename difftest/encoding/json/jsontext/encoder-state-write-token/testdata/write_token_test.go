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

type goLeanTokenWriter struct {
	accepted int
	err      error
	calls    int
	output   []byte
}

func (w *goLeanTokenWriter) Write(p []byte) (int, error) {
	w.calls++
	n := min(len(p), w.accepted)
	w.output = append(w.output, p[:n]...)
	return n, w.err
}

func TestGoLeanEncoderStateToken(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_ENCODER_STATE_TOKEN"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var rows []struct {
		Kind, Accepted int
		Failed         bool
		Expected       string
	}
	if err := gob.NewDecoder(f).Decode(&rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) == 0 {
		t.Fatal("missing fixtures")
	}
	sentinel := errors.New("scripted token write error")
	for _, row := range rows {
		writer := &goLeanTokenWriter{accepted: row.Accepted}
		if row.Failed {
			writer.err = sentinel
		}
		e := &NewEncoder(writer).s
		err := e.WriteToken([]Token{Null, False, True}[row.Kind])
		var wrapped *ioError
		if (row.Failed && (!errors.As(err, &wrapped) || !errors.Is(err, sentinel))) ||
			(!row.Failed && err != nil) {
			t.Fatalf("fixture %+v: error %v", row, err)
		}
		fields := make([]string, 0, len(writer.output))
		for _, b := range writer.output {
			fields = append(fields, strconv.Itoa(int(b)))
		}
		_, length := e.Tokens.DepthLength()
		pending := strings.ReplaceAll(string(e.Buf), "\n", "\\n")
		got := fmt.Sprintf("%d %d %t|%s|%s", length, e.baseOffset,
			err != nil, pending, strings.Join(fields, ","))
		if got != row.Expected || writer.calls != 1 {
			t.Fatalf("fixture %+v: got %q and %d calls", row, got, writer.calls)
		}
	}
}
