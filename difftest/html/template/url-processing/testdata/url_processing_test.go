package template

import (
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"runtime"
	"strings"
	"testing"
)

type urlProcessingFixture struct {
	Input, Builder string
	Norm, Trusted  bool
	NilBuilder     bool
	Want           string
}

func ontoObserved(c urlProcessingFixture) (result string) {
	defer func() {
		if issue := recover(); issue != nil {
			if _, ok := issue.(runtime.Error); !ok || !c.NilBuilder {
				panic(issue)
			}
			result = "panic x"
		}
	}()
	var builder *strings.Builder
	if !c.NilBuilder {
		builder = new(strings.Builder)
		builder.WriteString(c.Builder)
	}
	changed := processURLOnto(c.Input, c.Norm, builder)
	if builder == nil {
		return "returned with nil builder"
	}
	return fmt.Sprintf("%t x%x", changed, builder.String())
}

func TestGoLeanURLProcessing(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_HTML_URL_PROCESSING"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	decoder := gob.NewDecoder(file)
	for {
		var c urlProcessingFixture
		if err := decoder.Decode(&c); err != nil {
			if err == io.EOF {
				return
			}
			t.Fatal(err)
		}
		var arg any = c.Input
		if c.Trusted {
			arg = URL(c.Input)
		}
		got := fmt.Sprintf("%t x%x x%x x%x x%x %s", isSafeURL(c.Input), urlFilter(arg), urlEscaper(arg),
			urlNormalizer(arg), urlProcessor(c.Norm, arg), ontoObserved(c))
		if got != c.Want {
			t.Fatalf("case %+v: Go got %q", c, got)
		}
	}
}
