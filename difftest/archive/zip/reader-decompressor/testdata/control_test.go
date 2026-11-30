package zip

import (
	"io"
	"reflect"
	"testing"
)

func TestGoLeanReaderDecompressorReview(t *testing.T) {
	local := func(io.Reader) io.ReadCloser { return nil }
	var overridden, storedNil Reader
	overridden.RegisterDecompressor(Store, local)
	storedNil.RegisterDecompressor(Store, nil)
	cases := []struct {
		reader *Reader
		want   Decompressor
	}{
		{&overridden, local},
		{&storedNil, io.NopCloser},
	}
	count := func(selectCallback func(*Reader) Decompressor) int {
		failures := 0
		for _, fixture := range cases {
			got := selectCallback(fixture.reader)
			if reflect.ValueOf(got).Pointer() != reflect.ValueOf(fixture.want).Pointer() {
				failures++
			}
		}
		return failures
	}
	if got := count(func(r *Reader) Decompressor { return r.decompressor(Store) }); got != 0 {
		t.Fatalf("Go failed %d fixtures", got)
	}
	if got := count(func(*Reader) Decompressor { return decompressor(Store) }); got != 1 {
		t.Fatalf("always global mutant failed %d fixtures, want 1", got)
	}
	if got := count(func(r *Reader) Decompressor { return r.decompressors[Store] }); got != 1 {
		t.Fatalf("lookup without fallback mutant failed %d fixtures, want 1", got)
	}
}

func TestGoLeanPackageDecompressorReview(t *testing.T) {
	const custom, typedNil, missing = uint16(62000), uint16(62001), uint16(62002)
	callback := func(io.Reader) io.ReadCloser { return nil }
	RegisterDecompressor(custom, callback)
	RegisterDecompressor(typedNil, nil)
	t.Cleanup(func() {
		decompressors.Delete(custom)
		decompressors.Delete(typedNil)
	})
	cases := []struct {
		method uint16
		want   Decompressor
	}{
		{Store, io.NopCloser},
		{custom, callback},
		{typedNil, nil},
		{missing, nil},
	}
	failures := func(lookup func(uint16) Decompressor) int {
		count := 0
		for _, c := range cases {
			if reflect.ValueOf(lookup(c.method)).Pointer() != reflect.ValueOf(c.want).Pointer() {
				count++
			}
		}
		return count
	}
	if got := failures(decompressor); got != 0 {
		t.Fatalf("Go failed %d fixtures", got)
	}
	next := func(method uint16) Decompressor { return decompressor(method + 1) }
	if got := failures(next); got != 2 {
		t.Fatalf("next-key mutant failed %d fixtures, want 2", got)
	}
}
