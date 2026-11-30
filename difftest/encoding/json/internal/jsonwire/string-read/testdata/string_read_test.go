package jsonwire_test

import (
	"bytes"
	"encoding/gob"
	"encoding/json/internal/jsonflags"
	"encoding/json/internal/jsonwire"
	"encoding/json/jsontext"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"testing"
)

type goLeanStringReadFixture struct {
	Flags                   uint64
	Cut, Options            int
	Strict                  bool
	Dst, Alias, Input, Want string
}
type goLeanReadString string
type goLeanReadBytes []byte

func goLeanReadWire(data []byte) string {
	fields := make([]string, len(data))
	for i, b := range data {
		fields[i] = strconv.Itoa(int(b))
	}
	return strings.Join(fields, ",")
}

func goLeanStringReadIssue(err error) string {
	switch err {
	case nil:
		return "ok"
	case jsonwire.ErrInvalidUTF8:
		return "utf8"
	case io.ErrUnexpectedEOF:
		return "eof"
	default:
		if _, ok := err.(*jsonwire.InvalidTextError); !ok {
			panic(err)
		}
		return "syntax:" + goLeanReadWire([]byte(err.Error()))
	}
}

func TestGoLeanStringRead(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_JSON_STRING_READ"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	decoder := gob.NewDecoder(file)
	for row := 0; ; row++ {
		var r goLeanStringReadFixture
		if err := decoder.Decode(&r); err != nil {
			if err != io.EOF || row == 0 {
				t.Fatalf("row %d: %v", row, err)
			}
			break
		}
		s := []byte(r.Input)
		full := jsonwire.ValueFlags(r.Flags)
		n, err := jsonwire.ConsumeString(&full, s, r.Strict)
		format := func(n int, flags jsonwire.ValueFlags, err error) string {
			return fmt.Sprintf("%d,%d,%s", n, flags, goLeanStringReadIssue(err))
		}
		out := []string{format(n, full, err)}
		prefix := jsonwire.ValueFlags(r.Flags)
		n, err = jsonwire.ConsumeString(&prefix, s[:r.Cut], r.Strict)
		out = append(out, format(n, prefix, err))
		if err == io.ErrUnexpectedEOF {
			n, err = jsonwire.ConsumeStringResumable(&prefix, s, n, r.Strict)
			out = append(out, format(n, prefix, err))
		} else {
			out = append(out, "-")
		}
		plain, err := jsonwire.AppendUnquote([]byte(r.Dst), s)
		out = append(out, goLeanReadWire(plain)+":"+goLeanStringReadIssue(err))
		public, pubErr := jsontext.AppendUnquote([]byte(r.Dst), r.Input)
		wrap := func(e error) string {
			if e == nil {
				return "ok"
			}
			got, ok := e.(*jsontext.SyntacticError)
			if !ok || got.ByteOffset != 0 || got.JSONPointer != "" {
				t.Fatalf("row %d: error %#v", row, e)
			}
			return "wrapped:" + goLeanStringReadIssue(got.Err)
		}
		wrapped := wrap(pubErr)
		out = append(out, goLeanReadWire(public)+":"+wrapped)
		for _, call := range []func() ([]byte, error){
			func() ([]byte, error) { return jsontext.AppendUnquote([]byte(r.Dst), []byte(r.Input)) },
			func() ([]byte, error) { return jsontext.AppendUnquote([]byte(r.Dst), goLeanReadString(r.Input)) },
			func() ([]byte, error) { return jsontext.AppendUnquote([]byte(r.Dst), goLeanReadBytes(r.Input)) },
		} {
			v, e := call()
			if !bytes.Equal(v, public) || wrap(e) != wrapped {
				t.Fatalf("row %d: generic variants differ", row)
			}
		}
		origin := []byte(r.Alias)
		for _, verbatim := range []bool{true, false} {
			produced := jsonwire.UnquoteMayCopy(origin, verbatim)
			alias := cap(produced) > 0 && &produced[:1][0] == &origin[1]
			out = append(out, fmt.Sprintf("%t:%s", alias, goLeanReadWire(produced)))
		}
		var flags jsonflags.Flags
		for i, flag := range []jsonflags.Bools{jsonflags.EscapeForHTML, jsonflags.EscapeForJS, jsonflags.AllowInvalidUTF8, jsonflags.PreserveRawStrings} {
			flags.Set(flag | jsonflags.Bools(r.Options>>i&1))
		}
		reformatted, used, err := jsonwire.ReformatString([]byte(r.Dst), s, &flags)
		out = append(out, fmt.Sprintf("%s:%d:%s", goLeanReadWire(reformatted), used, goLeanStringReadIssue(err)))
		if got := strings.Join(out, "|"); got != r.Want {
			t.Fatalf("row %d %+v: Go %q", row, r, got)
		}
	}
}
