package types

import "testing"

func TestGoLeanTypeSetMethodsIndependent(t *testing.T) {
	t.Run("literalReceipts", TestGoLeanTypeSetMethods)
	t.Run("methodOrderingAndEmptyPath", func(t *testing.T) {
		empty := NewPackage("", "empty")
		otherEmpty := NewPackage("", "other")
		signature := NewSignatureType(nil, nil, nil, nil, nil, false)
		noPackage := NewFunc(1, nil, "m", signature)
		first := NewFunc(2, empty, "m", signature)
		second := NewFunc(3, otherEmpty, "m", signature)
		s := &_TypeSet{methods: []*Func{noPackage, second, first}}
		if i, method := s.LookupMethod(otherEmpty, "m", false); i != 1 || method != second {
			t.Fatalf("empty package path selected (%d, %p), want (1, %p)", i, method, second)
		}
		if i, method := s.LookupMethod(nil, "m", false); i != 0 || method != noPackage {
			t.Fatalf("nil package selected (%d, %p), want (0, %p)", i, method, noPackage)
		}
		s.methods[1], s.methods[2] = s.methods[2], s.methods[1]
		if i, method := methodIndex(s.methods, otherEmpty, "m", false); i != 1 || method != first {
			t.Fatalf("first matching method selected (%d, %p), want (1, %p)", i, method, first)
		}
	})
}
