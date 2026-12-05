package raw

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"encoding/json"
	"io"
	"os"
	"testing"
)

func TestGoLeanReaderReadData(t *testing.T) {
	data, err := os.ReadFile(os.Getenv("GOLEAN_TRACE_BINARY_DATA_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Input, Payload, Rest []byte
		Error                string
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	_, overflow := binary.ReadUvarint(bytes.NewReader(bytes.Repeat([]byte{128}, 10)))
	for i, tc := range cases {
		stream := bufio.NewReader(bytes.NewReader(tc.Input))
		reader := Reader{r: stream}
		payload, err := reader.readData()
		var wantErr error
		switch tc.Error {
		case "eof":
			wantErr = io.EOF
		case "truncated":
			wantErr = io.ErrUnexpectedEOF
		case "overflow":
			wantErr = overflow
		}
		if !bytes.Equal(payload, tc.Payload) || (payload == nil) != (len(tc.Payload) == 0) || err != wantErr {
			t.Fatalf("case %d readData on %x = (%#v, %v), want bytes %x, error %v", i, tc.Input, payload, err, tc.Payload, wantErr)
		}
		rest, err := io.ReadAll(stream)
		if err != nil || !bytes.Equal(rest, tc.Rest) {
			t.Fatalf("case %d: remaining bytes %x, %v, want %x", i, rest, err, tc.Rest)
		}
	}
}
