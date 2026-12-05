package main

import (
	"fmt"
	"log"
	"reflect"
	"sort"
	"strconv"
	"strings"

	"github.com/guidoiaquinti/go-formalization/difftest/internal/check"
)

type sequenceMapKey string
type sequenceMapInt int
type sequenceMap map[sequenceMapKey]sequenceMapInt
type sequenceHiddenMap[T any] struct{ value T }

func hiddenMapValue[T any](v T) reflect.Value {
	return reflect.ValueOf(&sequenceHiddenMap[T]{v}).Elem().Field(0)
}

func captureMap(method string, kind int, run func() string) (result string) {
	defer func() {
		switch p := recover().(type) {
		case nil:
		case *reflect.ValueError:
			if p.Method != "reflect.Value."+method || int(p.Kind) != kind {
				panic(p)
			}
			result = fmt.Sprintf("!kind%d", kind)
		case string:
			start := "reflect: reflect.Value." + method + " using "
			switch {
			case p == start+"value obtained using unexported field":
				result = "!readonly"
			case p == start+"unaddressable value":
				result = "!unaddressable"
			case strings.HasPrefix(p, "reflect.Value."+method+": value of type ") && strings.Contains(p, " is not assignable to type "):
				result = "!type"
			case strings.HasPrefix(p, "reflect.MapIter.Set") && strings.Contains(p, " is not assignable to type "):
				result = "!type"
			case p == "reflect: Value."+method+" called before Next" || p == "MapIter."+method+" called before Next":
				result = "!fresh"
			case p == "reflect: Value."+method+" called on exhausted iterator":
				result = "!exhausted"
			default:
				panic(p)
			}
		case error:
			if method != "SetMapIndex" || p.Error() != "assignment to entry in nil map" {
				panic(p)
			}
			result = "!nil-map"
		default:
			panic(p)
		}
	}()
	return run()
}

type testKey interface{ ~string | ~int }
type testElem interface{ ~int }

type mapFixture struct {
	v          reflect.Value
	keyID      func(reflect.Value) int
	key        func(int, int) reflect.Value
	elem       func(int) reflect.Value
	state      func() string
	current    func(int) (int, bool)
	verifyCopy func(int, reflect.Value)
}

func mapFixtureFor[M ~map[K]E, K testKey, E testElem](state, hidden int, makeKey func(int) K) mapFixture {
	var m M
	if state != 0 {
		m = make(M)
	}
	n := 0
	if state == 2 {
		n = 3
	} else if state == 3 {
		n = 1
	}
	for i := range n {
		m[makeKey(i)] = E(i + 10)
	}
	v := reflect.ValueOf(m)
	if hidden == 1 {
		v = hiddenMapValue(m)
	}
	kt, et := reflect.TypeFor[K](), reflect.TypeFor[E]()
	keyID := func(k reflect.Value) int {
		if k.Type() != kt {
			panic("wrong key descriptor")
		}
		if k.Kind() == reflect.String {
			return int(k.String()[0] - 'a')
		}
		return int(k.Int())
	}
	return mapFixture{v, keyID,
		func(key, mode int) reflect.Value {
			k := makeKey(key)
			switch mode {
			case 1:
				return hiddenMapValue(k)
			case 2:
				return reflect.ValueOf(true)
			default:
				return reflect.ValueOf(k)
			}
		}, func(mode int) reflect.Value {
			switch mode {
			case 0:
				return reflect.Value{}
			case 2:
				return hiddenMapValue(E(90))
			case 3:
				return reflect.ValueOf("wrong")
			default:
				return reflect.ValueOf(E(90))
			}
		}, func() string {
			var parts []string
			for i := range 4 {
				if e, ok := m[makeKey(i)]; ok {
					parts = append(parts, fmt.Sprintf("%d:%d", i, e))
				}
			}
			if len(parts) != len(m) {
				panic("map contains unexpected keys")
			}
			return strings.Join(parts, ".")
		}, func(i int) (int, bool) { v, ok := m[makeKey(i)]; return int(v), ok },
		func(i int, got reflect.Value) {
			if got.Type() != et || got.CanAddr() || got.CanSet() {
				panic("wrong map lookup descriptor or flags")
			}
			k := makeKey(i)
			old := m[k]
			m[k] = old + 50
			if got.Int() != int64(old) {
				panic("map lookup result aliases the map slot")
			}
			m[k] = old
		},
	}
}

func createMap(shape, state, hidden int) mapFixture {
	switch shape {
	case 0:
		return mapFixture{v: reflect.Value{}, state: func() string { return "" }}
	case 1:
		return mapFixture{v: reflect.ValueOf(1), state: func() string { return "" }}
	case 2:
		return mapFixtureFor[map[string]int](state, hidden, func(i int) string { return string(rune('a' + i)) })
	case 3:
		return mapFixtureFor[sequenceMap](state, hidden, func(i int) sequenceMapKey { return sequenceMapKey(rune('a' + i)) })
	default:
		return mapFixtureFor[map[int]sequenceMapInt](state, hidden, func(i int) int { return i })
	}
}

func iterDestination(t reflect.Type, mode int) reflect.Value {
	switch mode {
	case 1:
		return reflect.Zero(t)
	case 2:
		// Real unexported bool fields check destination access precedence
		// ahead of the source type compatibility test.
		return hiddenMapValue(false)
	case 3:
		return reflect.New(reflect.TypeFor[bool]()).Elem()
	case 4:
		return reflect.New(reflect.TypeFor[any]()).Elem()
	case 5:
		return reflect.Value{}
	default:
		return reflect.New(t).Elem()
	}
}

func observeMap(shape, state, hidden, key, keyMode, elemMode, pos, dest int) string {
	f := createMap(shape, state, hidden)
	kind := int(f.v.Kind())
	var k, e reflect.Value
	if kind == 21 {
		k, e = f.key(key, keyMode), f.elem(elemMode)
	}
	index := captureMap("MapIndex", kind, func() string {
		x := f.v.MapIndex(k)
		if !x.IsValid() {
			return "-"
		}
		f.verifyCopy(key, x)
		return fmt.Sprintf("%d:%t", x.Int(), !x.CanInterface())
	})
	keys := captureMap("MapKeys", kind, func() string {
		ks := f.v.MapKeys()
		if ks == nil {
			panic("MapKeys returned nil slice")
		}
		ids := make([]int, len(ks))
		for i, k := range ks {
			if k.CanAddr() || k.CanSet() || k.CanInterface() != (hidden == 0) {
				panic("wrong map key flags")
			}
			ids[i] = f.keyID(k)
		}
		sort.Ints(ids)
		parts := make([]string, len(ids))
		for i, id := range ids {
			parts[i] = strconv.Itoa(id)
		}
		return strings.Join(parts, ".")
	})
	iterated := captureMap("MapRange", kind, func() string {
		iter := f.v.MapRange()
		if captureMap("Key", kind, func() string { iter.Key(); return "ok" }) != "!fresh" {
			panic("MapRange did not return fresh iterator")
		}
		var ids []int
		for iter.Next() {
			k, v := iter.Key(), iter.Value()
			if k.CanInterface() != (hidden == 0) || v.CanInterface() != (hidden == 0) {
				panic("wrong iterator source flags")
			}
			id := f.keyID(k)
			if want, ok := f.current(id); !ok || v.Int() != int64(want) {
				panic("iteration key/value mismatch")
			}
			ids = append(ids, id)
		}
		sort.Ints(ids)
		var entries []string
		for _, id := range ids {
			value, _ := f.current(id)
			entries = append(entries, fmt.Sprintf("%d:%d", id, value))
		}
		return strings.Join(entries, ".")
	})
	iterSet := "-|-"
	if kind == 21 {
		iter := f.v.MapRange()
		current := false
		if pos == 1 {
			current = iter.Next()
		} else if pos == 2 {
			for iter.Next() {
			}
		}
		doSet := func(method string, t reflect.Type, set func(reflect.Value), original func() reflect.Value) string {
			dst := iterDestination(t, dest)
			var before any
			if dst.IsValid() && dst.CanInterface() {
				before = dst.Interface()
			}
			outcome := captureMap(method, func() int {
				if !dst.IsValid() {
					return 0
				}
				return int(dst.Kind())
			}(), func() string {
				var expected any
				if current && hidden == 0 {
					expected = original().Interface()
				}
				set(dst)
				if dst.Interface() != expected || original().Interface() != expected {
					panic("iterator set did not copy the current value without advancing")
				}
				return "ok"
			})
			if strings.HasPrefix(outcome, "!") && dst.IsValid() && dst.CanInterface() && dst.Interface() != before {
				panic("failed iterator set changed destination")
			}
			return outcome
		}
		var currentID int
		if current {
			currentID = f.keyID(iter.Key())
		}
		keySet := doSet("SetIterKey", f.v.Type().Key(), func(v reflect.Value) { v.SetIterKey(iter) }, iter.Key)
		valueSet := doSet("SetIterValue", f.v.Type().Elem(), func(v reflect.Value) { v.SetIterValue(iter) }, iter.Value)
		if current && f.keyID(iter.Key()) != currentID {
			panic("iterator set moved the current position")
		}

		iterSet = keySet + "|" + valueSet
	}
	set := captureMap("SetMapIndex", kind, func() string { f.v.SetMapIndex(k, e); return "ok" }) + ":" + f.state()
	return index + "|" + keys + "|" + iterated + "|" + set + "|" + iterSet
}

func run() error {
	var input strings.Builder
	var rows, wants []string
	for shape := range 5 {
		kind := [5]int{0, 2, 21, 21, 21}[shape]
		for state := range 4 {
			for hidden := range 2 {
				for key := range 4 {
					for keyMode := range 3 {
						for elemMode := range 4 {
							for pos := range 3 {
								for dest := range 6 {
									row := fmt.Sprintf("%d %d %d %d %d %d %d %d", kind, state, hidden, key, keyMode, elemMode, pos, dest)
									rows = append(rows, row)
									input.WriteString(row + "\n")
									wants = append(wants, observeMap(shape, state, hidden, key, keyMode, elemMode, pos, dest))
								}
							}
						}
					}
				}
			}
		}
	}
	for i, got := range check.LeanRows("godiff-reflect-value-map", len(wants), strings.NewReader(input.String())) {
		if got != wants[i] {
			return fmt.Errorf("profile %s: Lean returned %q, want %q", rows[i], got, wants[i])
		}
	}
	fmt.Printf("%d exhaustive finite reflection map profiles agreed in Go and Lean\n", len(wants))
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
