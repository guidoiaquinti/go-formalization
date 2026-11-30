package json

import (
	"bufio"
	"bytes"
	"encoding/gob"
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"io"
	"os"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

func TestGoLeanJSONStreamOptions(t *testing.T) {
	file, err := os.Open(os.Getenv("GOLEAN_JSON_STREAM_OPTIONS"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	input := gob.NewDecoder(bufio.NewReader(file))
	bit := func(b bool) string {
		if b {
			return "1"
		}
		return "0"
	}
	flags := func(a, b bool) string { return bit(a) + bit(b) }
	octets := func(s string) string {
		out := make([]string, len(s))
		for i, b := range []byte(s) {
			out[i] = strconv.Itoa(int(b))
		}
		return strings.Join(out, ",")
	}
	for n := 0; ; n++ {
		var r struct {
			Flags                      [7]bool
			Tail, Prefix, Indent, Want string
		}
		if err := input.Decode(&r); err == io.EOF {
			return
		} else if err != nil {
			t.Fatal(err)
		}
		var reader io.Reader = strings.NewReader("[" + r.Tail)
		if r.Flags[0] {
			reader = bytes.NewBufferString("[" + r.Tail)
		}
		d := NewDecoder(reader)
		if d.opts != DefaultOptionsV1() || d.err != nil || d.hadPeeked || d.hadEOF {
			t.Fatalf("row %d: unexpected NewDecoder defaults", n)
		}
		actualReader := reflect.ValueOf(d.dec).Elem().FieldByName("s").FieldByName("rd").Elem()
		wrapped := actualReader.Type() == reflect.TypeFor[struct{ io.Reader }]()
		if wrapped {
			actualReader = actualReader.Field(0).Elem()
		}
		if actualReader.Type() != reflect.TypeOf(reader) || actualReader.Pointer() != reflect.ValueOf(reader).Pointer() {
			t.Fatalf("row %d: decoder does not retain original input reader", n)
		}

		var out bytes.Buffer
		e := NewEncoder(&out)
		defaults := e.opts == DefaultOptionsV1()
		keptWriter := e.w == &out
		if e.err != nil || e.indentBuf.Len() != 0 || e.indentPrefix != "" || e.indentValue != "" {
			t.Fatalf("row %d: unexpected NewEncoder state", n)
		}

		d.opts = jsonv2.JoinOptions(d.opts, unmarshalAnyWithRawNumber(r.Flags[1]), jsonv2.RejectUnknownMembers(r.Flags[2]))
		prior := d.opts
		d.UseNumber()
		number, _ := jsonv2.GetOption(d.opts, unmarshalAnyWithRawNumber)
		numberChanged := d.opts != prior
		unchangedReject, _ := jsonv2.GetOption(d.opts, jsonv2.RejectUnknownMembers)
		if unchangedReject != r.Flags[2] {
			t.Fatalf("row %d: UseNumber changed reject option", n)
		}
		prior = d.opts
		d.DisallowUnknownFields()
		reject, _ := jsonv2.GetOption(d.opts, jsonv2.RejectUnknownMembers)
		rejectChanged := d.opts != prior
		unchangedNumber, _ := jsonv2.GetOption(d.opts, unmarshalAnyWithRawNumber)
		if unchangedNumber != number {
			t.Fatalf("row %d: DisallowUnknownFields changed number option", n)
		}

		e.opts = jsonv2.JoinOptions(e.opts, jsontext.EscapeForHTML(r.Flags[3]), jsonv2.Deterministic(true))
		prior = e.opts
		e.SetEscapeHTML(r.Flags[4])
		escape, _ := jsonv2.GetOption(e.opts, jsontext.EscapeForHTML)
		escapeChanged := e.opts != prior
		e.SetIndent("old prefix", "old indent")
		e.SetIndent(r.Prefix, r.Indent)
		deterministic, _ := jsonv2.GetOption(e.opts, jsonv2.Deterministic)
		if !deterministic || e.w != &out || e.err != nil {
			t.Fatalf("row %d: setters changed unrelated state", n)
		}

		if token, err := d.dec.ReadToken(); err != nil || token.Kind() != '[' {
			t.Fatalf("row %d: cannot prepare unread buffer: %v", n, err)
		}
		d.hadPeeked, d.hadEOF = r.Flags[5], r.Flags[6]
		if d.dec.InputOffset() != 1 || string(d.dec.UnreadBuffer()) != r.Tail {
			t.Fatalf("row %d: unexpected buffer fixture: %q", n, d.dec.UnreadBuffer())
		}
		first, ok1 := d.Buffered().(*bytes.Reader)
		second, ok2 := d.Buffered().(*bytes.Reader)
		if !ok1 || !ok2 || first == second {
			t.Fatalf("row %d: expected independent bytes readers", n)
		}
		b, err := io.ReadAll(first)
		if err != nil {
			t.Fatal(err)
		}
		repeated, err := io.ReadAll(second)
		if err != nil || !bytes.Equal(b, repeated) {
			t.Fatalf("row %d: independent buffer replay differs", n)
		}
		offset := d.InputOffset()
		if d.dec.InputOffset() != 1 || string(d.dec.UnreadBuffer()) != r.Tail || d.hadPeeked != r.Flags[5] || d.hadEOF != r.Flags[6] {
			t.Fatalf("row %d: getters changed decoder", n)
		}
		got := strings.Join([]string{bit(wrapped), flags(defaults, keptWriter), flags(number, numberChanged),
			flags(reject, rejectChanged), flags(escape, escapeChanged), octets(e.indentPrefix), octets(e.indentValue), octets(string(b)), strconv.FormatInt(offset, 10)}, "|")
		if got != r.Want {
			t.Fatalf("row %d flags %v tail %q: Go %q, Lean %q", n, r.Flags, r.Tail, got, r.Want)
		}
	}
}
