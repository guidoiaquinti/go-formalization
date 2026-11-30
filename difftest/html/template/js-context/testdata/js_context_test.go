package template

import (
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"testing"
)

type jsContextFixture struct {
	Preceding byte
	Rune      rune
	Input     string
	Want      string
}

func TestGoLeanJSContext(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_HTML_JS_CONTEXT"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	decoder := gob.NewDecoder(file)
	for {
		var c jsContextFixture
		if err := decoder.Decode(&c); err != nil {
			if err == io.EOF {
				return
			}
			t.Fatal(err)
		}
		incoming := jsCtx(c.Preceding)
		outgoing := nextJSCtx([]byte(c.Input), incoming)
		if actual := fmt.Sprintf("%d %t %t %s", byte(outgoing), isJSIdentPart(c.Rune), isJSType(c.Input), incoming.String()); actual != c.Want {
			t.Fatalf("case %+v: Go got %q", c, actual)
		}
	}
}
