package runtime_test

import (
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanByteString(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_RUNTIME_BYTE_STRING"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(f)
	for i := 0; ; i++ {
		var c struct {
			Mode    int
			Scratch bool
			Input   []byte
			Want    string
		}
		if err := dec.Decode(&c); err == io.EOF && i > 0 {
			t.Logf("%d pinned byte-string conversion rows", i)
			return
		} else if err != nil {
			t.Fatal(err)
		}
		s, storage, cleared := runtime.GoLeanByteString(c.Mode, c.Scratch, c.Input)
		codes := make([]string, len(s))
		for i, b := range []byte(s) {
			codes[i] = strconv.Itoa(int(b))
		}
		got := fmt.Sprintf("%d|%t|%s", storage, cleared, strings.Join(codes, ","))
		if got != c.Want {
			t.Fatalf("row %d %+v: got %q, want %q", i, c, got, c.Want)
		}
	}
}
