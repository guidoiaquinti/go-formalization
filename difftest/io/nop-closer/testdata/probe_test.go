package io_test

import (
	"io"
	"testing"
)

type goLeanNopSource struct{ reads, closes int }

func (s *goLeanNopSource) Read([]byte) (int, error) {
	s.reads++
	return 0, io.EOF
}

func (s *goLeanNopSource) Close() error {
	s.closes++
	return nil
}

type goLeanNopWriterTo struct {
	goLeanNopSource
	transfers int
}

func (s *goLeanNopWriterTo) WriteTo(io.Writer) (int64, error) {
	s.transfers++
	return 0, nil
}

func TestGoLeanNopCloser(t *testing.T) {
	var plain goLeanNopSource
	var fast goLeanNopWriterTo
	var nilPlain *goLeanNopSource
	var nilFast *goLeanNopWriterTo
	for i, profile := range []struct {
		reader   io.Reader
		writerTo bool
	}{
		{nil, false}, {nilPlain, false}, {&plain, false}, {nilFast, true}, {&fast, true},
	} {
		wrapped := io.NopCloser(profile.reader)
		reader, ok := io.GoLeanNopCloserReader(wrapped)
		_, writerTo := wrapped.(io.WriterTo)
		if !ok || reader != profile.reader || writerTo != profile.writerTo {
			t.Fatalf("profile %d: changed endpoint or WriterTo support", i)
		}
		if !profile.writerTo {
			for range 2 {
				if err, ok := io.GoLeanPlainNopClose(wrapped); err != nil || !ok {
					t.Fatalf("profile %d: direct plain Close returned (%v, %t)", i, err, ok)
				}
			}
		} else {
			for range 2 {
				if err, ok := io.GoLeanWriterToNopClose(wrapped); err != nil || !ok {
					t.Fatalf("profile %d: direct WriterTo Close returned (%v, %t)", i, err, ok)
				}
			}
		}
	}
	for range 2 {
		if err := io.GoLeanZeroWriterToNopClose(); err != nil {
			t.Fatalf("zero WriterTo Close returned %v", err)
		}
	}
	if plain.reads != 0 || plain.closes != 0 || fast.reads != 0 || fast.closes != 0 || fast.transfers != 0 {
		t.Fatal("NopCloser construction or close invoked the original reader")
	}
}
