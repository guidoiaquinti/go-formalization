package main

import (
	"fmt"
	"log"
	"reflect"
)

type left struct{}

func (left) Clash()  {}
func (left) Left()   {}
func (left) hidden() {}

type right struct{}

func (right) Clash()     {}
func (*right) Right()    {}
func (right) concealed() {}

type collision struct {
	left
	right
}

type hiddenA interface{ hidden() }
type hiddenB interface{ hidden() }
type hiddenDiamond interface {
	hiddenA
	hiddenB
}
type publicAndHidden interface {
	hiddenDiamond
	Left()
}

func main() {
	cases := []struct {
		typ           reflect.Type
		exported, all int
	}{
		{reflect.TypeFor[left](), 2, 3},
		{reflect.TypeFor[right](), 1, 2},
		{reflect.TypeFor[collision](), 1, 3},
		{reflect.TypeFor[*collision](), 2, 4},
		{reflect.TypeFor[hiddenDiamond](), 0, 1},
		{reflect.TypeFor[publicAndHidden](), 1, 2},
		{reflect.TypeFor[any](), 0, 0},
	}
	var exportedOnly, allMethods int
	for _, c := range cases {
		want := c.exported
		if c.typ.Kind() == reflect.Interface {
			want = c.all
		}
		if got := c.typ.NumMethod(); got != want {
			log.Fatalf("%v: NumMethod = %d, want %d", c.typ, got, want)
		}
		if c.exported != want {
			exportedOnly++
		}
		if c.all != want {
			allMethods++
		}
	}
	if exportedOnly != 2 || allMethods != 4 {
		log.Fatalf("mutation failures: exported-only %d, all-methods %d", exportedOnly, allMethods)
	}
	fmt.Printf("%d cases passed; exported-only rejected by %d cases, all-methods by %d\n", len(cases), exportedOnly, allMethods)
}
