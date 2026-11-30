package suffixarray

import (
	"bufio"
	"bytes"
	"encoding/gob"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
	"testing"
)

var goLeanIndexWriteError = errors.New("review writer stopped")

type goLeanIndexWriter struct {
	failure int
	offers  []string
}

func (w *goLeanIndexWriter) Write(p []byte) (int, error) {
	w.offers = append(w.offers, hex.EncodeToString(p))
	if len(w.offers) == w.failure {
		return 0, goLeanIndexWriteError
	}
	return len(p), nil
}

func TestGoLeanIndexWrite(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_SUFFIX_INDEX_WRITE"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(bufio.NewReader(f))
	save := maxData32
	defer func() { maxData32 = save }()
	for i := 0; ; i++ {
		var c struct {
			Text    []byte
			Failure int
			Want    string
		}
		if err := dec.Decode(&c); err != nil {
			if err == io.EOF && i > 0 {
				t.Logf("%d pinned Index.Write traces in both representations", i)
				return
			}
			t.Fatal(err)
		}
		for _, max32 := range []int{len(c.Text), -1} {
			maxData32 = max32
			idx := New(bytes.Clone(c.Text))
			if (idx.sa.int32 != nil) != (max32 >= 0) {
				t.Fatal("unexpected representation")
			}
			a, b := slices.Clone(idx.sa.int32), slices.Clone(idx.sa.int64)
			writer := goLeanIndexWriter{failure: c.Failure}
			err := idx.Write(&writer)
			if err != nil && err != goLeanIndexWriteError {
				t.Fatalf("writer error identity changed: %v", err)
			}
			if got := fmt.Sprintf("%t/%s", err != nil, strings.Join(writer.offers, "/")); got != c.Want {
				t.Fatalf("row %d len %d max32 %d had different write trace", i, len(c.Text), max32)
			}
			if !bytes.Equal(idx.data, c.Text) || !slices.Equal(a, idx.sa.int32) || !slices.Equal(b, idx.sa.int64) {
				t.Fatal("index content changed")
			}
		}
	}
}
