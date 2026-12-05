namespace GoLean.Internal.Sync

inductive LoadNode (κ υ : Type) where
  | entry (bindings : List (κ × υ))
  | indirect (children : Nat → Option (LoadNode κ υ))

/-- Go 1.27.0 internal/sync/hashtriemap.go:579–587. -/
def entryLookup [BEq κ] (key : κ) : List (κ × υ) → Option υ
  | [] => none
  | (stored, value) :: rest => if stored == key then some value else entryLookup key rest

/-- Go 1.27.0 internal/sync/hashtriemap.go:64–82.
The path supplies the hash nibbles in most-significant-first order.
An error represents exhaustion of those nibbles at an indirect node. -/
def hashTrieMapLoad [BEq κ] (key : κ) (root : Nat → Option (LoadNode κ υ)) :
    List Nat → Except Unit (Option υ)
  | [] => .error ()
  | index :: rest =>
    match root index with
    | none => .ok none
    | some (.entry bindings) => .ok (entryLookup key bindings)
    | some (.indirect children) => hashTrieMapLoad key children rest

theorem hashTrieMapLoad_missing [BEq κ] (key : κ) (root : Nat → Option (LoadNode κ υ))
    (index : Nat) (rest : List Nat) (h : root index = none) :
    hashTrieMapLoad key root (index :: rest) = .ok none := by
  simp [hashTrieMapLoad, h]

theorem hashTrieMapLoad_collision [BEq κ] [LawfulBEq κ] (key other : κ)
    (value otherValue : υ) (root : Nat → Option (LoadNode κ υ)) (index : Nat)
    (rest : List Nat) (h : root index = some (.entry [(other, otherValue), (key, value)]))
    (hne : other ≠ key) :
    hashTrieMapLoad key root (index :: rest) = .ok (some value) := by
  simp [hashTrieMapLoad, h, entryLookup, hne]

theorem entryLookup_empty [BEq κ] (key : κ) :
    entryLookup (υ := υ) key [] = none := rfl

theorem entryLookup_skip [BEq κ] (key other : κ) (value : υ)
    (tail : List (κ × υ)) (h : (other == key) = false) :
    entryLookup key ((other, value) :: tail) = entryLookup key tail := by
  simp [entryLookup, h]

/-- Go 1.27.0 internal/sync/hashtriemap.go:589–597.
Only a matching key reaches the optional value comparison. -/
def entryLookupWithValue [BEq κ] (key : κ) (value : υ)
    (equal : Option (υ → υ → Bool)) : List (κ × υ) → Option υ
  | [] => none
  | (stored, actual) :: rest =>
    if stored == key && (equal.map (fun compare => compare actual value)).getD true then
      some actual
    else entryLookupWithValue key value equal rest

theorem entryLookupWithValue_noComparator [BEq κ] (key : κ) (value : υ)
    (entries : List (κ × υ)) :
    entryLookupWithValue key value none entries = entryLookup key entries := by
  induction entries with
  | nil => rfl
  | cons entry rest ih =>
    obtain ⟨stored, actual⟩ := entry
    simp [entryLookupWithValue, entryLookup, ih]

theorem entryLookupWithValue_rejected [BEq κ] [LawfulBEq κ] (key : κ) (actual value : υ)
    (equal : υ → υ → Bool) (rest : List (κ × υ)) (h : equal actual value = false) :
    entryLookupWithValue key value (some equal) ((key, actual) :: rest) =
      entryLookupWithValue key value (some equal) rest := by
  simp [entryLookupWithValue, h]

end GoLean.Internal.Sync
