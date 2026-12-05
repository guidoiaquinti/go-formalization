package io_test

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"testing"
)

type goLeanSectionSource struct{ reads int }

func (s *goLeanSectionSource) ReadAt([]byte, int64) (int, error) {
	s.reads++
	return 0, io.EOF
}

func TestGoLeanNewSectionReader(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_SECTION_READER_INPUT"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	input := bufio.NewReader(file)
	var source goLeanSectionSource
	var typedNil *goLeanSectionSource
	readers := []io.ReaderAt{nil, typedNil, &source}
	count := 0
	for {
		var tag int
		var offset, length, limit, wantSize int64
		_, err := fmt.Fscan(input, &tag, &offset, &length, &limit, &wantSize)
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		count++
		section := io.NewSectionReader(readers[tag], offset, length)
		r, base, current, gotLimit, n := io.GoLeanSectionReaderState(section)
		if r != readers[tag] || base != offset || current != offset || gotLimit != limit || n != length {
			t.Fatalf("reader=%d offset=%d length=%d: fields=(base:%d off:%d limit:%d n:%d), want (%d %d %d %d)",
				tag, offset, length, base, current, gotLimit, n, offset, offset, limit, length)
		}
		for _, cursor := range []int64{offset, ^offset} {
			io.GoLeanMoveSectionReader(section, cursor)
			if size := section.Size(); size != wantSize {
				t.Fatalf("reader=%d offset=%d length=%d cursor=%d: Size=%d, want %d",
					tag, offset, length, cursor, size, wantSize)
			}
			outer, outerOffset, outerLength := section.Outer()
			if outer != readers[tag] || outerOffset != offset || outerLength != length {
				t.Fatalf("reader=%d offset=%d length=%d cursor=%d: Outer=(%v, %d, %d), want original arguments",
					tag, offset, length, cursor, outer, outerOffset, outerLength)
			}
		}
	}
	if count != 50547 || source.reads != 0 {
		t.Fatalf("checked %d profiles and saw %d source reads", count, source.reads)
	}
}
