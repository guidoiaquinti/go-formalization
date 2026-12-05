package reflect_test

import (
	"fmt"
	"os"
	"reflect"
	"strings"
	"testing"
)

type leanMakeStringSource int
type leanMakeStringTarget string
type leanMakeStringOtherTarget string

func TestGoLeanMakeString(t *testing.T) {
	targets := []reflect.Type{reflect.TypeFor[string](), reflect.TypeFor[leanMakeStringTarget](),
		reflect.TypeFor[leanMakeStringOtherTarget]()}
	shapes := []reflect.Value{
		reflect.ValueOf(1),
		reflect.ValueOf(new(int)).Elem(),
		reflect.ValueOf(&struct{ hidden int }{1}).Elem().Field(0),
		reflect.ValueOf(&struct{ leanMakeStringSource }{1}).Elem().Field(0),
	}
	payloads := []string{
		"", "Encoder", "go/shape", " name ", "a\x00b", "a\n\tb", "節",
		"é", "e\u0301", "🙂", "\xff\xfe", "\xed\xa0\x80", strings.Repeat("name", 64),
		"<nil>",
	}
	for value := range 256 {
		payloads = append(payloads, string([]byte{byte(value)}))
	}
	var rows strings.Builder
	for _, text := range payloads {
		for mode, source := range shapes {
			ro, wantFlags := 0, uint(152)
			if mode >= 2 {
				ro, wantFlags = 1, 184
			}
			for id, target := range targets {
				result, flags := reflect.GoLeanMakeString(source, text, target)
				got := result.String()
				if got != text || result.Type() != target || result.Kind() != reflect.String ||
					result.CanAddr() || result.CanSet() || result.CanInterface() != (ro == 0) || flags != wantFlags {
					t.Fatalf("mode=%d target=%v input=%q: got %q with type=%v flags=%#x",
						mode, target, text, got, result.Type(), flags)
				}
				if ro == 0 && result.Interface() != reflect.ValueOf(text).Convert(target).Interface() {
					t.Fatal("returned interface did not contain the exact requested string type and value")
				}
				fmt.Fprintf(&rows, "%d %d", id, ro)
				for index := range len(text) {
					fmt.Fprint(&rows, " ", text[index])
				}
				fmt.Fprintf(&rows, "|%d %d", id, flags)
				for index := range len(got) {
					fmt.Fprint(&rows, " ", got[index])
				}
				fmt.Fprintln(&rows)
			}
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_REFLECT_MAKE_STRING"), []byte(rows.String()), 0o600); err != nil {
		t.Fatal(err)
	}
}
