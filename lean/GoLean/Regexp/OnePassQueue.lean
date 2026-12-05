import Init

namespace GoLean.Regexp.OnePassQueue

structure State where
  sparse : List Nat
  dense : List Nat
  size : Nat
  nextIndex : Nat

/-- Go 1.27.0 src/regexp/onepass.go:139–144. Allocate two zeroed
arrays and initialize logical size and traversal to zero. -/
def newQueue (capacity : Int) : Option State :=
  if capacity < 0 then none
  else some ⟨List.replicate capacity.toNat 0, List.replicate capacity.toNat 0, 0, 0⟩

theorem newQueue_zero : newQueue 0 = some ⟨[], [], 0, 0⟩ := rfl

/-- Go 1.27.0 src/regexp/onepass.go:102–104. Test the logical cursor. -/
def empty (s : State) : Bool := s.nextIndex ≥ s.size

theorem empty_atSize (s : State) (same : s.nextIndex = s.size) : empty s = true := by
  simp [empty, same]

/-- Go 1.27.0 src/regexp/onepass.go:106–110. The backing array bounds,
rather than the logical size, govern this unchecked operation. -/
def next (s : State) : Option Nat × State :=
  match s.dense[s.nextIndex]? with
  | none => (none, s)
  | some value => (some value, {s with nextIndex := s.nextIndex + 1})

theorem next_oob (s : State) (outside : s.dense.length ≤ s.nextIndex) :
    next s = (none, s) := by
  simp [next, List.getElem?_eq_none outside]

/-- Go 1.27.0 src/regexp/onepass.go:112–115. Reset cursors, retaining storage. -/
def clear (s : State) : State := {s with size := 0, nextIndex := 0}

theorem clear_storage (s : State) : (clear s).sparse = s.sparse ∧ (clear s).dense = s.dense :=
  ⟨rfl, rfl⟩

/-- Go 1.27.0 src/regexp/onepass.go:117–122. Verify the sparse
position against the occupied dense prefix and its stored key. -/
def contains (s : State) (u : Nat) : Bool :=
  match s.sparse[u]? with
  | none => false
  | some index => index < s.size && s.dense[index]? == some u

theorem contains_oob (s : State) (u : Nat) (outside : s.sparse.length ≤ u) :
    contains s u = false := by simp [contains, List.getElem?_eq_none outside]

/-- Go 1.27.0 src/regexp/onepass.go:130–137. Return a panic flag
if the dense write is out of bounds after the sparse write. -/
def insertNew (s : State) (u : Nat) : Bool × State :=
  if s.sparse.length ≤ u then (false, s)
  else
    let updated := {s with sparse := s.sparse.set u s.size}
    if s.dense.length ≤ s.size then (true, updated)
    else (false, {updated with dense := s.dense.set s.size u, size := s.size + 1})

theorem insertNew_oob (s : State) (u : Nat) (outside : s.sparse.length ≤ u) :
    insertNew s u = (false, s) := by simp [insertNew, outside]

/-- Go 1.27.0 src/regexp/onepass.go:124–128. Skip a key already present. -/
def insert (s : State) (u : Nat) : Bool × State :=
  if contains s u then (false, s) else insertNew s u

theorem insert_duplicate (s : State) (u : Nat) (present : contains s u = true) :
    insert s u = (false, s) := by simp [insert, present]

end GoLean.Regexp.OnePassQueue
