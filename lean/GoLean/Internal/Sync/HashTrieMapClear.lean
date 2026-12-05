namespace GoLean.Internal.Sync

structure TrieRoot where
  generation : Nat
  entries : List Nat

/-- Go 1.27.0 internal/sync/hashtriemap.go:522–528.
Root generations abstract pointer identity. Initialization supplies an empty
root when there was none, and Clear publishes a distinct empty root. -/
def hashTrieMapClear (root : Option TrieRoot) : TrieRoot :=
  let initialized := root.getD ⟨0, []⟩
  ⟨initialized.generation + 1, []⟩

theorem hashTrieMapClear_replaces (root : TrieRoot) :
    hashTrieMapClear (some root) = ⟨root.generation + 1, []⟩ := rfl

theorem hashTrieMapClear_initializes :
    hashTrieMapClear none = ⟨1, []⟩ := rfl

/-- Go 1.27.0 internal/sync/hashtriemap.go:30–34.
A missing root denotes the zero-value map before delegated initialization. -/
def hashTrieMapInit (root : Option TrieRoot) : TrieRoot :=
  root.getD ⟨0, []⟩

theorem hashTrieMapInit_zero : hashTrieMapInit none = ⟨0, []⟩ := rfl

theorem hashTrieMapInit_preserves (root : TrieRoot) :
    hashTrieMapInit (some root) = root := rfl

/-- Go 1.27.0 internal/sync/hashtriemap.go:37–56.
The input root is the map state at the protected recheck. -/
def hashTrieMapInitSlow (root : Option TrieRoot) : TrieRoot :=
  match root with
  | none => ⟨0, []⟩
  | some existing => existing

theorem hashTrieMapInitSlow_publishes :
    hashTrieMapInitSlow none = ⟨0, []⟩ := rfl

theorem hashTrieMapInitSlow_recheck (root : TrieRoot) :
    hashTrieMapInitSlow (some root) = root := rfl

end GoLean.Internal.Sync
