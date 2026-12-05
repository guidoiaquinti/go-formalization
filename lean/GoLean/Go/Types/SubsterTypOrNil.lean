namespace GoLean.Go.Types.SubsterTypOrNil

/-- Go 1.27.0, go/types/subst.go:356–364. An absent interface returns
the canonical Invalid descriptor. A typed nil pointer still inhabits
the interface and takes the ordinary delegated call. -/
def typOrNil (invalid : Nat) (input : Option Nat)
    (substitute : Nat → Except String Nat) : Except String Nat :=
  match input with
  | none => .ok invalid
  | some identity => substitute identity

theorem nil_bypasses_substitution (invalid : Nat) (substitute : Nat → Except String Nat) :
    typOrNil invalid none substitute = .ok invalid := rfl

theorem nonnil_propagates_type (invalid input output : Nat)
    (substitute : Nat → Except String Nat) (result : substitute input = .ok output) :
    typOrNil invalid (some input) substitute = .ok output := by
  simpa [typOrNil] using result

theorem nonnil_propagates_panic (invalid input : Nat) (text : String)
    (substitute : Nat → Except String Nat) (fault : substitute input = .error text) :
    typOrNil invalid (some input) substitute = .error text := by
  simpa [typOrNil] using fault

end GoLean.Go.Types.SubsterTypOrNil
