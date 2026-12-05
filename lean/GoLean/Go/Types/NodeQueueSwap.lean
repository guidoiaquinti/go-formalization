namespace GoLean.Go.Types.NodeQueueSwap

structure State where
  slot : Nat → Nat
  index : Nat → Nat

private def write (f : Nat → Nat) (key value : Nat) : Nat → Nat :=
  fun query => if query = key then value else f query

/-- Slot values are node identities; the index map is shared by every
    reference to a node. Read both pointers before either write. -/
def swap (before : State) (i j : Nat) : State :=
  let x := before.slot i
  let y := before.slot j
  ⟨write (write before.slot i y) j x,
   write (write before.index x j) y i⟩

theorem slots (before : State) (i j query : Nat) :
    (swap before i j).slot query =
      if query = i then before.slot j
      else if query = j then before.slot i else before.slot query := by
  by_cases same : i = j
  · subst j
    by_cases atI : query = i <;> simp [swap, write, atI]
  · by_cases atI : query = i
    · subst query
      simp [swap, write, same]
    · simp [swap, write, atI]

theorem node_indices (before : State) (i j query : Nat) :
    (swap before i j).index query =
      if query = before.slot j then i
      else if query = before.slot i then j else before.index query := by
  simp [swap, write]

end GoLean.Go.Types.NodeQueueSwap
