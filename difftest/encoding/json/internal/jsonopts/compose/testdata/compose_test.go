package jsonopts

import (
	"encoding/gob"
	"encoding/json/internal"
	"encoding/json/internal/jsonflags"
	"fmt"
	"io"
	"os"
	"runtime"
	"testing"
)

type composeFixture struct {
	Present, Enable, Throws               bool
	InitPresence, InitValues              uint64
	SourcePresence, SourceValues, Encoded uint64
	Word                                  int64
	Depth                                 int
	Ops                                   [3]int
	Options, Request                      int
	Text, Want                            string
}

type goLeanUnknownOption struct{}

func (goLeanUnknownOption) JSONOptions(internal.NotForPublicUse) {}

func oracleInput(c composeFixture) (*Struct, *Struct) {
	before := &Struct{
		Flags:        jsonflags.Flags{Presence: c.InitPresence, Values: c.InitValues},
		CoderValues:  CoderValues{Indent: "a", IndentPrefix: "b", ByteLimit: 17, DepthLimit: 19},
		ArshalValues: ArshalValues{Marshalers: 1, Unmarshalers: 2, Format: "first"},
	}
	source := &Struct{
		Flags:        jsonflags.Flags{Presence: c.SourcePresence, Values: c.SourceValues},
		CoderValues:  CoderValues{Indent: "c", IndentPrefix: "d", ByteLimit: -13, DepthLimit: -17},
		ArshalValues: ArshalValues{Marshalers: 3, Unmarshalers: 4, Format: "second"},
	}
	return before, source
}

func classifyPanic(issue any) string {
	if _, ok := issue.(runtime.Error); ok {
		return "nil"
	}
	switch issue {
	case "unknown option", "unknown option jsonopts.goLeanUnknownOption":
		return "unknown"
	case "fixture setter":
		return "setter"
	default:
		panic(issue)
	}
}

func observedJoin(dst *Struct, operations []Options) (status string) {
	defer func() {
		if issue := recover(); issue != nil {
			status = classifyPanic(issue)
		}
	}()
	dst.Join(operations...)
	return "ok"
}

func readOption[T comparable](options Options, want func(T) Options, throws bool, called *bool, format string) string {
	value, found := GetOption(options, func(zero T) Options {
		var expected T
		if *called || zero != expected {
			panic("setter called multiple times or with nonzero input")
		}
		*called = true
		if throws {
			panic("fixture setter")
		}
		return want(zero)
	})
	return fmt.Sprintf(format+" %t", value, found)
}

func observedQuery(c composeFixture, options Options) (result string) {
	called := false
	defer func() {
		if issue := recover(); issue != nil {
			result = classifyPanic(issue)
		}
		result = fmt.Sprintf("%t %s", called, result)
	}()
	switch c.Request {
	case 0:
		return readOption(options, func(bool) Options { return jsonflags.StringifyNumbers }, c.Throws, &called, "%t")
	case 1:
		return readOption(options, func(bool) Options { return jsonflags.Multiline }, c.Throws, &called, "%t")
	case 2:
		return readOption(options, ExperimentalSupportFormatTag, c.Throws, &called, "%t")
	case 3:
		return readOption(options, func(s string) Options { return Indent(s) }, c.Throws, &called, "x%x")
	case 4:
		return readOption(options, func(s string) Options { return IndentPrefix(s) }, c.Throws, &called, "x%x")
	case 5:
		return readOption(options, func(v int64) Options { return ByteLimit(v) }, c.Throws, &called, "%d")
	case 6:
		return readOption(options, func(v int) Options { return DepthLimit(v) }, c.Throws, &called, "%d")
	default:
		return readOption(options, func(bool) Options { return goLeanUnknownOption{} }, c.Throws, &called, "%t")
	}
}

func displayOptions(options *Struct) string {
	if options == nil {
		return "nil"
	}
	return fmt.Sprintf("%d %d x%x x%x %d %d %v %v x%x", options.Flags.Presence, options.Flags.Values,
		options.Indent, options.IndentPrefix, options.ByteLimit, options.DepthLimit, options.Marshalers,
		options.Unmarshalers, options.Format)
}

func TestGoLeanComposeOptions(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_JSONOPTS_COMPOSE"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	decoder := gob.NewDecoder(file)
	for {
		var c composeFixture
		if err := decoder.Decode(&c); err != nil {
			if err == io.EOF {
				return
			}
			t.Fatal(err)
		}
		before, other := oracleInput(c)
		choices := []Options{nil, jsonflags.Bools(c.Encoded), ExperimentalSupportFormatTag(c.Enable),
			Indent(c.Text), IndentPrefix(c.Text), ByteLimit(c.Word), DepthLimit(c.Depth),
			other, (*Struct)(nil), goLeanUnknownOption{}, before}
		var destination *Struct
		if c.Present {
			copy := *before
			destination = &copy
		}
		ops := []Options{choices[c.Ops[0]], choices[c.Ops[1]], choices[c.Ops[2]]}
		status := observedJoin(destination, ops)
		got := status + " " + displayOptions(destination) + "|" + observedQuery(c, choices[c.Options])
		if got != c.Want {
			t.Fatalf("case %+v: Go got %q", c, got)
		}
	}
}
