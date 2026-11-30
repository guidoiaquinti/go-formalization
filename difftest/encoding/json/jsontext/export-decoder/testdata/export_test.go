package jsontext

import (
	"runtime"
	"testing"
)

func TestGoLeanExportDecoder(t *testing.T) {
	t.Run("nil", func(t *testing.T) {
		defer func() {
			if p := recover(); p == nil {
				t.Fatal("nil decoder did not panic")
			} else if _, ok := p.(runtime.Error); !ok {
				t.Fatalf("nil decoder panic has type %T", p)
			}
		}()
		export{}.Decoder(nil)
	})

	owners := [2]Decoder{}
	first := export{}.Decoder(&owners[0])
	second := export{}.Decoder(&owners[1])
	if first != &owners[0].s || second != &owners[1].s || first == second {
		t.Fatal("returned pointer does not identify the owner's embedded state")
	}
	first.baseOffset = 41
	owners[1].s.baseOffset = 72
	if owners[0].s.baseOffset != 41 || second.baseOffset != 72 {
		t.Fatal("mutations did not pass through the returned pointers")
	}
	if (export{}).Decoder(&owners[0]) != first {
		t.Fatal("a repeated lookup returned a different pointer")
	}
}
