import GoLean.Cmp.Compare

namespace GoLean.Cmp

/-- The two clauses of Go 1.27.0 cmp.Less in evaluation order. -/
def lessOrdered {α : Type} (isNaN : α → Bool) (lt : α → α → Bool) (x y : α) : Bool :=
  (isNaN x && !isNaN y) || lt x y

theorem lessOrdered_spec {α : Type} (isNaN : α → Bool) (lt : α → α → Bool)
    (x y : α) (unordered : isNaN y = true → lt x y = false) :
    lessOrdered isNaN lt x y = precedes isNaN lt x y := by
  cases h : isNaN y <;> simp_all [lessOrdered, precedes]

end GoLean.Cmp
