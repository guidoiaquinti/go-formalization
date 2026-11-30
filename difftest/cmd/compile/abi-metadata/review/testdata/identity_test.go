package abi

import "testing"

func TestGoLeanABIConfigIdentityControl(t *testing.T) {
	a := NewABIConfig(3, 7, 16, 255)
	b := NewABIConfig(3, 7, 16, 255)
	r := ABIParamResultInfo{config: a}
	if a == b || *a != *b || r.Config() != a {
		t.Fatal("configuration lost exact stored pointer identity")
	}
	r.config = b
	if r.Config() != b {
		t.Fatal("configuration returned the first equal object")
	}
}
