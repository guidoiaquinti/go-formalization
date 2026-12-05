namespace GoLean.Go.Types.TypeParamsByIdLess

/-- Each ID is present exactly when its slot is in bounds and nonnil.
    An absent ID projects either indexing or nil dereference panic. -/
def less (x y : Option Nat) : Option Bool :=
  match x, y with
  | some a, some b => some (decide (a < b))
  | _, _ => none

theorem increasing_id (x y : Nat) :
    less (some x) (some y) = some true ↔ ∃ extra : Nat, y = x + extra + 1 := by
  simp [less]
  constructor
  · intro lt
    exact ⟨y - x - 1, by omega⟩
  · intro ⟨extra, h⟩
    omega

theorem reversed_or_equal (x y : Nat) :
    less (some x) (some y) = some false ↔ y ≤ x := by
  simp [less, Nat.not_lt]

theorem panics (x y : Option Nat) :
    less x y = none ↔ x = none ∨ y = none := by
  cases x <;> cases y <;> simp [less]

end GoLean.Go.Types.TypeParamsByIdLess
