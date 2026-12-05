namespace GoLean.Go.Types.NodeQueueLess

structure Node where
  constant : Bool
  dependencies : Nat
  sourceOrder : Nat

def less (x y : Node) : Bool :=
  if x.constant ≠ y.constant then x.constant
  else decide (x.dependencies < y.dependencies ∨
    x.dependencies = y.dependencies ∧ x.sourceOrder < y.sourceOrder)

private def rank (node : Node) : Nat := if node.constant then 0 else 1

/-- An independent lexicographic condition over the three priority keys. -/
theorem priority (x y : Node) : less x y = decide
    (rank x < rank y ∨
      rank x = rank y ∧ x.dependencies < y.dependencies ∨
      rank x = rank y ∧ x.dependencies = y.dependencies ∧ x.sourceOrder < y.sourceOrder) := by
  rcases x with ⟨xc, xd, xo⟩
  rcases y with ⟨yc, yd, yo⟩
  cases xc <;> cases yc <;> simp [less, rank]

theorem same_node (x : Node) : less x x = false := by simp [less]

end GoLean.Go.Types.NodeQueueLess
