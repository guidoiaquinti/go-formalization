namespace GoLean.Errors

/-- Go 1.27.0 src/errors/join.go:20–35. Count nonnil slots before
allocating; then append the surviving interface identities in order. -/
def joinErrors (slots : List (Option Nat)) : Option (Nat × List Nat) :=
  let n := slots.countP Option.isSome
  if n == 0 then none else some (n, slots.filterMap id)

private theorem join_slot_count (slots : List (Option Nat)) :
    slots.countP Option.isSome = (slots.filterMap id).length := by
  induction slots with
  | nil => rfl
  | cons slot rest ih => cases slot <;> simp [ih]

theorem joinErrors_order_capacity (slots : List (Option Nat)) :
    joinErrors slots = match slots.filterMap id with
      | [] => none
      | first :: rest => some (rest.length + 1, first :: rest) := by
  unfold joinErrors
  rw [join_slot_count]
  cases slots.filterMap id <;> rfl

end GoLean.Errors
