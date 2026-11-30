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

type goLeanQuotedFixture struct {
	Byte                  byte
	Word                  uint16
	Rune                  rune
	Flags                 int
	Dst, Hex, Input, Want string
}
type goLeanString string
type goLeanBytes []byte

func goLeanQuotedWire(s []byte) string {
	parts := make([]string, len(s))
	for i, v := range s {
		parts[i] = strconv.Itoa(int(v))
	}
	return strings.Join(parts, ",")
}

func TestGoLeanQuotedText(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_JSON_QUOTED_TEXT"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	decoder := gob.NewDecoder(file)
	for n := 0; ; n++ {
		var row goLeanQuotedFixture
		if err := decoder.Decode(&row); err != nil {
			if err != io.EOF || n == 0 {
				t.Fatalf("row %d: %v", n, err)
			}
			break
		}
		hex := "-"
		if digits, ok := jsonwire.GoLeanParseHexUint16([]byte(row.Hex)); ok {
			hex = strconv.FormatUint(uint64(digits), 10)
		} else if digits != 0 {
			t.Fatalf("row %d: invalid hex returned %d", n, digits)
		}
		var flags jsonflags.Flags
		for i, flag := range []jsonflags.Bools{jsonflags.EscapeForHTML, jsonflags.EscapeForJS, jsonflags.AllowInvalidUTF8} {
			flags.Set(flag | jsonflags.Bools(row.Flags>>i&1))
		}
		inner, err := jsonwire.AppendQuote([]byte(row.Dst), []byte(row.Input), &flags)
		if err != nil && err != jsonwire.ErrInvalidUTF8 {
			t.Fatalf("row %d: internal error %v", n, err)
		}
		pub, pubErr := jsontext.AppendQuote([]byte(row.Dst), row.Input)
		invalid := func(err error) bool {
			if err == nil {
				return false
			}
			s, ok := err.(*jsontext.SyntacticError)
			if !ok || s.Err != jsonwire.ErrInvalidUTF8 || s.ByteOffset != 0 || s.JSONPointer != "" {
				t.Fatalf("row %d: unexpected public error %#v", n, err)
			}
			return true
		}
		for _, call := range []func() ([]byte, error){
			func() ([]byte, error) { return jsontext.AppendQuote([]byte(row.Dst), []byte(row.Input)) },
			func() ([]byte, error) { return jsontext.AppendQuote([]byte(row.Dst), goLeanString(row.Input)) },
			func() ([]byte, error) { return jsontext.AppendQuote([]byte(row.Dst), goLeanBytes(row.Input)) },
		} {
			out, p := call()
			if !bytes.Equal(out, pub) || invalid(p) != invalid(pubErr) {
				t.Fatalf("row %d: generic variants differ", n)
			}
		}
		got := strings.Join([]string{
			hex, strconv.FormatBool(jsonwire.GoLeanHasEscapedUTF16Prefix([]byte(row.Hex), false)),
			strconv.FormatBool(jsonwire.GoLeanHasEscapedUTF16Prefix([]byte(row.Hex), true)),
			goLeanQuotedWire(jsonwire.GoLeanAppendEscapedUTF16([]byte(row.Dst), row.Word)),
			goLeanQuotedWire(jsonwire.GoLeanAppendEscapedASCII([]byte(row.Dst), row.Byte)),
			goLeanQuotedWire(jsonwire.GoLeanAppendEscapedUnicode([]byte(row.Dst), row.Rune)),
			fmt.Sprintf("%t:%s", err != nil, goLeanQuotedWire(inner)), fmt.Sprintf("%t:%s", invalid(pubErr), goLeanQuotedWire(pub)),
		}, "|")
		if got != row.Want {
			t.Fatalf("row %d %+v: Go %q", n, row, got)
		}
	}
}
