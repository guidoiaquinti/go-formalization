package json

import (
	"encoding/gob"
	"encoding/json/internal"
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"os"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

type transformProbe struct{}

type transformFixture struct {
	Fields [10]int
	Want   string
}

var transformTypes = [...]reflect.Type{nil, reflect.TypeFor[string](), reflect.TypeFor[int16](),
	reflect.TypeFor[*transformProbe](), reflect.TypeFor[float32](), reflect.TypeFor[uint](), reflect.TypeFor[complex128]()}

var transformMessages = [...]string{
	"", "plain", "object name at start of value (expecting delimiters)",
	"at start of string (expecting quote) in literal after object value",
	"unsupported value: bad", "(expecting suffix)", "in number in number",
	"invalid 😀 after object value", "object nameobject name (expecting a",
	"unsupported value: unsupported value: NaN", "after object value at start of value",
	"in literal (expecting a) and (expecting b)",
}

var transformData = [...]string{"", "0", "-9.37", `"-3.4"`, `"\u0032"`, `"x"`, `"\uD800"`,
	"null", "true", "[]", "{}", `"a\n"`, `"bad`, "x"}

var transformPointers = [...]string{"", "/", "/outer/name", "/X~1Y~0Z", "/a//0", "/items/10", "/🙂/水", "/a.b/c"}

type transformWriter struct{ err error }

func (w transformWriter) Write([]byte) (int, error) { return 0, w.err }

func newTransformCause(code, message int) error {
	switch code {
	case 0:
		return nil
	case 2:
		return io.ErrUnexpectedEOF
	case 3:
		return internal.ErrCycle
	case 4:
		return internal.ErrNonNilReference
	case 5:
		return jsonv2.ErrUnknownName
	case 6:
		return internal.ErrNilInterface
	case 7:
		return strconv.ErrSyntax
	case 8:
		return strconv.ErrRange
	case 9, 10:
		under := errors.New(transformMessages[message])
		wrapped := jsontext.NewEncoder(transformWriter{under}).WriteToken(jsontext.Null)
		if !export.IsIOError(wrapped) || !errors.Is(wrapped, under) {
			panic(fmt.Sprintf("could not construct native JSON write error: %v", wrapped))
		}
		if code == 10 {
			return reflect.Zero(reflect.TypeOf(wrapped)).Interface().(error)
		}
		return wrapped
	default:
		return errors.New(transformMessages[message])
	}
}

func encodeTransformBytes(s string) string {
	b := make([]string, 0, len(s))
	for i := range len(s) {
		b = append(b, strconv.Itoa(int(s[i])))
	}
	return strings.Join(b, ",")
}

func describeTransformCause(e error) string {
	tag := 1
	var message string
	switch e {
	case nil:
		tag = 0
	case io.ErrUnexpectedEOF:
		tag = 2
	case internal.ErrCycle:
		tag = 3
	case internal.ErrNonNilReference:
		tag = 4
	case jsonv2.ErrUnknownName:
		tag = 5
	case internal.ErrNilInterface:
		tag = 6
	case strconv.ErrSyntax:
		tag = 7
	case strconv.ErrRange:
		tag = 8
	case errUnexpectedEnd:
		tag = 11
	default:
		if export.IsIOError(e) {
			if reflect.ValueOf(e).IsNil() {
				return "10:"
			}
			tag = 9
			e = errors.Unwrap(e)
		}
	}
	if e != nil {
		message = e.Error()
	}
	return fmt.Sprintf("%d:%s", tag, encodeTransformBytes(message))
}

func transformTypeTag(typ reflect.Type) int {
	for i, t := range transformTypes {
		if t == typ {
			return i
		}
	}
	panic(fmt.Sprintf("unknown reflected type %v", typ))
}

func describeTransformError(e error) string {
	b := encodeTransformBytes
	switch e := e.(type) {
	case *SyntaxError:
		if e == nil {
			return "nil:SyntaxError"
		}
		return fmt.Sprintf("syntax:%d:%s", e.Offset, b(e.msg))
	case *jsontext.SyntacticError:
		if e == nil {
			return "nil:SyntacticError"
		}
		return fmt.Sprintf("syntaxV2:%d:%s", e.ByteOffset, describeTransformCause(e.Err))
	case *UnsupportedValueError:
		if e == nil {
			return "nil:UnsupportedValueError"
		}
		return "value:" + b(e.Str)
	case *UnsupportedTypeError:
		return fmt.Sprintf("type:%d", transformTypeTag(e.Type))
	case *InvalidUnmarshalError:
		return fmt.Sprintf("invalid:%d", transformTypeTag(e.Type))
	case *UnmarshalTypeError:
		if e == nil {
			return "nil:UnmarshalTypeError"
		}
		return fmt.Sprintf("unmarshal:%s:%d:%d:%s:%s:%s", b(e.Value), transformTypeTag(e.Type), e.Offset,
			b(e.Struct), b(e.Field), describeTransformError(e.Err))
	case *MarshalerError:
		if e == nil {
			return "nil:MarshalerError"
		}
		return fmt.Sprintf("marshaler:%d:%s:%s", transformTypeTag(e.Type), b(e.sourceFunc), describeTransformError(e.Err))
	default:
		return "plain:" + describeTransformCause(e)
	}
}

func observeInjection(typ, offset, kind, raw int, cause error, method string) string {
	sample := &jsonv2.SemanticError{GoType: transformTypes[typ], JSONKind: jsontext.Kind(kind), ByteOffset: int64(offset)}
	var value any
	if transformTypes[typ] != nil {
		value = reflect.Zero(transformTypes[typ]).Interface()
	}
	wrap := internal.NewMarshalerError(value, cause, method)
	a := internal.NewRawNumber().(*Number)
	b := internal.NewRawNumber().(*Number)
	if a == b || *a != "" || *b != "" {
		return "invalid number allocation"
	}
	*a = "overwrite"
	if *b != "" {
		return "shared number allocation"
	}
	wire := []byte(transformData[raw])
	n := internal.RawNumberOf(wire).(Number)
	if len(wire) != 0 {
		wire[0] ^= 1
	}
	return strings.Join([]string{
		describeTransformError(internal.TransformMarshalError(nil, sample)),
		describeTransformError(internal.TransformUnmarshalError(nil, sample)),
		describeTransformError(wrap), encodeTransformBytes(string(*b)), encodeTransformBytes(string(n)),
	}, "|")
}

func transformRow(row [10]int) (out string) {
	defer func() {
		if recover() != nil {
			out = "panic"
		}
	}()
	op, shape, tag, msg, typ, offset, kind, raw, pointer, root := row[0], row[1], row[2], row[3], row[4], row[5], row[6], row[7], row[8], row[9]
	cause := newTransformCause(tag, msg)
	var err error = cause
	var syntactic *jsontext.SyntacticError
	if shape == 1 || shape == 5 {
		syntactic = &jsontext.SyntacticError{ByteOffset: int64(offset), Err: cause}
		err = syntactic
	} else if shape == 2 || shape == 6 {
		err = syntactic
	}
	method := ""
	if msg%2 == 0 {
		method = "MarshalJSON"
	}
	if op == 3 {
		return observeInjection(typ, offset, kind, raw, cause, method)
	}
	var result error
	var semantic *jsonv2.SemanticError
	var marshaler *MarshalerError
	if op == 0 {
		result = transformSyntacticError(err)
	} else {
		switch shape {
		case 3:
			semantic = &jsonv2.SemanticError{
				ByteOffset: int64(offset), JSONPointer: jsontext.Pointer(transformPointers[pointer]),
				JSONKind: jsontext.Kind(kind), JSONValue: jsontext.Value(transformData[raw]),
				GoType: transformTypes[typ], Err: cause,
			}
			err = semantic
		case 4:
			err = semantic
		case 5, 6, 7:
			marshaler = &MarshalerError{Type: transformTypes[typ], Err: err, sourceFunc: method}
			err = marshaler
		case 8:
			err = marshaler
		}
		var value any
		switch root {
		case 1:
			value = transformProbe{}
		case 2:
			value = (*transformProbe)(nil)
		case 3:
			value = []transformProbe(nil)
		}
		if op == 1 {
			result = transformMarshalError(value, err)
		} else {
			result = transformUnmarshalError(value, err)
		}
	}
	post, rawPost, inner := "-", "-", "-"
	if semantic != nil {
		post = describeTransformCause(semantic.Err)
		rawPost = encodeTransformBytes(string(semantic.JSONValue))
	} else if syntactic != nil && (op != 2 || marshaler == nil) {
		post = describeTransformCause(syntactic.Err)
	}
	if marshaler != nil {
		if result != marshaler {
			return "changed MarshalerError identity"
		}
		inner = describeTransformError(marshaler.Err)
	}
	return strings.Join([]string{describeTransformError(result), post, rawPost, inner}, "|")
}

func TestGoLeanLegacyTransforms(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_JSON_LEGACY_TRANSFORM"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var cases []transformFixture
	if err := gob.NewDecoder(f).Decode(&cases); err != nil {
		t.Fatal(err)
	}
	for i, c := range cases {
		if got := transformRow(c.Fields); got != c.Want {
			t.Fatalf("row %d %v: Go %q, Lean %q", i, c.Fields, got, c.Want)
		}
	}
	t.Logf("%d legacy JSON transformations agree", len(cases))
}
