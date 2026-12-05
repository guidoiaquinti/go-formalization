package raw

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"internal/trace/tracev2"
	"internal/trace/version"
	"io"
	"os"
	"slices"
	"testing"
)

func TestGoLeanReaderReadEvent(t *testing.T) {
	data, err := os.ReadFile(os.Getenv("GOLEAN_TRACE_BINARY_EVENT_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Input, Payload, Rest []byte
		Args                 []uint64
		Kind                 tracev2.EventType
		Status               string
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	_, overflow := binary.ReadUvarint(bytes.NewReader(bytes.Repeat([]byte{128}, 10)))
	for i, tc := range cases {
		stream := bufio.NewReader(bytes.NewReader(tc.Input))
		reader := Reader{r: stream, v: version.Go126, specs: version.Go126.Specs()}
		got, err := reader.ReadEvent()
		validError := false
		var ver version.Version
		switch tc.Status {
		case "ok":
			validError, ver = err == nil, version.Go126
		case "eof":
			validError = err == io.EOF
		case "truncated":
			validError = err == io.ErrUnexpectedEOF
		case "overflow":
			validError = err == overflow
		case "invalid":
			validError = err != nil && err.Error() == fmt.Sprintf("invalid event type: %d", tc.Input[0])
		}
		if !validError || got.Version != ver || got.Ev != tc.Kind ||
			!slices.Equal(got.Args, tc.Args) || (got.Args == nil) != (tc.Args == nil) ||
			!bytes.Equal(got.Data, tc.Payload) || (got.Data == nil) != (tc.Payload == nil) {
			t.Fatalf("case %d input %x: ReadEvent() = %+v, %v; want %+v", i, tc.Input, got, err, tc)
		}
		rest, err := io.ReadAll(stream)
		if err != nil || !bytes.Equal(rest, tc.Rest) {
			t.Fatalf("case %d: remaining bytes %x, %v, want %x", i, rest, err, tc.Rest)
		}
	}
}
