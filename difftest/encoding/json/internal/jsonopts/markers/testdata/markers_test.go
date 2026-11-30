package jsonopts

import (
	"encoding/gob"
	"encoding/json/internal"
	"fmt"
	"io"
	"os"
	"runtime"
	"strconv"
	"testing"
)

type markerFixture struct {
	Present, Enable      bool
	ByteLimit            int64
	DepthLimit           int
	Indent, IndentPrefix string
	Want                 string
}

func readFormatTag(receiver *supportFormatTag) (out string) {
	defer func() {
		if issue := recover(); issue != nil {
			if _, ok := issue.(runtime.Error); !ok {
				panic(issue)
			}
			out = "panic"
		}
	}()
	return strconv.FormatBool(receiver.ExperimentalSupportFormatTag())
}

func TestGoLeanOptionMarkers(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_JSONOPTS_MARKERS"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	decoder := gob.NewDecoder(file)
	token := internal.NotForPublicUse{}
	for {
		var c markerFixture
		if err := decoder.Decode(&c); err != nil {
			if err == io.EOF {
				return
			}
			t.Fatal(err)
		}
		var opts *Struct
		if c.Present {
			opts = &Struct{CoderValues: CoderValues{Indent: c.Indent, IndentPrefix: c.IndentPrefix,
				ByteLimit: c.ByteLimit, DepthLimit: c.DepthLimit}}
		}
		opts.JSONOptions(token)
		ByteLimit(c.ByteLimit).JSONOptions(token)
		DepthLimit(c.DepthLimit).JSONOptions(token)
		Indent(c.Indent).JSONOptions(token)
		IndentPrefix(c.IndentPrefix).JSONOptions(token)
		if c.Present {
			want := (CoderValues{Indent: c.Indent, IndentPrefix: c.IndentPrefix,
				ByteLimit: c.ByteLimit, DepthLimit: c.DepthLimit})
			if opts.CoderValues != want || opts.Flags.Presence != 0 || opts.Flags.Values != 0 {
				t.Fatalf("option marker changed receiver: %+v", *opts)
			}
		}
		first, ok := ExperimentalSupportFormatTag(c.Enable).(*supportFormatTag)
		if !ok || first == nil {
			t.Fatalf("constructor returned unexpected type for %t", c.Enable)
		}
		same := ExperimentalSupportFormatTag(c.Enable) == first
		distinct := ExperimentalSupportFormatTag(!c.Enable) != first
		got := fmt.Sprintf("ok ok ok ok ok %t %t %s %s", same, distinct, readFormatTag(first), readFormatTag(nil))
		if got != c.Want {
			t.Fatalf("case %+v: Go got %q", c, got)
		}
	}
}
