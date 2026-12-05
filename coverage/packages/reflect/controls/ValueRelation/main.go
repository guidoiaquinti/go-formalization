package main

import (
	"fmt"
	"log"
	"reflect"
	"strings"
)

type result string

const (
	equal        result = "equal"
	unequal      result = "unequal"
	incomparable result = "uncomparable"
)

func observeEqual(a, b reflect.Value) (out result) {
	defer func() {
		if p := recover(); p != nil {
			if msg, ok := p.(string); !ok || !strings.HasSuffix(msg, " are not comparable") {
				panic(p)
			}
			out = incomparable
		}
	}()
	if a.Equal(b) {
		return equal
	}
	return unequal
}

func dynamic(v any) reflect.Value {
	return reflect.ValueOf(&v).Elem()
}

func main() {
	type namedInt int
	type intBeforeSlice struct {
		N int
		S []int
	}
	type sliceBeforeInt struct {
		S []int
		N int
	}
	type withInterface struct{ V any }
	cases := []struct {
		name        string
		left, right reflect.Value
		comparable  bool
		want        result
	}{
		{"empty struct array", dynamic([0]intBeforeSlice{}), dynamic([0]intBeforeSlice{}), true, incomparable},
		{"empty nested array", dynamic([0][1][]int{}), dynamic([0][1][]int{}), true, incomparable},
		{"empty slice array", dynamic([0][]int{}), dynamic([0][]int{}), false, incomparable},
		{"different dynamic types", dynamic(namedInt(3)), dynamic(3), true, unequal},
		{"struct leading mismatch", dynamic(intBeforeSlice{N: 1}), dynamic(intBeforeSlice{N: 2}), false, unequal},
		{"struct leading panic", dynamic(sliceBeforeInt{N: 1}), dynamic(sliceBeforeInt{N: 2}), false, incomparable},
		{"array leading mismatch", dynamic([2]any{1, []int{}}), dynamic([2]any{2, []int{}}), false, unequal},
		{"nested comparable interface", dynamic(withInterface{V: 1}), dynamic(withInterface{V: 1}), true, equal},
		{"nested uncomparable interface", dynamic(withInterface{V: []int{}}), dynamic(withInterface{V: []int{}}), false, incomparable},
	}
	var staticFailures, eagerFailures, kindOnlyFailures int
	for _, c := range cases {
		if got := c.left.Comparable(); got != c.comparable {
			log.Fatalf("%s: Comparable = %t, want %t", c.name, got, c.comparable)
		}
		actual := observeEqual(c.left, c.right)
		if actual != c.want {
			log.Fatalf("%s: Equal = %s, want %s", c.name, actual, c.want)
		}

		left, right := c.left.Elem(), c.right.Elem()
		if left.Type().Comparable() != c.comparable {
			staticFailures++
		}
		eager := actual
		if left.Type() == right.Type() && !left.Type().Comparable() {
			eager = incomparable
		}
		if eager != c.want {
			eagerFailures++
		}
		kindOnly := actual
		if left.Kind() == reflect.Int && right.Kind() == reflect.Int && left.Int() == right.Int() {
			kindOnly = equal
		}
		if kindOnly != c.want {
			kindOnlyFailures++
		}
	}
	if staticFailures != 4 || eagerFailures != 1 || kindOnlyFailures != 1 {
		log.Fatalf("unexpected failure counts: static=%d eager=%d kind-only=%d",
			staticFailures, eagerFailures, kindOnlyFailures)
	}
	fmt.Println("Go matched all nine records. Static-only comparability failed four, eager rejection and kind-only equality failed one each.")
}
