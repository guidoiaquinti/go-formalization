import GoLean.Go.Types.CloneFunc

namespace GoLean.Go.Types.SubsterFunc

open GoLean.Go.Types.Clone (PointerView)
open GoLean.Go.Types.CloneFunc (FuncData cloneFunc)

/-- Go 1.27.0, go/types/subst.go:409–423. An absent function returns
nil. Otherwise compare the delegated type result by descriptor identity
and clone only on change. Errors from substitution propagate. -/
def substFunc (input : Option (PointerView FuncData))
    (substitute : Nat → Except String Nat) : Except String (Option (PointerView FuncData)) :=
  match input with
  | none => .ok none
  | some original =>
    match substitute original.value.typeIdentity with
    | .error message => .error message
    | .ok replacement =>
      .ok (if replacement == original.value.typeIdentity then input else cloneFunc input replacement)

theorem absent_func (substitute : Nat → Except String Nat) :
    substFunc none substitute = .ok none := rfl

theorem unchanged (input : PointerView FuncData) (substitute : Nat → Except String Nat)
    (same : substitute input.value.typeIdentity = .ok input.value.typeIdentity) :
    substFunc (some input) substitute = .ok (some input) := by
  simp [substFunc, same]

theorem changed_original (identity oldType replacement : Nat) (metadata : List Int)
    (substitute : Nat → Except String Nat) (outcome : substitute oldType = .ok replacement)
    (different : replacement ≠ oldType) :
    substFunc (some ⟨some identity, ⟨metadata, oldType, none⟩⟩) substitute =
      .ok (some ⟨some (identity + 1), ⟨metadata, replacement, some identity⟩⟩) := by
  simp [substFunc, outcome, different, GoLean.Go.Types.CloneFunc.cloneFunc_original]

theorem changed_instance (identity origin oldType replacement : Nat) (metadata : List Int)
    (substitute : Nat → Except String Nat) (outcome : substitute oldType = .ok replacement)
    (different : replacement ≠ oldType) :
    substFunc (some ⟨some identity, ⟨metadata, oldType, some origin⟩⟩) substitute =
      .ok (some ⟨some (identity + 1), ⟨metadata, replacement, some origin⟩⟩) := by
  simp [substFunc, outcome, different, GoLean.Go.Types.CloneFunc.cloneFunc_instantiated]

theorem propagates_panic (input : PointerView FuncData) (substitute : Nat → Except String Nat)
    (message : String) (outcome : substitute input.value.typeIdentity = .error message) :
    substFunc (some input) substitute = .error message := by
  simp [substFunc, outcome]

end GoLean.Go.Types.SubsterFunc
