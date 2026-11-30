package zip

import (
	"bytes"
	"testing"
)

func TestGoLeanReaderOpenIndependent(t *testing.T) {
	t.Run("literalReceipts", TestGoLeanReaderOpen)
	t.Run("exactChildSlice", func(t *testing.T) {
		archive := goleanOpenArchive(t, []goleanOpenEntry{{"a", 0}, {"d/", 0}, {"d/c", 0}, {"d/e/f", 0}, {"d/z", 99}})
		r, err := NewReader(bytes.NewReader(archive), int64(len(archive)))
		if err != nil {
			t.Fatal(err)
		}
		for _, c := range []struct {
			query string
			start int
			size  int
		}{
			{".", 0, 2},
			{"d", 2, 3},
			{"d/e", 5, 1},
		} {
			f, err := r.Open(c.query)
			if err != nil {
				t.Fatal(err)
			}
			dir, ok := f.(*openDir)
			if !ok || dir.offset != 0 || len(dir.files) != c.size ||
				dir.e != r.openLookup(c.query) || &dir.files[0] != &r.fileList[c.start] {
				t.Fatalf("%q did not preserve the exact directory and child window", c.query)
			}
			if err := f.Close(); err != nil {
				t.Fatal(err)
			}
		}
	})
}
