package template

import (
	"encoding/gob"
	"fmt"
	"io"
	"os"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
)

type argStringer int

func (s *argStringer) String() string { return "S" + strconv.Itoa(int(*s)) }

type argError int

func (s argError) Error() string { return "E" + strconv.Itoa(int(s)) }

type argJSON int

func (s *argJSON) MarshalJSON() ([]byte, error) { return []byte(strconv.Itoa(int(*s))), nil }

type argMustNotFormat struct{}

func (argMustNotFormat) String() string { panic("comment attempted formatting") }

type htmlArgument struct{ Kind, Payload, Depth, NilAt int }
type htmlArgFixture struct {
	Args []htmlArgument
	Want string
}

var htmlArgTexts = []string{"", "x", " a ", "☀", "A\x00B", "null", "123", "x\ny"}

func htmlArgumentBase(kind, payload int) any {
	if kind >= 1 && kind <= 8 {
		text := htmlArgTexts[payload]
		switch kind {
		case 1:
			return text
		case 2:
			return CSS(text)
		case 3:
			return HTML(text)
		case 4:
			return HTMLAttr(text)
		case 5:
			return JS(text)
		case 6:
			return JSStr(text)
		case 7:
			return URL(text)
		default:
			return Srcset(text)
		}
	}
	switch kind {
	case 9:
		return payload
	case 10:
		return payload != 0
	case 11:
		return argStringer(payload)
	case 12:
		return argError(payload)
	case 13:
		return argJSON(payload)
	default:
		return nil
	}
}

var htmlArgTypes = func() []reflect.Type {
	types := make([]reflect.Type, 14)
	for i := 1; i < len(types); i++ {
		types[i] = reflect.TypeOf(htmlArgumentBase(i, 0))
	}
	return types
}()

func (a htmlArgument) value() any {
	if a.Kind == 0 {
		return nil
	}
	v := reflect.ValueOf(htmlArgumentBase(a.Kind, a.Payload))
	if a.NilAt > 0 {
		typ := v.Type()
		for range a.NilAt {
			typ = reflect.PointerTo(typ)
		}
		v = reflect.Zero(typ)
	}
	for i := a.NilAt; i < a.Depth; i++ {
		pointer := reflect.New(v.Type())
		pointer.Elem().Set(v)
		v = pointer
	}
	return v.Interface()
}

func identifyHTMLArg(a any) string {
	if a == nil {
		return "0,0,0,0"
	}
	v := reflect.ValueOf(a)
	typ := v.Type()
	depth := 0
	for typ.Kind() == reflect.Pointer {
		typ = typ.Elem()
		depth++
	}
	kind := slices.Index(htmlArgTypes, typ)
	for remaining := depth; remaining > 0; remaining-- {
		if v.IsNil() {
			return fmt.Sprintf("%d,-1,%d,%d", kind, depth, remaining)
		}
		v = v.Elem()
	}
	var payload int
	switch {
	case kind <= 8:
		payload = slices.Index(htmlArgTexts, v.String())
	case kind == 10:
		if v.Bool() {
			payload = 1
		}
	default:
		payload = int(v.Int())
	}
	return fmt.Sprintf("%d,%d,%d,0", kind, payload, depth)
}

func argCollection(args []any) string {
	result := make([]string, 0, len(args))
	for _, arg := range args {
		result = append(result, identifyHTMLArg(arg))
	}
	return strings.Join(result, ":")
}

func htmlArgBytes(s string) string {
	values := make([]string, 0, len(s))
	for i := range len(s) {
		values = append(values, strconv.Itoa(int(s[i])))
	}
	return strings.Join(values, ",")
}

func argumentTrace(c htmlArgFixture) string {
	var input, plain, stringer, marshaler []any
	for _, shape := range c.Args {
		arg := shape.value()
		input = append(input, arg)
		plain = append(plain, indirect(arg))
		stringer = append(stringer, indirectToStringerOrError(arg))
		marshaler = append(marshaler, indirectToJSONMarshaler(arg))
	}
	evalInput, stringifyInput := slices.Clone(input), slices.Clone(input)
	evaluated := evalArgs(evalInput...)
	rendered, typ := stringify(stringifyInput...)
	return strings.Join([]string{
		argCollection(plain), argCollection(stringer), argCollection(marshaler), htmlArgBytes(evaluated),
		argCollection(evalInput), htmlArgBytes(rendered), strconv.Itoa(int(typ)), argCollection(stringifyInput),
		htmlArgBytes(commentEscaper(input...)),
	}, "|")
}

func TestGoLeanHTMLArguments(t *testing.T) {
	if got := commentEscaper(argMustNotFormat{}); got != "" {
		t.Fatalf("comment interpolation returned %q", got)
	}
	file, err := os.Open(os.Getenv("GOLEAN_HTML_ARGUMENT_HANDLING"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	decoder := gob.NewDecoder(file)
	for i := 0; ; i++ {
		var c htmlArgFixture
		if err := decoder.Decode(&c); err != nil {
			if err == io.EOF {
				t.Logf("%d argument snapshots per declaration", i)
				return
			}
			t.Fatal(err)
		}
		if got := argumentTrace(c); got != c.Want {
			t.Fatalf("case %d %+v: Go got %q, Lean predicted %q", i, c, got, c.Want)
		}
	}
}
