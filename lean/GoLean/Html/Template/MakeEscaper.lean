namespace GoLean.Html.Template

structure FreshEscaper where
  nameSpace : Option Nat
  output : Option (List Nat)
  derived : Option (List Nat)
  called : Option (List Nat)
  actionEdits : Option (List Nat)
  templateEdits : Option (List Nat)
  textEdits : Option (List Nat)
  rangeContext : Option Nat

-- A present list denotes an allocated map. Map contents at construction
-- are empty, so their key and value types need no representation.
-- https://github.com/golang/go/blob/go1.27.0/src/html/template/escape.go#L85-L127
def makeEscaper (ns : Option Nat) : FreshEscaper :=
  ⟨ns, some [], some [], some [], some [], some [], some [], none⟩

theorem makeEscaper_namespace (ns : Option Nat) : (makeEscaper ns).nameSpace = ns := rfl

theorem makeEscaper_blank (ns : Option Nat) :
    let e := makeEscaper ns
    [e.output, e.derived, e.called, e.actionEdits, e.templateEdits, e.textEdits] =
      List.replicate 6 (some []) ∧ e.rangeContext = none :=
  ⟨rfl, rfl⟩

end GoLean.Html.Template
