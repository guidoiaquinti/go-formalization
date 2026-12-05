namespace GoLean.Internal.Sync

inductive Expansion where
  | collision
  | split (shared : List Nat) (oldSlot newSlot : Nat)
  | exhausted

private def splitHashes (shared : List Nat) : List (Nat × Nat) → Expansion
  | [] => .exhausted
  | (oldSlot, newSlot) :: rest =>
    if oldSlot == newSlot then splitHashes (oldSlot :: shared) rest
    else .split shared.reverse oldSlot newSlot

/-- Go 1.27.0 internal/sync/hashtriemap.go:167–196.
The list supplies paired hash nibbles below the occupied slot. -/
def hashTrieMapExpand (sameHash : Bool) (remaining : List (Nat × Nat)) : Expansion :=
  if sameHash then .collision else splitHashes [] remaining

theorem hashTrieMapExpand_collision (remaining : List (Nat × Nat)) :
    hashTrieMapExpand true remaining = .collision := rfl

theorem hashTrieMapExpand_diverges (oldSlot newSlot : Nat) (rest : List (Nat × Nat))
    (h : oldSlot ≠ newSlot) :
    hashTrieMapExpand false ((oldSlot, newSlot) :: rest) = .split [] oldSlot newSlot := by
  simp [hashTrieMapExpand, splitHashes, h]

end GoLean.Internal.Sync
