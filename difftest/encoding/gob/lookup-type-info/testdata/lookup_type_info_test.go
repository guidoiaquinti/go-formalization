package gob

import (
	"bufio"
	"fmt"
	"os"
	"reflect"
	"testing"
)

type leanLookupTypeA int
type leanLookupTypeB int

func TestGoLeanLookupTypeInfo(t *testing.T) {
	savedInit, savedPublished := typeInfoMapInit, typeInfoMap.Load()
	t.Cleanup(func() {
		typeInfoMapInit = savedInit
		typeInfoMap.Store(savedPublished)
	})
	keys := [...]reflect.Type{
		reflect.TypeFor[leanLookupTypeA](),
		reflect.TypeFor[leanLookupTypeB](),
		reflect.TypeFor[*leanLookupTypeA](),
		nil,
	}
	first, second := &typeInfo{id: 7}, &typeInfo{id: 7}
	values := [...]*typeInfo{nil, nil, first, second}
	table := func(code int) map[reflect.Type]*typeInfo {
		if code < 0 {
			return nil
		}
		view := make(map[reflect.Type]*typeInfo)
		for _, key := range keys[:3] {
			tag := code % 4
			if tag != 0 {
				view[key] = values[tag]
			}
			code /= 4
		}
		return view
	}
	checkUntouched := func(got map[reflect.Type]*typeInfo, code int) {
		t.Helper()
		want := table(code)
		if (got == nil) != (want == nil) || len(got) != len(want) {
			t.Fatalf("lookup changed map shape for code %d", code)
		}
		for key, ptr := range want {
			if actual, ok := got[key]; !ok || actual != ptr {
				t.Fatalf("lookup changed entry for %v in code %d", key, code)
			}
		}
	}
	file, err := os.Create(os.Getenv("GOLEAN_GOB_LOOKUP_TYPE_INFO_ROWS"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	rows := bufio.NewWriter(file)
	for initial := -1; initial < 64; initial++ {
		typeInfoMapInit = table(initial)
		for published := -1; published < 64; published++ {
			view := table(published)
			typeInfoMap.Store(view)
			selected := view
			if initial >= 0 {
				selected = typeInfoMapInit
			}
			for index, key := range keys {
				got := lookupTypeInfo(key)
				if want := selected[key]; got != want {
					t.Fatalf("initial=%d published=%d key=%d: pointer %p, want %p", initial, published, index, got, want)
				}
				token := -1
				switch got {
				case first:
					token = 1
				case second:
					token = 2
				}
				if _, err := fmt.Fprintf(rows, "%d %d %d|%d\n", initial, published, index, token); err != nil {
					t.Fatal(err)
				}
			}
			checkUntouched(typeInfoMapInit, initial)
			checkUntouched(typeInfoMap.Load().(map[reflect.Type]*typeInfo), published)
		}
	}
	if err := rows.Flush(); err != nil {
		t.Fatal(err)
	}
}
