package types

import "testing"

func TestGoLeanSubstMapIndependent(t *testing.T) {
	t.Run("literalReceipts", func(t *testing.T) { testGoLeanSubstMap(t, 10) })
	t.Run("entryIdentity", func(t *testing.T) {
		p := NewTypeParam(NewTypeName(0, nil, "A", nil), nil)
		nilBinding := makeSubstMap([]*TypeParam{p, p}, []Type{Typ[Int], nil})
		if argument, exists := nilBinding[p]; !exists || argument != nil || nilBinding.empty() || nilBinding.lookup(p) != p {
			t.Fatal("explicit nil must replace the old argument, count as an entry, and fall back on lookup")
		}
		typedNil := makeRenameMap([]*TypeParam{p}, []*TypeParam{nil})
		if argument, exists := typedNil[p]; !exists || argument == nil || argument != (*TypeParam)(nil) || typedNil.lookup(p) != argument {
			t.Fatal("typed nil target must be a nonnil Type interface")
		}
	})
}
