namespace GoLean.Cmp

/-- Go 1.27.0 cmp.isNaN compares its operand with itself. -/
def unequalToSelf {α : Type} (eq : α → α → Bool) (x : α) : Bool :=
  !(eq x x)

theorem unequalToSelf_reflexive {α : Type} (eq : α → α → Bool) (x : α)
    (reflexive : eq x x = true) : unequalToSelf eq x = false := by
  simp [unequalToSelf, reflexive]

theorem unequalToSelf_unordered {α : Type} (eq : α → α → Bool) (x : α)
    (unordered : eq x x = false) : unequalToSelf eq x = true := by
  simp [unequalToSelf, unordered]

end GoLean.Cmp
