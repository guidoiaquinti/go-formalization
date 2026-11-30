package jsontext

import (
	"runtime"
	"testing"
)

func TestGoLeanExportEncoder(t *testing.T) {
	t.Run("nil", func(t *testing.T) {
		defer func() {
			if p := recover(); p == nil {
				t.Fatal("nil encoder did not panic")
			} else if _, ok := p.(runtime.Error); !ok {
				t.Fatalf("nil encoder panic has type %T", p)
			}
		}()
		export{}.Encoder(nil)
	})

	owners := [2]Encoder{}
	first := export{}.Encoder(&owners[0])
	second := export{}.Encoder(&owners[1])
	if first != &owners[0].s || second != &owners[1].s || first == second {
		t.Fatal("returned pointer does not identify the owner's embedded state")
	}
	first.baseOffset = 41
	owners[1].s.baseOffset = 72
	if owners[0].s.baseOffset != 41 || second.baseOffset != 72 {
		t.Fatal("mutations did not pass through the returned pointers")
	}
	if (export{}).Encoder(&owners[0]) != first {
		t.Fatal("a repeated lookup returned a different pointer")
	}
}
