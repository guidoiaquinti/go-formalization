package raw

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"encoding/json"
	"io"
	"os"
	"slices"
	"testing"
)

func TestGoLeanReaderReadArgs(t *testing.T) {
	data, err := os.ReadFile(os.Getenv("GOLEAN_TRACE_BINARY_ARGS_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Input, Rest []byte
		Count       int
		Values      []uint64
		Error       string
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	_, overflow := binary.ReadUvarint(bytes.NewReader(bytes.Repeat([]byte{128}, 10)))
	for i, tc := range cases {
		stream := bufio.NewReader(bytes.NewReader(tc.Input))
		reader := Reader{r: stream}
		values, err := reader.readArgs(tc.Count)
		var wantErr error
		switch tc.Error {
		case "eof":
			wantErr = io.EOF
		case "truncated":
			wantErr = io.ErrUnexpectedEOF
		case "overflow":
			wantErr = overflow
		}
		if !slices.Equal(values, tc.Values) || (values == nil) != (tc.Values == nil) || err != wantErr {
			t.Fatalf("case %d readArgs(%d) on %x = (%#v, %v), want (%#v, %v)", i, tc.Count, tc.Input, values, err, tc.Values, wantErr)
		}
		rest, err := io.ReadAll(stream)
		if err != nil || !bytes.Equal(rest, tc.Rest) {
			t.Fatalf("case %d: remaining bytes %x, %v, want %x", i, rest, err, tc.Rest)
		}
	}
}
