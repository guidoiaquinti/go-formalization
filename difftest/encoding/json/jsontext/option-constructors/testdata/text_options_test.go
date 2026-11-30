package jsontext

import (
	"encoding/gob"
	"encoding/json/internal/jsonflags"
	"encoding/json/internal/jsonopts"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"testing"
)

type goLeanTextOptionFixture struct {
	Enabled     bool
	Input, Want string
}

func goLeanTextOptionWire(input string) string {
	fields := make([]string, len(input))
	for i := range len(input) {
		fields[i] = strconv.Itoa(int(input[i]))
	}
	return strings.Join(fields, ",")
}

func goLeanStringOption(t *testing.T, setter func(string) Options, input string) (result string) {
	t.Helper()
	defer func() {
		if p := recover(); p != nil {
			msg, ok := p.(string)
			if !ok {
				panic(p)
			}
			result = "panic:" + goLeanTextOptionWire(msg)
		}
	}()
	option := setter(input)
	kind := ""
	switch q := option.(type) {
	case jsonopts.Indent:
		kind = "indent"
		if string(q) != input {
			t.Fatalf("indent bytes changed: %q", q)
		}
	case jsonopts.IndentPrefix:
		kind = "prefix"
		if string(q) != input {
			t.Fatalf("prefix bytes changed: %q", q)
		}
	default:
		t.Fatalf("unexpected option type %T", option)
	}
	var joined jsonopts.Struct
	joined.Join(option)
	return fmt.Sprintf("%s:%d:%d:%s:%s", kind, joined.Flags.Presence, joined.Flags.Values,
		goLeanTextOptionWire(joined.Indent), goLeanTextOptionWire(joined.IndentPrefix))
}

func TestGoLeanTextOptions(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_JSON_TEXT_OPTIONS"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	decoder := gob.NewDecoder(file)
	for n := 0; ; n++ {
		var r goLeanTextOptionFixture
		if err := decoder.Decode(&r); err != nil {
			if err != io.EOF || n == 0 {
				t.Fatalf("row %d: %v", n, err)
			}
			break
		}
		var fields []string
		for _, setter := range []func(bool) Options{
			AllowDuplicateNames, AllowInvalidUTF8, EscapeForHTML, EscapeForJS, PreserveRawStrings,
			CanonicalizeRawInts, CanonicalizeRawFloats, ReorderRawObjects, SpaceAfterColon, SpaceAfterComma, Multiline,
		} {
			option := setter(r.Enabled)
			flag, ok := option.(jsonflags.Bools)
			if !ok {
				t.Fatalf("row %d: unexpected option %T", n, option)
			}
			value, present := jsonopts.GetOption(option, setter)
			if !present || value != r.Enabled {
				t.Fatalf("row %d: value %t, present %t", n, value, present)
			}
			fields = append(fields, strconv.FormatUint(uint64(flag), 10))
		}
		fields = append(fields, goLeanStringOption(t, WithIndent, r.Input), goLeanStringOption(t, WithIndentPrefix, r.Input))
		if got := strings.Join(fields, "|"); got != r.Want {
			t.Fatalf("row %d %+v: Go %q", n, r, got)
		}
	}
}
