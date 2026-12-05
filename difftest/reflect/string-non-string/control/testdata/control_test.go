package reflect_test

import (
	"fmt"
	"reflect"
	"testing"
)

type reviewerStringer int
type reviewerText string
type 図 int
type reviewerBox[T any] struct{ item T }

var reviewerStringerCalls int

func (v reviewerStringer) String() string {
	reviewerStringerCalls++
	return fmt.Sprintf("payload:%d", int(v))
}

type stringObservation struct {
	text     string
	calls    int
	panicked bool
}

func observeStringNonString(format func(reflect.Value) string, v reflect.Value) (obs stringObservation) {
	reviewerStringerCalls = 0
	defer func() {
		obs.panicked = recover() != nil
		obs.calls = reviewerStringerCalls
	}()
	obs.text = format(v)
	return
}

func TestGoLeanStringNonStringControl(t *testing.T) {
	var empty any
	var payload any = reviewerStringer(5)
	direct := reflect.GoLeanStringNonString
	fixtures := []struct {
		name  string
		value reflect.Value
		want  string
	}{
		{"invalid value", reflect.Value{}, "<invalid Value>"},
		{"zero integer", reflect.ValueOf(0), "<int Value>"},
		{"nonzero integer", reflect.ValueOf(127), "<int Value>"},
		{"first Stringer", reflect.ValueOf(reviewerStringer(7)), "<reflect_test.reviewerStringer Value>"},
		{"second Stringer", reflect.ValueOf(reviewerStringer(9)), "<reflect_test.reviewerStringer Value>"},
		{"read-only Stringer", reflect.ValueOf(struct{ x reviewerStringer }{5}).Field(0), "<reflect_test.reviewerStringer Value>"},
		{"builtin string", reflect.ValueOf("raw payload"), "<string Value>"},
		{"named string", reflect.ValueOf(reviewerText("é")), "<reflect_test.reviewerText Value>"},
		{"read-only named string", reflect.ValueOf(struct{ x reviewerText }{"hidden"}).Field(0), "<reflect_test.reviewerText Value>"},
		{"nil pointer", reflect.ValueOf((*int)(nil)), "<*int Value>"},
		{"Unicode descriptor", reflect.ValueOf(図(2)), "<reflect_test.図 Value>"},
		{"generic descriptor", reflect.ValueOf(reviewerBox[map[string]int]{}), "<reflect_test.reviewerBox[map[string]int] Value>"},
		{"nil interface", reflect.ValueOf(&empty).Elem(), "<interface {} Value>"},
		{"Stringer in interface", reflect.ValueOf(&payload).Elem(), "<interface {} Value>"},
	}
	for _, impl := range []struct {
		name     string
		format   func(reflect.Value) string
		failures int
	}{
		{"Go", direct, 0},
		{"public string fast path", reflect.Value.String, 3},
		{"replace descriptor with kind", func(v reflect.Value) string {
			if v.IsValid() {
				return "<" + v.Kind().String() + " Value>"
			}
			return direct(v)
		}, 10},
		{"discard Stringer return", func(v reflect.Value) string {
			if v.IsValid() && v.CanInterface() {
				if s, ok := v.Interface().(fmt.Stringer); ok {
					_ = s.String()
				}
			}
			return direct(v)
		}, 3},
		{"read type before invalid guard", func(v reflect.Value) string {
			_ = v.Type()
			return direct(v)
		}, 1},
		{"omit Value suffix", func(v reflect.Value) string {
			if v.IsValid() {
				return "<" + v.Type().String() + ">"
			}
			return direct(v)
		}, 13},
	} {
		var bad []string
		for _, fixture := range fixtures {
			obs := observeStringNonString(impl.format, fixture.value)
			if obs.text != fixture.want || obs.panicked || obs.calls != 0 {
				bad = append(bad, fmt.Sprintf("%s returned %+v", fixture.name, obs))
			}
		}
		if len(bad) != impl.failures {
			t.Fatalf("%s: %d mismatches, want %d (%v)", impl.name, len(bad), impl.failures, bad)
		}
		t.Logf("%s: %d/%d mismatches", impl.name, len(bad), len(fixtures))
	}
}
