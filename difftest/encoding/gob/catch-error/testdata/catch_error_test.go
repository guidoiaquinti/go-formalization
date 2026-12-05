package gob

import (
	"errors"
	"fmt"
	"os"
	"reflect"
	"runtime"
	"strings"
	"testing"
)

type leanCatchTypedNil struct{}

func (*leanCatchTypedNil) Error() string { panic("error text unexpectedly requested") }

type leanCatchAlias gobError
type leanCatchValue int

func (leanCatchValue) Error() string { panic("value error unexpectedly formatted") }

func TestGoLeanGobCatchError(t *testing.T) {
	payloads := []error{nil, errors.New("shared"), errors.New("shared"), (*leanCatchTypedNil)(nil), leanCatchValue(17)}
	foreign := []any{"ordinary panic", 0, payloads[1], (*gobError)(nil), &gobError{payloads[2]}, leanCatchAlias{payloads[1]}, []byte{42}}
	var rows strings.Builder
	record := func(prior, event, token int) {
		t.Helper()
		var value error
		var dst *error
		if prior >= 0 {
			value = payloads[prior]
			dst = &value
		}
		recovered := func() (out any) {
			defer func() { out = recover() }()
			func() {
				defer catchError(dst)
				switch event {
				case 1:
					panic(gobError{payloads[token]})
				case 2:
					panic(foreign[token])
				}
			}()
			return nil
		}()

		next := prior
		var status string
		switch {
		case event == 2:
			if !reflect.DeepEqual(recovered, foreign[token]) {
				t.Fatalf("foreign token %d recovered %#v, want the original panic", token, recovered)
			}
			switch original := foreign[token].(type) {
			case *gobError:
				if recovered.(*gobError) != original {
					t.Fatal("foreign wrapper pointer identity changed")
				}
			case error:
				if recovered.(error) != original {
					t.Fatal("foreign error identity changed")
				}
			case []byte:
				if reflect.ValueOf(recovered).Pointer() != reflect.ValueOf(original).Pointer() {
					t.Fatal("foreign slice backing changed")
				}
			}
			status = fmt.Sprintf("foreign %d", token)
		case event == 1 && dst == nil:
			if _, ok := recovered.(runtime.Error); !ok {
				t.Fatalf("missing destination recovered %T, want a runtime error", recovered)
			}
			status = "nilDestination"
		default:
			if recovered != nil {
				t.Fatalf("unexpected panic %T for event %d", recovered, event)
			}
			if event == 1 {
				next = token
			}
			status = "return"
		}
		if dst != nil && value != payloads[next] {
			t.Fatalf("event %d with destination %d: unexpected error value or identity", event, prior)
		}
		fmt.Fprintf(&rows, "%d %d %d|%s %d\n", prior, event, token, status, next)
	}
	for prior := -1; prior < len(payloads); prior++ {
		record(prior, 0, 0)
		for token := range payloads {
			record(prior, 1, token)
		}
		for token := range foreign {
			record(prior, 2, token)
		}
	}
	if err := os.WriteFile(os.Getenv("GOLEAN_GOB_CATCH_ERROR_ROWS"), []byte(rows.String()), 0o600); err != nil {
		t.Fatal(err)
	}
}
