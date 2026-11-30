package zip

import (
	"bytes"
	"io"
	"testing"
)

func TestGoLeanFileOpenControl(t *testing.T) {
	var data [64]byte
	const localHeader = 5
	copy(data[localHeader:], "PK\x03\x04")
	data[localHeader+26], data[localHeader+28] = 2, 1
	source := bytes.NewReader(data[:])

	directory := File{
		FileHeader:   FileHeader{Name: "dir/", CompressedSize64: 9},
		headerOffset: localHeader,
		zipr:         source,
	}
	assertDirectory := func(r io.ReadCloser, want error) {
		t.Helper()
		var p [1]byte
		if n, err := r.Read(p[:]); n != 0 || err != want || r.Close() != nil {
			t.Fatalf("directory read = %d, %v, want zero and %v", n, err, want)
		}
	}
	dir, err := directory.Open()
	if err != nil {
		t.Fatal(err)
	}
	assertDirectory(dir, io.EOF)
	// The compressed-size mutant rejects this directory even though it has
	// no uncompressed data.
	compressedSizeMutant := &dirReader{err: io.EOF}
	if directory.CompressedSize64 != 0 {
		compressedSizeMutant.err = ErrFormat
	}
	assertDirectory(compressedSizeMutant, ErrFormat)

	var owner Reader
	const method = 65003
	calls := 0
	owner.RegisterDecompressor(method, func(r io.Reader) io.ReadCloser {
		calls++
		section, ok := r.(*io.SectionReader)
		if !ok {
			t.Fatalf("payload reader type %T", r)
		}
		outer, start, size := section.Outer()
		if outer != source || start != 38 || size != 9 {
			t.Fatalf("payload start=%d size=%d, want 38/9 backed by source", start, size)
		}
		return io.NopCloser(r)
	})
	file := File{
		FileHeader: FileHeader{Name: "file", Method: method, Flags: 8,
			CompressedSize64: 9, UncompressedSize64: 20},
		headerOffset: localHeader,
		zipr:         source,
		zip:          &owner,
	}
	opened, err := file.Open()
	got, ok := opened.(*checksumReader)
	if err != nil || !ok || calls != 1 {
		t.Fatalf("Open returned %T, %v and %d callbacks", opened, err, calls)
	}
	descriptorOffset := func(r *checksumReader) int64 {
		t.Helper()
		descriptor, ok := r.desr.(*io.SectionReader)
		if !ok {
			t.Fatalf("descriptor reader type %T", r.desr)
		}
		outer, offset, size := descriptor.Outer()
		if outer != source || size != 16 {
			t.Fatalf("descriptor size=%d, want 16 backed by source", size)
		}
		return offset
	}
	if offset := descriptorOffset(got); offset != 47 {
		t.Fatalf("descriptor offset=%d, want 47", offset)
	}
	uncompressedOffsetMutant := *got
	uncompressedOffsetMutant.desr = io.NewSectionReader(source, 38+int64(file.UncompressedSize64), 16)
	if offset := descriptorOffset(&uncompressedOffsetMutant); offset != 58 {
		t.Fatalf("uncompressed-offset mutant descriptor offset=%d, want 58", offset)
	}
	t.Log("pinned Go returned EOF for the empty directory and descriptor offset 47; mutants returned ErrFormat and offset 58 respectively")
}
