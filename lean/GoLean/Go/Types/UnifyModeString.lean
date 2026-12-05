namespace GoLean.Go.Types.UnifyModeString

/-- Go 1.27.0, go/types/unify.go:127–139. The input is the unsigned
value already stored in the mode, before any formatting. -/
def render : Nat → String
  | 0 => "inexact"
  | 1 => "assign"
  | 2 => "exact"
  | 3 => "assign, exact"
  | n => "mode " ++ toString n

theorem namedModes :
    render 0 = "inexact" ∧ render 1 = "assign" ∧ render 2 = "exact" ∧ render 3 = "assign, exact" :=
  ⟨rfl, rfl, rfl, rfl⟩

theorem numericFallback (mode : Nat) (unnamed : 4 ≤ mode) :
    render mode = "mode " ++ toString mode := by
  rcases mode with _ | _ | _ | _ | _
  all_goals first | rfl | omega

end GoLean.Go.Types.UnifyModeString
