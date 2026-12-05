package tabwriter

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"slices"
	"testing"
)

type writerWriteProbe struct {
	calls        [][]byte
	mode, failAt int
	failure      error
}

func (p *writerWriteProbe) Write(data []byte) (int, error) {
	p.calls = append(p.calls, bytes.Clone(data))
	if len(p.calls) == p.failAt {
		switch p.mode {
		case 1:
			return len(data) - 1, nil
		case 3:
			return 0, p.failure
		}
	}
	return len(data), nil
}

func TestGoLeanWrite(t *testing.T) {
	data, err := os.ReadFile(os.Getenv("GOLEAN_TABWRITER_WRITE_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Input, Buffer                         []byte
		Strip, HTML, Debug, Mode, FailAt      int
		Count, Code, Pos, Size, Width, Closer int
		Lines                                 [][]struct{ Size, Width, Hard int }
		Calls                                 [][]byte
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	failure := errors.New("injected write failure")
	for i, tc := range cases {
		probe := writerWriteProbe{mode: tc.Mode, failAt: tc.FailAt, failure: failure}
		var flags uint
		if tc.Strip != 0 {
			flags |= StripEscape
		}
		if tc.HTML != 0 {
			flags |= FilterHTML
		}
		if tc.Debug != 0 {
			flags |= Debug
		}
		w := NewWriter(&probe, 2, 4, 1, ' ', flags)
		count, err := w.Write(tc.Input)
		var wantErr error
		switch tc.Code {
		case 1:
			wantErr = io.ErrShortWrite
		case 2:
			wantErr = failure
		}
		linesEqual := slices.EqualFunc(w.lines, tc.Lines, func(actual []cell, want []struct{ Size, Width, Hard int }) bool {
			return slices.EqualFunc(actual, want, func(got cell, expected struct{ Size, Width, Hard int }) bool {
				return got == (cell{size: expected.Size, width: expected.Width, htab: expected.Hard != 0})
			})
		})
		if count != tc.Count || err != wantErr || !bytes.Equal(w.buf, tc.Buffer) ||
			w.pos != tc.Pos || w.cell != (cell{size: tc.Size, width: tc.Width}) || w.endChar != byte(tc.Closer) ||
			!linesEqual || !slices.EqualFunc(probe.calls, tc.Calls, bytes.Equal) {
			t.Fatalf("case %d input %q: count %d err %v, buffer %q pos %d cell %+v closer %d lines %+v writes %q; want %+v",
				i, tc.Input, count, err, w.buf, w.pos, w.cell, w.endChar, w.lines, probe.calls, tc)
		}
	}
}
