package json

import (
	"encoding/gob"
	"encoding/json/internal/jsonopts"
	"encoding/json/jsontext"
	"fmt"
	"os"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

func goLeanJoinTyped[Coder any](t *testing.T, codes [3]int, join func(...*typedArshalers[Coder]) *typedArshalers[Coder]) string {
	t.Helper()
	var inputs []*typedArshalers[Coder]
	for i, code := range codes {
		if code == 0 {
			inputs = append(inputs, nil)
			continue
		}
		a := &typedArshalers[Coder]{fromAny: code == 2 || code == 4}
		add := func(id int) {
			a.fncVals = append(a.fncVals, typedArshaler[Coder]{
				typ: reflect.TypeFor[int](), maySkip: id%2 == 1,
				fnc: func(*Coder, addressableValue, *jsonopts.Struct) error {
					return fmt.Errorf("%d", id)
				},
			})
		}
		if code >= 3 {
			add(2 * i)
		}
		if code == 5 {
			add(2*i + 1)
		}
		inputs = append(inputs, a)
	}
	out := join(inputs...)
	if out == nil {
		return "nil"
	}
	var calls []string
	for _, item := range out.fncVals {
		id := item.fnc(nil, addressableValue{}, nil).Error()
		n, err := strconv.Atoi(id)
		if err != nil || item.typ != reflect.TypeFor[int]() || item.maySkip != (n%2 == 1) {
			t.Fatalf("codes %v: changed descriptor %q", codes, id)
		}
		calls = append(calls, id)
	}
	return fmt.Sprintf("%t|%s", out.fromAny, strings.Join(calls, ","))
}

func goLeanCheckTypedInputs(t *testing.T, run func([3]int, string)) {
	t.Helper()
	f, err := os.Open(os.Getenv("GOLEAN_NEW_TYPED_ARSHALERS"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var rows []struct {
		Codes    [3]int
		Expected string
	}
	if err := gob.NewDecoder(f).Decode(&rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 216 {
		t.Fatalf("got %d cases, want 216", len(rows))
	}
	for _, row := range rows {
		run(row.Codes, row.Expected)
	}
	t.Logf("%d typed arshaler join profiles passed", len(rows))
}

func TestGoLeanNewTypedArshalers(t *testing.T) {
	goLeanCheckTypedInputs(t, func(codes [3]int, expected string) {
		encoder := goLeanJoinTyped(t, codes, newTypedArshalers[jsontext.Encoder])
		decoder := goLeanJoinTyped(t, codes, newTypedArshalers[jsontext.Decoder])
		if encoder != expected || decoder != expected {
			t.Fatalf("codes %v: encoder %q, decoder %q, want %q", codes, encoder, decoder, expected)
		}
	})
}
