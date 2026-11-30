package logopt

import (
	"bufio"
	"cmd/internal/src"
	"encoding/gob"
	"fmt"
	"internal/buildcfg"
	"io"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanLogoptPaths(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_COMPILER_LOGOPT_PATHS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(bufio.NewReader(f))
	old := buildcfg.GOROOT
	defer func() { buildcfg.GOROOT = old }()
	for row := 0; ; row++ {
		var c struct {
			Root, Nested, Line, Col, EndLine, EndCol int
			Path, Want                               string
		}
		if err := dec.Decode(&c); err != nil {
			if err == io.EOF && row != 0 {
				t.Logf("%d pinned log path observations", row)
				return
			}
			t.Fatal(err)
		}
		buildcfg.GOROOT = ""
		if c.Root != 0 {
			buildcfg.GOROOT = "/tool root"
		}
		x := src.MakePos(src.NewFileBase(c.Path, c.Path), uint(c.Line), uint(c.Col))
		y := src.MakePos(nil, uint(c.EndLine), uint(c.EndCol))
		positions, last := []src.Pos{x}, []src.Pos{y}
		for i := range c.Nested {
			if i%2 == 0 {
				positions = append(positions, x)
				last = append(last, y)
			} else {
				positions = append(positions, y)
				last = append(last, x)
			}
		}
		d := Diagnostic{RelatedInformation: []DiagnosticRelatedInformation{{Message: "p"}}}
		appendInlinedPos(positions, last, &d)
		related := make([]string, len(d.RelatedInformation))
		for i, info := range d.RelatedInformation {
			related[i] = logLocationWire(info.Location) + ":" + logPathWire(info.Message)
		}
		got := strings.Join([]string{logPathWire(fixSlash(c.Path)), logPathWire(uprootedPath(c.Path)),
			logPathWire(string(uriIfy(c.Path))), strconv.FormatBool(isWindowsDriveURIPath(c.Path)),
			logLocationWire(newLocation(x, y)), strings.Join(related, "/")}, "|")
		if got != c.Want {
			t.Fatalf("row %d path %q: native %q expected %q", row, c.Path, got, c.Want)
		}
	}
}

func logLocationWire(loc Location) string {
	r := loc.Range
	return fmt.Sprintf("%s:%d,%d,%d,%d", logPathWire(string(loc.URI)), r.Start.Line, r.Start.Character, r.End.Line, r.End.Character)
}
func logPathWire(s string) string {
	out := make([]string, len(s))
	for i := range len(s) {
		out[i] = strconv.Itoa(int(s[i]))
	}
	return strings.Join(out, ",")
}
