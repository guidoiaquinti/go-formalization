package runtime_test

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"reflect"
	"runtime"
	"strings"
	"testing"
)

//go:noinline
func goleanPlainName(v int) int { return v }

//go:noinline
func goleanGenericName[T any](v T) T { return v }

type goleanGenericReceiver[T any] struct{ value T }

//go:noinline
func (r goleanGenericReceiver[T]) Value() T { return r.value }

func TestGoLeanRuntimeNameForPrint(t *testing.T) {
	f, err := os.Open(os.Getenv("GOLEAN_RUNTIME_FUNCTION_NAMES"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	decode := json.NewDecoder(f)
	for {
		var fixture [2]string
		err := decode.Decode(&fixture)
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		if got := runtime.GoLeanFuncNameForPrint(fixture[0]); got != fixture[1] {
			t.Fatalf("%q: Go = %q, want %q", fixture[0], got, fixture[1])
		}
	}

	genuine, err := os.Create(os.Getenv("GOLEAN_RUNTIME_GENUINE_FUNCTION_NAMES"))
	if err != nil {
		t.Fatal(err)
	}
	defer genuine.Close()
	for _, c := range []struct {
		fn      any
		want    string
		generic bool
	}{
		{goleanPlainName, "runtime_test.goleanPlainName", false},
		{goleanGenericName[int], "runtime_test.goleanGenericName[...]", true},
		{goleanGenericReceiver[int].Value, "runtime_test.goleanGenericReceiver[...].Value", true},
	} {
		raw := runtime.GoLeanProfileRawFunctionName(reflect.ValueOf(c.fn).Pointer())
		if raw == "" || strings.Contains(raw, "[") != c.generic {
			t.Fatalf("unexpected genuine metadata name %q", raw)
		}
		if got := runtime.GoLeanFuncNameForPrint(raw); got != c.want {
			t.Fatalf("genuine %q: Go = %q, want %q", raw, got, c.want)
		}
		if _, err := fmt.Fprintf(genuine, "%s|%s\n", raw, c.want); err != nil {
			t.Fatal(err)
		}
	}
}
