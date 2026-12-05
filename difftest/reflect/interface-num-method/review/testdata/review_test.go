package reflect_test

import (
	"reflect"
	"runtime"
	"testing"
)

type methodReviewA interface{ hiddenA() }
type methodReviewB interface{ hiddenB() }
type methodReviewDiamond interface {
	methodReviewA
	methodReviewB
	hiddenA()
	Open()
}

func TestGoLeanReviewInterfaceNumMethod(t *testing.T) {
	cases := []struct {
		typ             reflect.Type
		exported, total int
	}{
		{reflect.TypeFor[methodReviewA](), 0, 1},
		{reflect.TypeFor[methodReviewDiamond](), 1, 3},
		{reflect.TypeFor[interface{ Open() }](), 1, 1},
		{reflect.TypeFor[any](), 0, 0},
	}
	var exportedOnly int
	for _, c := range cases {
		if got := reflect.GoLeanInterfaceNumMethod(c.typ); got != c.total {
			t.Fatalf("%v: got %d methods, want %d", c.typ, got, c.total)
		}
		if c.exported != c.total {
			exportedOnly++
		}
	}
	nilPanics := false
	func() {
		defer func() { _, nilPanics = recover().(runtime.Error) }()
		reflect.GoLeanInterfaceNumMethod(nil)
	}()
	if exportedOnly != 2 || !nilPanics {
		t.Fatalf("exported-only discrepancies = %d, nil runtime panic = %t", exportedOnly, nilPanics)
	}
	t.Logf("%d cases passed; exported-only rejected on %d, nil-as-empty rejected on 1", len(cases)+1, exportedOnly)
}
