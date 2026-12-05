import GoLean.Go.Types.Clone

namespace GoLean.Go.Types.CloneVar

open GoLean.Go.Types.Clone (PointerView clone)

structure VarData where
  metadata : List Int
  typeIdentity : Nat
  origin : Option Nat

/-- Go 1.27.0, go/types/subst.go:375–380 and object.go:388–393.
A nonnil Var has tracked storage identity. Its shallow copy receives
the requested type and the source's origin, or the source itself
when the original descriptor has no stored origin. -/
def cloneVar (source : Option (PointerView VarData)) (replacement : Nat) :
    Option (PointerView VarData) :=
  source.bind fun input =>
    (clone (some input)).map fun copy =>
      { copy with value := { copy.value with
          typeIdentity := replacement
          origin := input.value.origin.orElse (fun () => input.identity) } }

theorem cloneVar_nil (replacement : Nat) : cloneVar none replacement = none := rfl

theorem cloneVar_original (identity : Nat) (metadata : List Int) (oldType replacement : Nat) :
    cloneVar (some ⟨some identity, ⟨metadata, oldType, none⟩⟩) replacement =
      some ⟨some (identity + 1), ⟨metadata, replacement, some identity⟩⟩ := rfl

theorem cloneVar_instantiated (identity : Nat) (metadata : List Int)
    (oldType replacement origin : Nat) :
    cloneVar (some ⟨some identity, ⟨metadata, oldType, some origin⟩⟩) replacement =
      some ⟨some (identity + 1), ⟨metadata, replacement, some origin⟩⟩ := rfl

end GoLean.Go.Types.CloneVar
