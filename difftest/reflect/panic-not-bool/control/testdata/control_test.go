package reflect_test

import (
	"fmt"
	"reflect"
	"testing"
)

type reviewerBool bool

type boolRoute struct {
	method string
	actual func(reflect.Value)
}

type guardResult struct {
	panicked bool
	method   string
	kind     reflect.Kind
	other    string
}

func observeGuard(run func(), result *guardResult) {
	defer func() {
		if p := recover(); p != nil {
			result.panicked = true
			if e, ok := p.(*reflect.ValueError); ok {
				result.method, result.kind = e.Method, e.Kind
			} else {
				result.other = fmt.Sprint(p)
			}
		}
	}()
	run()
}

func failGuard(method string, kind reflect.Kind) {
	panic(&reflect.ValueError{Method: method, Kind: kind})
}

func TestGoLeanPanicNotBoolControl(t *testing.T) {
	var empty any
	var boxed any = true
	private := reflect.ValueOf(&struct {
		ok     bool
		number int
	}{true, 7}).Elem()
	values := []struct {
		name  string
		value reflect.Value
		kind  reflect.Kind
	}{
		{"invalid value", reflect.Value{}, reflect.Invalid},
		{"true bool", reflect.ValueOf(true), reflect.Bool},
		{"false bool", reflect.ValueOf(false), reflect.Bool},
		{"defined bool", reflect.ValueOf(reviewerBool(true)), reflect.Bool},
		{"read-only bool", private.Field(0), reflect.Bool},
		{"read-only int", private.Field(1), reflect.Int},
		{"nil interface", reflect.ValueOf(&empty).Elem(), reflect.Interface},
		{"interface containing bool", reflect.ValueOf(&boxed).Elem(), reflect.Interface},
		{"int64", reflect.ValueOf(int64(0)), reflect.Int64},
		{"typed nil pointer", reflect.ValueOf((*bool)(nil)), reflect.Pointer},
		{"string", reflect.ValueOf("false"), reflect.String},
	}
	routes := []boolRoute{
		{"unknown method", func(v reflect.Value) { reflect.GoLeanPanicNotBool(v) }},
		{"reflect.Value.GoLeanPanicNotBoolProbe", func(v reflect.Value) { v.GoLeanPanicNotBoolProbe() }},
		{"reflect.Value.Bool", func(v reflect.Value) { _ = v.Bool() }},
	}
	for _, impl := range []struct {
		name     string
		invoke   func(boolRoute, reflect.Value)
		failures int
	}{
		{"Go", func(route boolRoute, v reflect.Value) { route.actual(v) }, 0},
		{"require builtin bool", func(route boolRoute, v reflect.Value) {
			if v.Kind() != reflect.Bool || v.Type() != reflect.TypeFor[bool]() {
				failGuard(route.method, v.Kind())
			}
		}, 3},
		{"reject read-only bool", func(route boolRoute, v reflect.Value) {
			if v.Kind() != reflect.Bool || !v.CanInterface() {
				failGuard(route.method, v.Kind())
			}
		}, 3},
		{"erase selected caller", func(_ boolRoute, v reflect.Value) {
			if v.Kind() != reflect.Bool {
				failGuard("unknown method", v.Kind())
			}
		}, 14},
		{"report expected kind", func(route boolRoute, v reflect.Value) {
			if v.Kind() != reflect.Bool {
				failGuard(route.method, reflect.Bool)
			}
		}, 21},
		{"unwrap interface", func(route boolRoute, v reflect.Value) {
			if v.Kind() == reflect.Interface {
				v = v.Elem()
			}
			if v.Kind() != reflect.Bool {
				failGuard(route.method, v.Kind())
			}
		}, 6},
	} {
		var bad []string
		for _, fixture := range values {
			for _, route := range routes {
				want := guardResult{}
				if fixture.kind != reflect.Bool {
					want = guardResult{panicked: true, method: route.method, kind: fixture.kind}
				}
				var got guardResult
				observeGuard(func() { impl.invoke(route, fixture.value) }, &got)
				if got != want {
					bad = append(bad, fmt.Sprintf("%s via %s: got %+v, want %+v", fixture.name, route.method, got, want))
				}
			}
		}
		if len(bad) != impl.failures {
			t.Fatalf("%s: %d mismatches, want %d (%v)", impl.name, len(bad), impl.failures, bad)
		}
		t.Logf("%s: %d/%d mismatches", impl.name, len(bad), len(values)*len(routes))
	}
}
