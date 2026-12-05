import GoLean.Go.Types.CloneVar

namespace GoLean.Go.Types.SubsterVar

open GoLean.Go.Types.Clone (PointerView)
open GoLean.Go.Types.CloneVar (VarData cloneVar)

/-- Go 1.27.0, go/types/subst.go:366–380. An absent variable returns
nil. Otherwise compare the delegated type result by descriptor identity
and clone only on change. Errors from substitution propagate. -/
def substVar (input : Option (PointerView VarData))
    (substitute : Nat → Except String Nat) : Except String (Option (PointerView VarData)) :=
  match input with
  | none => .ok none
  | some original =>
    match substitute original.value.typeIdentity with
    | .error message => .error message
    | .ok replacement =>
      .ok (if replacement == original.value.typeIdentity then input else cloneVar input replacement)

theorem absent_var (substitute : Nat → Except String Nat) :
    substVar none substitute = .ok none := rfl

theorem unchanged (input : PointerView VarData) (substitute : Nat → Except String Nat)
    (same : substitute input.value.typeIdentity = .ok input.value.typeIdentity) :
    substVar (some input) substitute = .ok (some input) := by
  simp [substVar, same]

theorem changed_original (identity oldType replacement : Nat) (metadata : List Int)
    (substitute : Nat → Except String Nat) (outcome : substitute oldType = .ok replacement)
    (different : replacement ≠ oldType) :
    substVar (some ⟨some identity, ⟨metadata, oldType, none⟩⟩) substitute =
      .ok (some ⟨some (identity + 1), ⟨metadata, replacement, some identity⟩⟩) := by
  simp [substVar, outcome, different, GoLean.Go.Types.CloneVar.cloneVar_original]

theorem changed_instance (identity origin oldType replacement : Nat) (metadata : List Int)
    (substitute : Nat → Except String Nat) (outcome : substitute oldType = .ok replacement)
    (different : replacement ≠ oldType) :
    substVar (some ⟨some identity, ⟨metadata, oldType, some origin⟩⟩) substitute =
      .ok (some ⟨some (identity + 1), ⟨metadata, replacement, some origin⟩⟩) := by
  simp [substVar, outcome, different, GoLean.Go.Types.CloneVar.cloneVar_instantiated]

theorem propagates_panic (input : PointerView VarData) (substitute : Nat → Except String Nat)
    (message : String) (outcome : substitute input.value.typeIdentity = .error message) :
    substVar (some input) substitute = .error message := by
  simp [substVar, outcome]

end GoLean.Go.Types.SubsterVar
