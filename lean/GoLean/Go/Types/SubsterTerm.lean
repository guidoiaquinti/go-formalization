namespace GoLean.Go.Types.SubsterTerm

structure Term where
  identity : Nat
  tilde : Bool
  typeIdentity : Option Nat

inductive Fault where
  | nilTerm
  | nilType

/-- Go 1.27.0, go/types/subst.go:425–430. The delegated substitution's
returned type identity determines whether this wrapper keeps the input
Term or constructs a fresh one. An absent represented input type
raises the panic of subst.typ before a Term is built. -/
def substTerm (input : Option Term) (substitutedType : Nat) : Except Fault Term :=
  match input with
  | none => .error .nilTerm
  | some term =>
    match term.typeIdentity with
    | none => .error .nilType
    | some original =>
      if substitutedType == original then .ok term
      else .ok ⟨term.identity + 1, term.tilde, some substitutedType⟩

theorem kept (identity : Nat) (tilde : Bool) (original : Nat) :
    substTerm (some ⟨identity, tilde, some original⟩) original =
      .ok ⟨identity, tilde, some original⟩ := by
  simp [substTerm]

theorem rebuilt (identity : Nat) (tilde : Bool) (original replacement : Nat)
    (changed : replacement ≠ original) :
    substTerm (some ⟨identity, tilde, some original⟩) replacement =
      .ok ⟨identity + 1, tilde, some replacement⟩ := by
  simp [substTerm, changed]

theorem absent_term (replacement : Nat) :
    substTerm none replacement = .error .nilTerm := rfl

theorem absent_type (identity replacement : Nat) (tilde : Bool) :
    substTerm (some ⟨identity, tilde, none⟩) replacement = .error .nilType := rfl

end GoLean.Go.Types.SubsterTerm
