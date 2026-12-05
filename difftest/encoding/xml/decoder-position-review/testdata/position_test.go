package xml

import (
	"bytes"
	"strings"
	"testing"
)

func TestGoLeanDecoderPositionReview(t *testing.T) {
	reader := NewDecoder(strings.NewReader("<r>é\nx</r>"))
	for _, want := range []struct {
		offset       int64
		line, column int
	}{
		{3, 1, 4}, {7, 2, 2}, {11, 2, 6},
	} {
		if _, err := reader.Token(); err != nil {
			t.Fatal(err)
		}
		line, column := reader.InputPos()
		if reader.InputOffset() != want.offset || line != want.line || column != want.column {
			t.Fatalf("got offset %d line %d column %d, want %+v", reader.InputOffset(), line, column, want)
		}
	}

	state := &Decoder{offset: 10, linestart: 14, line: -2, saved: bytes.NewBufferString("mark"), nextByte: -2}
	if line, column := state.InputPos(); state.InputOffset() != 10 || line != -2 || column != -3 {
		t.Fatalf("synthetic signed position: offset=%d line=%d column=%d", state.InputOffset(), line, column)
	}
	if got := state.savedOffset(); got != 4 {
		t.Fatalf("saved offset without pushback = %d, want 4", got)
	}
	state.nextByte = 0
	if got := state.savedOffset(); got != 3 {
		t.Fatalf("saved offset with NUL pushback = %d, want 3", got)
	}
	state.saved.Reset()
	if got := state.savedOffset(); got != -1 {
		t.Fatalf("saved offset with an empty buffer and pushback = %d, want -1", got)
	}
	state.saved = nil
	for name, call := range map[string]func(){
		"nil saved buffer": func() { state.savedOffset() },
		"nil InputOffset":  func() { (*Decoder)(nil).InputOffset() },
		"nil InputPos":     func() { (*Decoder)(nil).InputPos() },
		"nil savedOffset":  func() { (*Decoder)(nil).savedOffset() },
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("%s unexpectedly returned", name)
				}
			}()
			call()
		}()
	}
}
