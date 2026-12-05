import GoLean.Go.Types.SubstList

namespace GoLean.Go.Types.SubsterTuple

open GoLean.Go.Types.SubstList (Decision CallbackTrace substList substList_script)

structure Tuple where
  identity : Nat
  vars : List Nat

/-- Go 1.27.0, go/types/subst.go:382–390. Absent tuples bypass the
delegated substitutions. The tuple is reused on an unchanged result
and reconstructed with the returned slice only if a variable changed. -/
def substTuple (input : Option Tuple) (script : List Decision) :
    Except Unit (Option Tuple) :=
  match input with
  | none => .ok none
  | some original =>
    match (substList original.identity original.vars script).2 with
    | .error () => .error ()
    | .ok none => .ok input
    | .ok (some (storage, vars)) => .ok (some ⟨storage, vars⟩)

theorem absent_tuple (script : List Decision) :
    substTuple none script = .ok none := rfl

theorem unchanged (identity : Nat) (vars trace : List Nat) (script : List Decision)
    (expected : CallbackTrace vars script trace (.ok vars)) :
    substTuple (some ⟨identity, vars⟩) script = .ok (some ⟨identity, vars⟩) := by
  simp [substTuple, substList_script _ _ _ _ _ expected]

theorem changed (identity : Nat) (vars trace result : List Nat) (script : List Decision)
    (expected : CallbackTrace vars script trace (.ok result)) (different : vars ≠ result) :
    substTuple (some ⟨identity, vars⟩) script = .ok (some ⟨identity + 1, result⟩) := by
  simp [substTuple, substList_script _ _ _ _ _ expected, different]

theorem panics (identity : Nat) (vars trace : List Nat) (script : List Decision)
    (expected : CallbackTrace vars script trace (.error ())) :
    substTuple (some ⟨identity, vars⟩) script = .error () := by
  simp [substTuple, substList_script _ _ _ _ _ expected]

end GoLean.Go.Types.SubsterTuple
