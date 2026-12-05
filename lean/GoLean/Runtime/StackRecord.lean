namespace GoLean.Runtime.StackRecord

/-- Prefix view of the profile slots. Go 1.27.0 runtime/mprof.go:840–854.
The runtime has 32 native-width slots. This model projects the view contents. -/
def stack (slots : List Nat) : List Nat :=
  slots.takeWhile (· != 0)

theorem stack_prefix (before after : List Nat) (nonzero : ∀ x ∈ before, x ≠ 0) :
    stack (before ++ 0 :: after) = before := by
  induction before with
  | nil => simp [stack]
  | cons first rest ih =>
    have firstNonzero : first ≠ 0 := nonzero first (by simp)
    have restNonzero : ∀ x ∈ rest, x ≠ 0 := fun x hx => nonzero x (by simp [hx])
    have restStack := ih restNonzero
    simp [stack, firstNonzero] at restStack ⊢
    exact restStack

theorem stack_full (slots : List Nat) (nonzero : ∀ x ∈ slots, x ≠ 0) :
    stack slots = slots := by
  induction slots with
  | nil => simp [stack]
  | cons first rest ih =>
    have firstNonzero : first ≠ 0 := nonzero first (by simp)
    have restNonzero : ∀ x ∈ rest, x ≠ 0 := fun x hx => nonzero x (by simp [hx])
    have restStack := ih restNonzero
    simp [stack, firstNonzero] at restStack ⊢
    exact restStack

end GoLean.Runtime.StackRecord
