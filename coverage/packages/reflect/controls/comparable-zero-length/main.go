package main

import (
	"fmt"
	"log"
	"reflect"
	"runtime"
)

func equalSelf(v reflect.Value) (equal bool, panicValue any) {
	defer func() { panicValue = recover() }()
	return v.Equal(v), nil
}

func main() {
	fmt.Printf("%s %s/%s\n", runtime.Version(), runtime.GOOS, runtime.GOARCH)
	cases := []struct {
		name      string
		input     any
		typeOK    bool
		valueOK   bool
		equal     bool
		panicText string
	}{
		{"struct element", [0]struct{ S []int }{}, false, true, false,
			"reflect.Value.Equal: values of type [0]struct { S []int } are not comparable"},
		{"array element", [0][1][]int{}, false, true, false,
			"reflect.Value.Equal: values of type [0][1][]int are not comparable"},
		{"slice element", [0][]int{}, false, false, false,
			"reflect.Value.Equal: values of type [0][]int are not comparable"},
		{"comparable struct element", [0]struct{ N int }{}, true, true, true, ""},
	}
	for _, c := range cases {
		v := reflect.ValueOf(c.input)
		typeOK, valueOK := v.Type().Comparable(), v.Comparable()
		equal, p := equalSelf(v)
		panicText := ""
		if p != nil {
			panicText = fmt.Sprint(p)
		}
		if typeOK != c.typeOK || valueOK != c.valueOK || equal != c.equal || panicText != c.panicText {
			log.Fatalf("%s: got type=%t value=%t equal=%t panic=%q, want type=%t value=%t equal=%t panic=%q",
				c.name, typeOK, valueOK, equal, panicText, c.typeOK, c.valueOK, c.equal, c.panicText)
		}
		fmt.Printf("%s: Type.Comparable=%t Value.Comparable=%t Equal=%t panic=%q\n",
			c.name, typeOK, valueOK, equal, panicText)
	}
}
