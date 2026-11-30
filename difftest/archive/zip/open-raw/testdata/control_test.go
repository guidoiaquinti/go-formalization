package zip

import (
	"bytes"
	"io"
	"testing"
)

func TestGoLeanOpenRawReview(t *testing.T) {
	archive := make([]byte, 41)
	copy(archive[7:], "PK\x03\x04")
	copy(archive[37:], "abcd")
	reader := bytes.NewReader(archive)
	f := &File{
		zipr:         reader,
		headerOffset: 7,
		FileHeader:   FileHeader{Method: Deflate, CompressedSize64: 2, UncompressedSize64: 4},
	}
	raw, err := f.OpenRaw()
	if err != nil {
		t.Fatal(err)
	}
	check := func(raw io.Reader) bool {
		section, ok := raw.(*io.SectionReader)
		if !ok {
			return false
		}
		outer, offset, length := section.Outer()
		payload, err := io.ReadAll(section)
		return err == nil && outer == reader && offset == 37 && length == 2 && string(payload) == "ab"
	}
	if !check(raw) {
		t.Fatal("pinned Go did not return the expected raw section")
	}
	if check(io.NewSectionReader(reader, 37, int64(f.UncompressedSize64))) {
		t.Fatal("uncompressed-length mutant passed")
	}
	if check(io.NewSectionReader(reader, f.headerOffset, int64(f.CompressedSize64))) {
		t.Fatal("header-offset mutant passed")
	}
}
