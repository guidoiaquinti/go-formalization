package reflect_test

import (
	"reflect"
	"testing"
)

func TestGoLeanNilRtypeBits(t *testing.T) {
	defer func() {
		if got := recover(); got != "reflect: Bits of nil Type" {
			t.Errorf("nil receiver panic = %v, want reflect: Bits of nil Type", got)
		}
	}()
	_ = reflect.GoLeanNilRtypeBits()
}
