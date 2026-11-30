package jsontext

import (
	"bytes"
	"encoding/gob"
	"encoding/json/internal/jsonflags"
	"encoding/json/internal/jsonwire"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"testing"
)

type goLeanValueFixture struct {
	KindByte                         byte
	Mode                             int
	Bool                             bool
	Word                             uint64
	Visible                          int
	Nil, NoReceiver                  bool
	Offset, Size, Options            int
	Backing, Source, Text, Raw, Want string
}

func goLeanValueWire(data []byte) string {
	fields := make([]string, len(data))
	for i, v := range data {
		fields[i] = strconv.Itoa(int(v))
	}
	return strings.Join(fields, ",")
}

func goLeanValuePresent(data []byte) string {
	if data == nil {
		return "-"
	}
	return "x" + goLeanValueWire(data)
}

var goLeanTokenGlobals = []Token{{}, Null, False, True, BeginObject, EndObject, BeginArray, EndArray, zeroString, zeroNumber}

func goLeanTokenSnapshot(t Token) string {
	wire := "-"
	if t.raw != nil {
		tag := 0
		for i, g := range goLeanTokenGlobals {
			if g.raw == t.raw {
				tag = i
				break
			}
		}
		wire = fmt.Sprintf("%d,%t,%s", tag, uint64(t.raw.previousOffsetStart()) == t.num, goLeanValueWire(t.raw.previousBuffer()))
	}
	return fmt.Sprintf("%s:%s:%d", wire, goLeanValueWire([]byte(t.str)), t.num)
}

func goLeanTokenCatch(fn func() string) (result string) {
	defer func() {
		if issue := recover(); issue != nil {
			s, ok := issue.(string)
			if !ok || (s != invalidTokenPanic && !strings.HasPrefix(s, "invalid JSON token kind: ")) {
				panic(issue)
			}
			result = "panic:" + goLeanValueWire([]byte(s))
		}
	}()
	return fn()
}

func TestGoLeanValueTokens(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_JSON_VALUE_TOKENS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	dec := gob.NewDecoder(f)
	for n := 0; ; n++ {
		var r goLeanValueFixture
		if err := dec.Decode(&r); err != nil {
			if err != io.EOF || n == 0 {
				t.Fatalf("row %d: %v", n, err)
			}
			break
		}
		backing := []byte(r.Backing)
		if r.Nil {
			backing = nil
		}
		visible := Value(backing[:r.Visible:len(backing)])
		kind := Kind(r.KindByte)
		cloned := visible.Clone()
		if len(cloned) > 0 && &cloned[0] == &visible[0] {
			t.Fatal("cloned value aliases original")
		}
		valueStr, valueKind := visible.String(), visible.Kind()
		marshaled, err := visible.MarshalJSON()
		if err != nil {
			t.Fatal(err)
		}
		marshalAlias := len(backing) > 0 && cap(marshaled) > 0 && &marshaled[:1][0] == &backing[0]
		marshalResult := fmt.Sprintf("%s:%t", goLeanValueWire(marshaled), marshalAlias)
		input := []byte(r.Source)
		if r.Offset >= 0 {
			input = backing[r.Offset : r.Offset+r.Size]
		}
		result := &visible
		if r.NoReceiver {
			result = nil
		}
		err = result.UnmarshalJSON(input)
		unmarshal := ""
		if err != nil {
			unmarshal = err.Error()
		} else {
			reused := len(backing) > 0 && cap(visible) > 0 && &visible[:1][0] == &backing[0]
			unmarshal = fmt.Sprintf("%s:%s:%t", goLeanValuePresent(visible), goLeanValuePresent(backing), reused)
		}
		boolean, exact, signed, unsigned := Bool(r.Bool), String(r.Text), Int(int64(r.Word)), Uint(r.Word)
		var token Token
		switch r.Mode {
		case 1, 2:
			buf := []byte("##" + r.Raw)
			token = Token{raw: &decodeBuffer{buf: buf, baseOffset: 42, prevStart: 2, prevEnd: len(buf)}, num: 44}
			if r.Mode == 2 {
				token.num--
			}
		case 3:
			token = exact
		case 4:
			token = signed
		case 5:
			token = unsigned
		default:
			if r.Mode >= 6 {
				token = goLeanTokenGlobals[r.Mode-5]
			}
		}
		tKind := goLeanTokenCatch(func() string { return strconv.Itoa(int(token.Kind())) })
		tBool := goLeanTokenCatch(func() string { return strconv.FormatBool(token.Bool()) })
		tClone := goLeanTokenCatch(func() string {
			c := token.Clone()
			fresh := c.raw != nil && c.raw != token.raw
			if fresh {
				a, b := c.raw.previousBuffer(), token.raw.previousBuffer()
				if len(a) > 0 && (len(b) == 0 || &a[0] == &b[0]) {
					t.Fatal("cloned token aliases original")
				}
			}
			return fmt.Sprintf("%t:%s", fresh, goLeanTokenSnapshot(c))
		})
		tString := goLeanTokenCatch(func() string { return goLeanValueWire([]byte(token.String())) })
		tParts := goLeanTokenCatch(func() string {
			content, data := token.string()
			return goLeanValueWire([]byte(content)) + ":" + goLeanValuePresent(data)
		})
		var flags jsonflags.Flags
		for i, f := range []jsonflags.Bools{jsonflags.EscapeForHTML, jsonflags.EscapeForJS, jsonflags.AllowInvalidUTF8, jsonflags.PreserveRawStrings} {
			flags.Set(f | jsonflags.Bools(r.Options>>i&1))
		}
		app := goLeanTokenCatch(func() string {
			dst, err := token.appendString([]byte("d"), &flags)
			status := "ok"
			if err == jsonwire.ErrInvalidUTF8 {
				status = "utf8"
			} else if err != nil {
				t.Fatal(err)
			}
			return goLeanValueWire(dst) + ":" + status
		})
		got := strings.Join([]string{
			goLeanValueWire([]byte(kind.String())), strconv.Itoa(int(kind.normalize())), goLeanValuePresent(cloned),
			goLeanValueWire([]byte(valueStr)), marshalResult, unmarshal, strconv.Itoa(int(valueKind)), goLeanTokenSnapshot(boolean),
			goLeanTokenSnapshot(exact), goLeanTokenSnapshot(signed), goLeanTokenSnapshot(unsigned),
			tKind, tBool, tClone, tString, tParts, app,
		}, "|")
		if got != r.Want {
			t.Fatalf("row %d %+v: Go %q", n, r, got)
		}
		if len(cloned) > 0 && !bytes.Equal(cloned, []byte(r.Backing[:r.Visible])) {
			t.Fatal("value clone changed after unmarshal")
		}
	}
}
