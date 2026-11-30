package ir

import "testing"

func TestGoLeanExpressionFlags(t *testing.T) {
	var base miniExpr
	var addr AddrExpr
	var literal CompLitExpr
	var conversion ConvExpr
	var paren ParenExpr
	var selector SelectorExpr
	var star StarExpr
	methods := []struct {
		name string
		bit  int
		word *bitset8
		get  func() bool
		set  func(bool)
	}{
		{"miniExpr.NonNil/MarkNonNil", 0, &base.flags, base.NonNil, nil},
		{"miniExpr.Transient", 1, &base.flags, base.Transient, base.SetTransient},
		{"miniExpr.Bounded", 2, &base.flags, base.Bounded, base.SetBounded},
		{"AddrExpr.Implicit", 3, &addr.flags, addr.Implicit, addr.SetImplicit},
		{"CompLitExpr.Implicit", 3, &literal.flags, literal.Implicit, literal.SetImplicit},
		{"ConvExpr.Implicit", 3, &conversion.flags, conversion.Implicit, conversion.SetImplicit},
		{"ParenExpr.Implicit", 3, &paren.flags, paren.Implicit, paren.SetImplicit},
		{"SelectorExpr.Implicit", 3, &selector.flags, selector.Implicit, selector.SetImplicit},
		{"StarExpr.Implicit", 3, &star.flags, star.Implicit, star.SetImplicit},
		{"ConvExpr.CheckPtr", 4, &conversion.flags, conversion.CheckPtr, conversion.SetCheckPtr},
	}
	for _, m := range methods {
		weight := 1 << m.bit
		for word := range 256 {
			previous := word / weight % 2
			*m.word = bitset8(word)
			if got := m.get(); got != (previous != 0) || *m.word != bitset8(word) {
				t.Fatalf("%s getter on %d: returned %t, left flag word %d", m.name, word, got, *m.word)
			}
			if m.set == nil {
				base.MarkNonNil()
				if got, want := int(*m.word), word+1-previous; got != want {
					t.Fatalf("MarkNonNil(%d) = %d, want %d", word, got, want)
				}
				continue
			}
			for value := range 2 {
				*m.word = bitset8(word)
				m.set(value != 0)
				if got, want := int(*m.word), word+(value-previous)*weight; got != want {
					t.Fatalf("%s setter on %d with %d: got %d, want %d", m.name, word, value, got, want)
				}
			}
		}
	}
}
