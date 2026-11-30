package url

import (
	"encoding/gob"
	"errors"
	"io"
	"os"
	"testing"
)

func TestGoLeanResolvePath(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_RESOLVE_PATH_CASES"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(f)
	for i := 0; ; i++ {
		var c struct{ Base, Ref, Want string }
		if err := dec.Decode(&c); errors.Is(err, io.EOF) {
			if i == 0 {
				t.Fatal("no path fixtures")
			}
			t.Logf("%d cases agree with pinned Go", i)
			return
		} else if err != nil {
			t.Fatal(err)
		}
		if got := resolvePath(c.Base, c.Ref); got != c.Want {
			t.Fatalf("row %d base=%q ref=%q: Go got %q, want %q", i, c.Base, c.Ref, got, c.Want)
		}
		if len(c.Ref) > 0 && c.Ref[0] == '/' && resolvePath("", c.Ref) != c.Want {
			t.Fatalf("row %d: absolute ref %q depends on base %q", i, c.Ref, c.Base)
		}
	}
}
