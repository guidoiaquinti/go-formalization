package time_test

import (
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestGoLeanRFCUnmarshal(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_TIME_RFC_UNMARSHAL"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(f)
	for i := 0; ; i++ {
		var c struct {
			Raw, JSON   []byte
			LocalOffset int
			Want        string
		}
		if err := dec.Decode(&c); err != nil {
			if err == io.EOF && i > 0 {
				t.Logf("%d pinned rows", i)
				return
			}
			t.Fatal(err)
		}
		actual := time.GoLeanRFCUnmarshal(c.Raw, c.JSON, c.LocalOffset)
		var rendered [3]string
		for j, r := range actual {
			errText := "ok"
			if r.Err != nil {
				switch err := r.Err.(type) {
				case *time.ParseError:
					bytes := make([]string, len(err.Error()))
					for i, b := range []byte(err.Error()) {
						bytes[i] = strconv.Itoa(int(b))
					}
					errText = "parse:" + strings.Join(bytes, ",")
				default:
					if err.Error() != "Time.UnmarshalJSON: input is not a JSON string" {
						t.Fatal(err)
					}
					errText = "json"
				}
			}
			rendered[j] = fmt.Sprintf("%d,%d,%d,%d:%s", r.Wall, r.Ext, r.Tag, r.Offset, errText)
		}
		if got := strings.Join(rendered[:], "|"); got != c.Want {
			t.Fatalf("row %d raw %q JSON %q: Go %q, Lean %q", i, c.Raw, c.JSON, got, c.Want)
		}
	}
}
