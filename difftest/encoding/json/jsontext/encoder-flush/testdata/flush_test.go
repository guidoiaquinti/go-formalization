package jsontext

import (
	"bytes"
	"encoding/gob"
	"encoding/json/internal/jsonflags"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"
)

var flushSentinel = errors.New("scripted write failure")

type flushWriter struct {
	profile int
	output  []byte
}

func (w *flushWriter) Write(data []byte) (int, error) {
	n, err := len(data), error(nil)
	switch w.profile {
	case 2:
		n, err = 0, flushSentinel
	case 3:
		n, err = min(n, 2), flushSentinel
	}
	w.output = append(w.output, data[:n]...)
	return n, err
}

func TestGoLeanEncoderFlush(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_ENCODER_FLUSH"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var rows []struct {
		Last                             uint64
		Profile, Depth, Offset, Capacity int
		Omit                             bool
		Data, Want                       string
	}
	if err := gob.NewDecoder(f).Decode(&rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) == 0 {
		t.Fatal("missing fixtures")
	}
	octets := func(b []byte) string {
		fields := make([]string, len(b))
		for i, v := range b {
			fields[i] = strconv.Itoa(int(v))
		}
		return strings.Join(fields, ",")
	}
	for i, r := range rows {
		var e encoderState
		e.Buf = append(make([]byte, 0, r.Capacity), r.Data...)
		e.baseOffset = int64(r.Offset)
		e.Tokens = stateMachine{Stack: make([]stateEntry, r.Depth-1), Last: stateEntry(r.Last)}
		if r.Omit {
			e.Flags.Set(jsonflags.OmitTopLevelNewline | 1)
		}
		sink := flushWriter{profile: r.Profile}
		b := bytes.NewBufferString("existing")
		if r.Profile == 4 {
			e.wr = b
		} else if r.Profile != 0 {
			e.wr = &sink
		}
		err := e.Flush()
		if err != nil && !errors.Is(err, flushSentinel) {
			t.Fatalf("row %d unexpected error %v", i, err)
		}
		sent := sink.output
		if r.Profile == 4 {
			sent = b.Bytes()[len("existing"):]
		}
		grew := r.Profile == 1 && cap(e.Buf) > r.Capacity
		got := fmt.Sprintf("%d %t %t|%s|%s", e.baseOffset, err != nil, grew, octets(e.Buf), octets(sent))
		if got != r.Want {
			t.Fatalf("row %d fixture %+v: Go %q, expected %q", i, r, got, r.Want)
		}
		if r.Profile == 4 && len(sent) > 0 && cap(e.Buf) > 0 && &e.Buf[:1][0] != &b.AvailableBuffer()[:1][0] {
			t.Fatalf("row %d: encoder did not adopt the available bytes.Buffer storage", i)
		}
	}
	t.Logf("%d flush cases passed", len(rows))
}
