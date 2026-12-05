import GoLean.Go.Types.Clone

namespace GoLean.Go.Types.CloneFunc

open GoLean.Go.Types.Clone (PointerView clone)

structure FuncData where
  metadata : List Int
  typeIdentity : Nat
  origin : Option Nat

/-- Go 1.27.0, go/types/subst.go:418–423.
A nonnil Func has tracked storage identity. Its shallow copy receives
the requested type and the source's origin, or the source itself
when the original descriptor has no stored origin. -/
def cloneFunc (source : Option (PointerView FuncData)) (replacement : Nat) :
    Option (PointerView FuncData) :=
  source.bind fun input =>
    (clone (some input)).map fun copy =>
      { copy with value := { copy.value with
          typeIdentity := replacement
          origin := input.value.origin.orElse (fun () => input.identity) } }

theorem cloneFunc_nil (replacement : Nat) : cloneFunc none replacement = none := rfl

theorem cloneFunc_original (identity : Nat) (metadata : List Int) (oldType replacement : Nat) :
    cloneFunc (some ⟨some identity, ⟨metadata, oldType, none⟩⟩) replacement =
      some ⟨some (identity + 1), ⟨metadata, replacement, some identity⟩⟩ := rfl

theorem cloneFunc_instantiated (identity : Nat) (metadata : List Int)
    (oldType replacement origin : Nat) :
    cloneFunc (some ⟨some identity, ⟨metadata, oldType, some origin⟩⟩) replacement =
      some ⟨some (identity + 1), ⟨metadata, replacement, some origin⟩⟩ := rfl

end GoLean.Go.Types.CloneFunc
