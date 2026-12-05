package traceviewer

import (
	"bytes"
	"encoding/json"
	"internal/trace/traceviewer/format"
	"os"
	"testing"
)

func TestGoLeanEncodedSizes(t *testing.T) {
	data, err := os.ReadFile(os.Getenv("GOLEAN_TRACEVIEWER_SIZE_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Size, Length, Parent int
		ID                   uint
		Name                 []byte
		Estimate             int
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	var storage [256]byte
	for j := range storage {
		storage[j] = byte(j)
	}
	before := storage
	for i, tc := range cases {
		writer := countingWriter{size: tc.Size}
		payload := storage[:tc.Length]
		if n, err := writer.Write(payload); n != tc.Length || err != nil || writer.size != tc.Size+tc.Length ||
			!bytes.Equal(payload, before[:tc.Length]) {
			t.Fatalf("case %d: Write = %d, %v, stored size %d", i, n, err, writer.size)
		}
		frame := format.Frame{Name: string(tc.Name), Parent: tc.Parent}
		if got := stackFrameEncodedSize(tc.ID, frame); got != tc.Estimate {
			t.Fatalf("case %d: estimate %d, want %d", i, got, tc.Estimate)
		}
	}
}
