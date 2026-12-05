namespace GoLean.Go.Types.IdenticalInstance

private def sameArgs : List Nat → List Nat → Bool
  | [], [] => true
  | x :: xs, y :: ys => x == y && sameArgs xs ys
  | _, _ => false

/-- Go 1.27.0, go/types/predicates.go:512–518.
Each number represents an equivalence class of Identical. The origin
comparison is reached only after the ordered argument lists agree. -/
def identicalInstance (xOrigin : Nat) (xArgs : List Nat) (yOrigin : Nat) (yArgs : List Nat) : Bool :=
  if sameArgs xArgs yArgs then xOrigin == yOrigin else false

private theorem same_args_iff (left right : List Nat) :
    sameArgs left right = true ↔ left = right := by
  induction left generalizing right with
  | nil => cases right <;> simp [sameArgs]
  | cons head tail ih => cases right <;> simp [sameArgs, ih]

theorem identical_iff (xOrigin yOrigin : Nat) (xArgs yArgs : List Nat) :
    identicalInstance xOrigin xArgs yOrigin yArgs = true ↔
      xArgs = yArgs ∧ xOrigin = yOrigin := by
  by_cases same : sameArgs xArgs yArgs = true
  · have argsEqual := (same_args_iff xArgs yArgs).mp same
    rw [identicalInstance, ite_eq_left same]
    simp [argsEqual]
  · have argsDifferent : xArgs ≠ yArgs := fun equal => same ((same_args_iff xArgs yArgs).mpr equal)
    rw [identicalInstance, ite_eq_right same]
    simp [argsDifferent]

theorem arg_mismatch (xOrigin yOrigin : Nat) (xArgs yArgs : List Nat)
    (different : xArgs ≠ yArgs) :
    identicalInstance xOrigin xArgs yOrigin yArgs = false := by
  cases h : identicalInstance xOrigin xArgs yOrigin yArgs
  · rfl
  · exact False.elim (different ((identical_iff xOrigin yOrigin xArgs yArgs).mp h).1)

theorem origin_when_args_agree (xOrigin yOrigin : Nat) (args : List Nat) :
    identicalInstance xOrigin args yOrigin args = (xOrigin == yOrigin) := by
  simp [identicalInstance, (same_args_iff args args).mpr rfl]

end GoLean.Go.Types.IdenticalInstance
