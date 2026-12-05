package httptrace

import (
	"bytes"
	"fmt"
	"math/rand"
	"os"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

type callbackResult int

func (r callbackResult) Error() string { return strconv.Itoa(int(r)) }

func TestGoLeanHttpTraceCompose(t *testing.T) {
	var rows bytes.Buffer
	direct := []reflect.Value{
		reflect.ValueOf(compose0to0[func()]),
		reflect.ValueOf(compose1to0[func(int)]),
		reflect.ValueOf(compose2to0[func(int, string)]),
		reflect.ValueOf(compose2to1[func(int, string) error]),
		reflect.ValueOf(compose3to0[func(int, string, bool)]),
	}
	observe := func(op, field, first, second, firstResult, secondResult int) {
		t.Helper()
		fresh, old := &ClientTrace{}, &ClientTrace{}
		newFields, oldFields := reflect.ValueOf(fresh).Elem(), reflect.ValueOf(old).Elem()
		var typ reflect.Type
		if op < 5 {
			typ = direct[op].Type().In(0)
		} else {
			typ = newFields.Field(field).Type()
		}
		args := make([]reflect.Value, typ.NumIn())
		for i := range args {
			args[i] = reflect.Zero(typ.In(i))
			if op < 5 {
				switch i {
				case 0:
					args[i] = reflect.ValueOf(firstResult)
				case 1:
					args[i] = reflect.ValueOf(strconv.Itoa(secondResult))
				case 2:
					args[i] = reflect.ValueOf(true)
				}
			}
		}
		var calls []string
		callback := func(id, kind, result int) reflect.Value {
			if kind == 0 {
				return reflect.Zero(typ)
			}
			return reflect.MakeFunc(typ, func(got []reflect.Value) []reflect.Value {
				for i, value := range got {
					if !reflect.DeepEqual(value.Interface(), args[i].Interface()) {
						panic("callback arguments changed")
					}
				}
				calls = append(calls, strconv.Itoa(id))
				if kind == 2 {
					panic(callbackResult(id))
				}
				if typ.NumOut() != 0 {
					return []reflect.Value{reflect.ValueOf(callbackResult(result))}
				}
				return nil
			})
		}
		a, b := callback(1, first, firstResult), callback(2, second, secondResult)
		var merged reflect.Value
		if op < 5 {
			merged = direct[op].Call([]reflect.Value{a, b})[0]
		} else {
			newFields.Field(field).Set(a)
			oldFields.Field(field).Set(b)
			if op == 6 {
				old = nil
			}
			fresh.compose(old)
			merged = newFields.Field(field)
			for i := range newFields.NumField() {
				if i != field && !newFields.Field(i).IsNil() {
					t.Fatalf("unexpected hook at field %d", i)
				}
			}
		}
		var actual string
		if merged.IsNil() {
			actual = "nil"
		} else {
			out := "-"
			panicked := false
			func() {
				defer func() {
					if p := recover(); p != nil {
						if _, ok := p.(callbackResult); !ok {
							panic(p)
						}
						panicked = true
					}
				}()
				result := merged.Call(args)
				if len(result) > 0 {
					out = result[0].Interface().(error).Error()
				}
			}()
			actual = fmt.Sprintf("%s:%t:%s", strings.Join(calls, ","), panicked, out)
		}
		// Check the transcript against a reference that visits each installed hook until panic.
		want := "nil"
		var expected []string
		returned := "-"
		panicked := false
		for i, kind := range []int{first, second} {
			if kind == 0 || i == 1 && op == 6 {
				continue
			}
			expected = append(expected, strconv.Itoa(i+1))
			if kind == 2 {
				panicked = true
				returned = "-"
				break
			}
			if typ.NumOut() != 0 {
				returned = strconv.Itoa([]int{firstResult, secondResult}[i])
			}
		}
		if len(expected) > 0 {
			want = fmt.Sprintf("%s:%t:%s", strings.Join(expected, ","), panicked, returned)
		}
		if actual != want {
			t.Fatalf("op %d field %d profile %d/%d: got %q want %q", op, field, first, second, actual, want)
		}
		fmt.Fprintf(&rows, "%d %d %d %d %d %d|%s\n", op, first, second, firstResult, secondResult, typ.NumOut(), actual)
	}
	for op := range 5 {
		for first := range 3 {
			for second := range 3 {
				observe(op, 0, first, second, 23, -7)
			}
		}
	}
	for field := range reflect.TypeFor[ClientTrace]().NumField() {
		for first := range 3 {
			for second := range 3 {
				observe(5, field, first, second, 23, -7)
				observe(6, field, first, second, 23, -7)
			}
		}
	}
	for _, seed := range []int64{17, 103, 2027} {
		random := rand.New(rand.NewSource(seed))
		for range 17000 {
			observe(random.Intn(7), random.Intn(reflect.TypeFor[ClientTrace]().NumField()),
				random.Intn(3), random.Intn(3), int(int32(random.Uint32())), int(int32(random.Uint32())))
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_HTTPTRACE_COMPOSE_ROWS"), rows.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
}
