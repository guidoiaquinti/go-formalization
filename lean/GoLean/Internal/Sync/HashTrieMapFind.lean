import GoLean.Internal.Sync.HashTrieMapLoad

namespace GoLean.Internal.Sync

/-- Go 1.27.0 internal/sync/hashtriemap.go:426–471.
For a stable trie, a match returns the remaining hash path length at
the entry slot. An exhausted path without an entry is invalid. -/
def hashTrieMapFind [BEq κ] (key : κ) (value : υ) (equal : Option (υ → υ → Bool))
    (root : Nat → Option (LoadNode κ υ)) : List Nat → Except Unit (Option Nat)
  | [] => .error ()
  | index :: rest =>
    match root index with
    | none => .ok none
    | some (.entry entries) =>
      .ok ((entryLookupWithValue key value equal entries).map (fun _ => rest.length))
    | some (.indirect children) => hashTrieMapFind key value equal children rest

theorem hashTrieMapFind_emptySlot [BEq κ] (key : κ) (value : υ)
    (equal : Option (υ → υ → Bool)) (root : Nat → Option (LoadNode κ υ))
    (index : Nat) (rest : List Nat) (h : root index = none) :
    hashTrieMapFind key value equal root (index :: rest) = .ok none := by
  simp [hashTrieMapFind, h]

theorem hashTrieMapFind_match [BEq κ] [LawfulBEq κ] (key : κ) (value : υ)
    (root : Nat → Option (LoadNode κ υ)) (index : Nat) (rest : List Nat)
    (h : root index = some (.entry [(key, value)])) :
    hashTrieMapFind key value none root (index :: rest) = .ok (some rest.length) := by
  simp [hashTrieMapFind, h, entryLookupWithValue]

end GoLean.Internal.Sync
