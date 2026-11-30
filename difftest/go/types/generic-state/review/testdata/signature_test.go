package types

import "testing"

func TestGoLeanGenericStateIndependent(t *testing.T) {
	t.Run("literalReceipts", TestGoLeanGenericState)
	t.Run("genericSignatureIsExcluded", func(t *testing.T) {
		p := NewTypeParam(NewTypeName(1, nil, "P", nil), NewInterfaceType(nil, nil))
		sig := NewSignatureType(nil, nil, []*TypeParam{p}, nil, nil, false)
		if sig.TypeParams().Len() != 1 || isGeneric(sig) {
			t.Fatal("signature fixture lacks a parameter or was treated as a generic type")
		}
	})
}
