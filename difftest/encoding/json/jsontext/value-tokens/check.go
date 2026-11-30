package main

import (
	"bytes"
	"encoding/gob"
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"os"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type fixture struct {
	KindByte                         byte
	Mode                             int
	Bool                             bool
	Word                             uint64
	Visible                          int
	Nil, NoReceiver                  bool
	Offset, Size, Options            int
	Backing, Source, Text, Raw, Want string
}

func wire(s string) string {
	parts := make([]string, len(s))
	for i := range len(s) {
		parts[i] = strconv.Itoa(int(s[i]))
	}
	return strings.Join(parts, ",")
}

func optional(s string, absent bool) string {
	if absent {
		return "-"
	}
	return "x" + wire(s)
}

var descriptions = map[byte]string{
	0: "invalid", 'n': "null", 'f': "false", 't': "true", '"': "string", '0': "number",
	'{': "{", '}': "}", '[': "[", ']': "]",
}

func kindDescription(k byte) string {
	if known, ok := descriptions[k]; ok {
		return known
	}
	quoted := strconv.QuoteRune(rune(k))
	if k >= 128 {
		quoted = fmt.Sprintf("'\\x%02x'", k)
	}
	return "<invalid jsontext.Kind: " + quoted + ">"
}
func kind(k byte) byte {
	if k == '-' || '0' <= k && k <= '9' {
		return '0'
	}
	if _, ok := descriptions[k]; ok {
		return k
	}
	return 0
}

type token struct {
	raw, text    string
	isRaw, stale bool
	global       int
	word         uint64
}

var globals = []string{"", "null", "false", "true", "{", "}", "[", "]", "\"\"", "0"}

func globalToken(i int) token { return token{raw: globals[i], isRaw: true, global: i} }
func stringToken(s string) token {
	if s == "" {
		return globalToken(8)
	}
	return token{text: s}
}
func numberToken(id string, v uint64) token {
	if v == 0 {
		return globalToken(9)
	}
	return token{text: id, word: v}
}

func (t token) receipt() string {
	raw := "-"
	if t.isRaw {
		raw = fmt.Sprintf("%d,%t,%s", t.global, !t.stale, wire(t.raw))
	}
	return fmt.Sprintf("%s:%s:%d", raw, wire(t.text), t.word)
}

func (t token) kind() byte {
	switch {
	case t.isRaw:
		return kind(t.raw[0])
	case t.word != 0:
		return '0'
	case t.text != "":
		return '"'
	default:
		return 0
	}
}

func quote(s string, flags int, verbatim bool) string {
	var b strings.Builder
	if !verbatim {
		b.WriteByte('"')
	}
	escapes := map[rune]string{'\\': "\\\\", '"': "\\\"", '\b': "\\b", '\t': "\\t", '\n': "\\n", '\r': "\\r", '\f': "\\f"}
	for i := 0; i < len(s); {
		r, n := utf8.DecodeRuneInString(s[i:])
		switch {
		case flags&1 != 0 && (r == '<' || r == '>' || r == '&'), flags&2 != 0 && (r == 0x2028 || r == 0x2029):
			fmt.Fprintf(&b, "\\u%04x", r)
		case verbatim:
			b.WriteString(s[i : i+n])
		default:
			if e, ok := escapes[r]; ok {
				b.WriteString(e)
			} else if r < 32 {
				fmt.Fprintf(&b, "\\u%04x", r)
			} else {
				b.WriteRune(r)
			}
		}
		i += n
	}
	if !verbatim {
		b.WriteByte('"')
	}
	return b.String()
}

const stalePanic = "invalid jsontext.Token; it has been voided by a subsequent json.Decoder call"

func panicWire(s string) string { return "panic:" + wire(s) }

func expected(r fixture) string {
	visible := r.Backing[:r.Visible]
	vString := visible
	if r.Nil {
		vString = "null"
	}
	marshal := fmt.Sprintf("%s:%t", wire(vString), !r.Nil && len(r.Backing) > 0)
	one := strings.TrimLeft(visible, " \t\n\r")
	first := byte(0)
	if one != "" {
		first = kind(one[0])
	}
	in := r.Source
	if r.Offset >= 0 {
		in = r.Backing[r.Offset : r.Offset+r.Size]
	}
	output := optional(in, r.Nil && in == "")
	changed := r.Backing
	fits := len(in) <= len(r.Backing)
	if fits {
		changed = in + r.Backing[len(in):]
	}
	unmarshal := fmt.Sprintf("%s:%s:%t", output, optional(changed, r.Nil), fits && len(r.Backing) > 0)
	if r.NoReceiver {
		unmarshal = "jsontext.Value: UnmarshalJSON on nil pointer"
	}
	boolean := globalToken(2)
	if r.Bool {
		boolean = globalToken(3)
	}
	exact := stringToken(r.Text)
	signed, unsigned := numberToken("i", r.Word), numberToken("u", r.Word)
	t := token{}
	switch r.Mode {
	case 1, 2:
		t = token{isRaw: true, raw: r.Raw, stale: r.Mode == 2}
	case 3:
		t = exact
	case 4:
		t = signed
	case 5:
		t = unsigned
	default:
		if r.Mode >= 6 {
			t = globalToken(r.Mode - 5)
		}
	}
	k := t.kind()
	tokenKind := strconv.Itoa(int(k))
	invalid := panicWire("invalid JSON token kind: " + kindDescription(k))
	if t.stale {
		invalid = panicWire(stalePanic)
		tokenKind = invalid
	}
	tokenBool := invalid
	if t.global == 2 {
		tokenBool = "false"
	}
	if t.global == 3 {
		tokenBool = "true"
	}
	clone := t
	fresh := t.isRaw && (t.global == 0 || t.global >= 8)
	if fresh {
		clone.global = 0
	}
	cloned := fmt.Sprintf("%t:%s", fresh, clone.receipt())
	if t.stale {
		cloned = panicWire(stalePanic)
	}
	content, raw, rawNil := t.text, "", !t.isRaw
	switch {
	case t.isRaw:
		content, raw = "", t.raw
		if t.raw[0] == '"' {
			must(json.Unmarshal([]byte(t.raw), &raw))
		}
	case t.word != 0:
		if t.text == "i" {
			content = strconv.FormatInt(int64(t.word), 10)
		} else {
			content = strconv.FormatUint(t.word, 10)
		}
	case t.text == "":
		content = "<invalid jsontext.Token>"
	}
	pretty := content
	if raw != "" {
		pretty = raw
	}
	tokenString, parts := wire(pretty), wire(content)+":"+optional(raw, rawNil)
	if t.stale {
		tokenString, parts = panicWire(stalePanic), panicWire(stalePanic)
	}
	app := invalid
	if k == '"' {
		f := r.Options
		rendered, err := "", "ok"
		switch {
		case t.isRaw:
			if f&8 != 0 {
				rendered = quote(t.raw, f, true)
			} else {
				rendered = quote(raw, f, false)
			}
		default:
			rendered = quote(content, f, false)
			if f&4 == 0 && !utf8.ValidString(content) {
				err = "utf8"
			}
		}
		app = wire("d"+rendered) + ":" + err
	}
	return strings.Join([]string{wire(kindDescription(r.KindByte)), strconv.Itoa(int(kind(r.KindByte))), optional(visible, r.Nil),
		wire(vString), marshal, unmarshal, strconv.Itoa(int(first)), boolean.receipt(), exact.receipt(), signed.receipt(), unsigned.receipt(),
		tokenKind, tokenBool, cloned, tokenString, parts, app}, "|")
}

var rawForms = []string{"\"\"", "\"one\"", "\"\\u0041\\/\"", "\"<>&\u2028\u2029\"", "\"é界\"", "\"\\u0009\\u001f\"", "\"\\\\\"",
	"42", "-0", "-1.23e99", "true", "false", "null", "{", "}", "[", "]", "#", "@"}

func main() {
	var rows []fixture
	for k := range 256 {
		for mode := range 15 {
			for _, flags := range []int{0, 3, 4, 7, 8, 11, 15} {
				contents := "  " + string([]byte{byte(k), 255, 1})
				v := uint64(k)
				if k%3 == 0 {
					v = 0
				} else if k%3 == 1 {
					v = ^v
				}
				rows = append(rows, fixture{KindByte: byte(k), Mode: mode, Bool: k%2 == 0, Word: v, Backing: contents, Visible: k % 6,
					Offset: k%3 - 1, Size: k % 3, Options: flags, Source: "raw", Text: string([]byte{byte(k)}), Raw: rawForms[(k+mode)%len(rawForms)]})
			}
		}
	}
	for _, b := range []string{"", "xyz", "\x00\x80\xff", " \v\f0", " \t\n]"} {
		for mode := range 15 {
			for flags := range 16 {
				for _, nilValue := range []bool{false, true} {
					cells := b
					if nilValue {
						cells = ""
					}
					rows = append(rows, fixture{KindByte: 255, Mode: mode, Nil: nilValue, NoReceiver: flags%3 == 0, Backing: cells,
						Visible: len(cells), Offset: -1, Options: flags, Source: b, Text: b, Raw: rawForms[flags%len(rawForms)]})
				}
			}
		}
	}
	boundaries := len(rows)
	for _, seed := range []int64{17, 2718, 65537} {
		random := rand.New(rand.NewSource(seed))
		for i := range 20_000 {
			data := make([]byte, random.Intn(24))
			_, err := random.Read(data)
			must(err)
			end := random.Intn(len(data) + 1)
			backing := data[:end]
			if i%5 == 0 {
				backing = nil
			}
			start := random.Intn(len(backing) + 1)
			row := fixture{KindByte: byte(random.Intn(256)), Mode: random.Intn(15), Word: random.Uint64(), Nil: backing == nil,
				Bool: i%2 == 0, NoReceiver: i%17 == 0, Backing: string(backing), Visible: random.Intn(len(backing) + 1),
				Options: random.Intn(16), Source: string(data[end:]), Text: string(data), Raw: rawForms[random.Intn(len(rawForms))], Offset: -1}
			if i%3 == 0 {
				row.Offset, row.Size = start, random.Intn(len(backing)-start+1)
			}
			rows = append(rows, row)
		}
	}
	var input bytes.Buffer
	asInt := func(v bool) int {
		if v {
			return 1
		}
		return 0
	}
	for _, r := range rows {
		fmt.Fprintf(&input, "%d %d %d %d %d %d %d %d %d %d %d %d %d", r.KindByte, r.Mode, asInt(r.Bool), r.Word, r.Visible, asInt(r.Nil),
			asInt(r.NoReceiver), r.Offset, r.Size, r.Options, len(r.Backing), len(r.Source), len(r.Text))
		for _, s := range []string{r.Backing, r.Source, r.Text, r.Raw} {
			for i := range len(s) {
				fmt.Fprint(&input, " ", s[i])
			}
		}
		input.WriteByte('\n')
	}
	file, err := os.CreateTemp("", "golean-jsontext-value-tokens")
	must(err)
	defer os.Remove(file.Name())
	defer file.Close()
	enc := gob.NewEncoder(file)
	for i, lean := range check.LeanRows("godiff-jsontext-value-tokens", len(rows), &input) {
		row := rows[i]
		row.Want = expected(row)
		if lean != row.Want {
			log.Fatalf("row %d %+v: Lean %q", i, row, lean)
		}
		must(enc.Encode(row))
	}
	must(file.Close())
	must(os.Setenv("GOLEAN_JSON_VALUE_TOKENS", file.Name()))
	must(check.TestInPackage("encoding/json/jsontext", "TestGoLeanValueTokens", "difftest/encoding/json/jsontext/value-tokens/testdata/value_tokens_test.go"))
	fmt.Printf("%d JSON value and token cases agree, including %d boundaries and seeds 17, 2718, 65537\n", len(rows), boundaries)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
