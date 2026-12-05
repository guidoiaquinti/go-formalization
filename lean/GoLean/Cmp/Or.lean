namespace GoLean.Cmp

/-- Direct scan of Go 1.27.0 cmp.Or. The predicate compares a value to Go's zero value. -/
def orFirst {α : Type} (zero : α) (isZero : α → Bool) : List α → α
  | [] => zero
  | x :: xs => if isZero x then orFirst zero isZero xs else x

theorem orFirst_spec {α : Type} (zero : α) (isZero : α → Bool) (xs : List α) :
    orFirst zero isZero xs = ((xs.filter (fun x => !isZero x)).headD zero) := by
  induction xs with
  | nil => rfl
  | cons x xs ih =>
    cases h : isZero x <;> simp [orFirst, h, ih]

end GoLean.Cmp
