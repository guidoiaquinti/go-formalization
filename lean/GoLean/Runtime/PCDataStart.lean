import Init.Data.List.Lemmas

namespace GoLean.Runtime.PCDataStart

/-- The caller supplies a valid index in the trailing PC data offset table. -/
def start (offsets : List Nat) (index : Nat) : Option Nat :=
  offsets[index]?

theorem start_at (before after : List Nat) (offset : Nat) :
    start (before ++ offset :: after) before.length = some offset := by
  simp [start]

end GoLean.Runtime.PCDataStart
