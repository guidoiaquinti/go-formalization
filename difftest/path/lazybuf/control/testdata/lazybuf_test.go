package path_test

import (
	"bytes"
	"path"
	"testing"
)

func lazybufPanicked(call func()) (panicked bool) {
	defer func() { panicked = recover() != nil }()
	call()
	return
}

func TestGoLeanLazybufControl(t *testing.T) {
	t.Run("index selects backing and ignores written length", func(t *testing.T) {
		const source = "abc"
		storage := []byte{0xff, 0, 'X'}
		cases := []struct {
			backing []byte
			want    byte
		}{
			{nil, 'c'},
			{storage, 'X'},
		}
		sourceOnlyFailures := 0
		writtenBoundFailures := 0
		for _, test := range cases {
			buffer := path.GoLeanNewLazybuf(source, test.backing, 1)
			if got := buffer.Index(2); got != test.want {
				t.Fatalf("Index(2) with written=1: got %d, want %d", got, test.want)
			}
			s, _, written := buffer.State()
			if s[2] != test.want {
				sourceOnlyFailures++
			}
			if 2 >= written {
				writtenBoundFailures++
			}
			for _, at := range []int{-1, 3} {
				if !lazybufPanicked(func() { buffer.Index(at) }) {
					t.Fatalf("Index(%d) outside the selected backing did not panic", at)
				}
			}
		}
		if sourceOnlyFailures != 1 || writtenBoundFailures != 2 {
			t.Fatalf("index mutants: source-only failed %d cases and written bound failed %d", sourceOnlyFailures, writtenBoundFailures)
		}
		t.Log("source-only index failed one profile; limiting index to the written length failed both")
	})
	t.Run("string selects the written prefix", func(t *testing.T) {
		const source = "abc"
		storage := []byte{0xff, 0, 'X'}
		cases := []struct {
			backing []byte
			written int
			want    string
		}{
			{nil, 2, "ab"},
			{storage, 2, "\xff\x00"},
			{storage, 0, ""},
		}
		for _, test := range cases {
			buffer := path.GoLeanNewLazybuf(source, test.backing, test.written)
			if got := buffer.String(); got != test.want {
				t.Fatalf("String with backing %v and written=%d: got %q, want %q", test.backing, test.written, got, test.want)
			}
		}
		if source[:2] == cases[1].want || string(storage) == cases[1].want {
			t.Fatal("source-only or full-storage string unexpectedly matched the written prefix")
		}
	})
	t.Run("append reuse and materialization", func(t *testing.T) {
		const source = "abcd"
		buffer := path.GoLeanNewLazybuf(source, nil, 1)
		buffer.Append('b')
		if s, backing, written := buffer.State(); s != source || backing != nil || written != 2 {
			t.Fatalf("matching append: source=%q storage=%v written=%d", s, backing, written)
		}
		buffer.Append(0xff)
		if s, backing, written := buffer.State(); s != source || !bytes.Equal(backing, []byte{'a', 'b', 0xff, 0}) || written != 3 {
			t.Fatalf("divergent append: source=%q storage=%v written=%d", s, backing, written)
		}
		storage := []byte{'X', '?', 'Z'}
		materialized := path.GoLeanNewLazybuf("abc", storage, 1)
		materialized.Append('b')
		if _, backing, written := materialized.State(); written != 2 ||
			!bytes.Equal(backing, []byte("XbZ")) || storage[1] != 'b' {
			t.Fatalf("materialized append: storage=%v written=%d original=%v", backing, written, storage)
		}
	})
	t.Run("full append panics after lazy materialization", func(t *testing.T) {
		const source = "abc"
		for _, original := range [][]byte{nil, []byte("XYZ")} {
			buffer := path.GoLeanNewLazybuf(source, original, 3)
			if !lazybufPanicked(func() { buffer.Append('!') }) {
				t.Fatal("append to full buffer did not panic")
			}
			want := original
			if want == nil {
				want = []byte(source)
			}
			if s, backing, written := buffer.State(); s != source || written != 3 || !bytes.Equal(backing, want) {
				t.Fatalf("state after full append: source=%q storage=%v written=%d; want storage %v and written=3", s, backing, written, want)
			}
		}
	})
}
