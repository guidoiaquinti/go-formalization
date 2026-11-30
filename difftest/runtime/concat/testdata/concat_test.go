package runtime_test

import (
	"encoding/gob"
	"errors"
	"fmt"
	"io"
	"os"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanConcat(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_RUNTIME_CONCAT"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(f)
	for i := 0; ; i++ {
		var row struct {
			Mode, Buffer int
			Args         []string
			Want         string
		}
		if err := dec.Decode(&row); errors.Is(err, io.EOF) {
			if i == 0 {
				t.Fatal("no concatenation fixtures")
			}
			t.Logf("direct Go runtime concatenation matched %d rows", i)
			return
		} else if err != nil {
			t.Fatal(err)
		}
		s, storage, cleared := runtime.GoLeanConcat(row.Mode, row.Buffer != 0, row.Args)
		values := make([]string, len(s))
		for j := range len(s) {
			values[j] = strconv.Itoa(int(s[j]))
		}
		got := fmt.Sprintf("%d|%t|%s", storage, cleared, strings.Join(values, ","))
		if got != row.Want {
			t.Fatalf("row %d (%+v): Go %q, want %q", i, row, got, row.Want)
		}
	}
}
