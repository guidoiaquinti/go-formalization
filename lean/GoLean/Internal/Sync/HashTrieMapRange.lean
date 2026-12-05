import GoLean.Sync.MapRange

namespace GoLean.Internal.Sync

/-- Child slots are listed in increasing index order. Empty slots are omitted. -/
inductive RangeTree (α : Type) where
  | empty
  | chain (entries : List α)
  | siblings (first rest : RangeTree α)

def RangeTree.entries : RangeTree α → List α
  | .empty => []
  | .chain entries => entries
  | .siblings first rest => first.entries ++ rest.entries

/-- Go 1.27.0 internal/sync/hashtriemap.go:493–519.
On a stable trie the recursive walk is a traversal of the flattened entries. -/
def hashTrieMapRange (visit : α → Except ε Bool) (root : RangeTree α) :
    List α × Except ε Unit :=
  GoLean.Sync.mapRange visit root.entries

theorem hashTrieMapRange_continues (root : RangeTree α) :
    hashTrieMapRange (fun _ => (.ok true : Except ε Bool)) root =
      (root.entries, .ok ()) :=
  GoLean.Sync.mapRange_continue root.entries

theorem hashTrieMapRange_stopsInChain (visit : α → Except ε Bool)
    (entry : α) (tail : List α) (rest : RangeTree α) (h : visit entry = .ok false) :
    hashTrieMapRange visit (.siblings (.chain (entry :: tail)) rest) = ([entry], .ok ()) := by
  simpa [hashTrieMapRange, RangeTree.entries] using
    GoLean.Sync.mapRange_stop visit entry (tail ++ rest.entries) h

/-- Go 1.27.0 internal/sync/hashtriemap.go:481–486.
The returned iterator keeps the root accessor and loads from the supplied
map state when invoked. The map has been initialized by the caller. -/
def hashTrieMapAll (loadRoot : σ → RangeTree α) :
    (α → Except ε Bool) → σ → (List α × Except ε Unit) :=
  fun yield current => hashTrieMapRange yield (loadRoot current)

theorem hashTrieMapAll_currentRoot (loadRoot : σ → RangeTree α) (current : σ)
    (yield : α → Except ε Bool) :
    hashTrieMapAll loadRoot yield current = hashTrieMapRange yield (loadRoot current) := rfl

private def iterChain (yield : α → Except ε Bool) : List α → List α × Except ε Bool
  | [] => ([], .ok true)
  | entry :: rest =>
    match yield entry with
    | .error problem => ([entry], .error problem)
    | .ok false => ([entry], .ok false)
    | .ok true =>
      let (trace, result) := iterChain yield rest
      (entry :: trace, result)

/-- Go 1.27.0 internal/sync/hashtriemap.go:498–519.
A child that stops or panics prevents traversal of any later sibling. -/
def hashTrieMapIter (yield : α → Except ε Bool) : RangeTree α → List α × Except ε Bool
  | .empty => ([], .ok true)
  | .chain entries => iterChain yield entries
  | .siblings first rest =>
    let (trace, result) := hashTrieMapIter yield first
    match result with
    | .ok true =>
      let (remaining, finalResult) := hashTrieMapIter yield rest
      (trace ++ remaining, finalResult)
    | _ => (trace, result)

theorem hashTrieMapIter_empty (yield : α → Except ε Bool) :
    hashTrieMapIter yield .empty = ([], .ok true) := rfl

theorem hashTrieMapIter_stopped (yield : α → Except ε Bool) (entry : α) (tail : List α)
    (rest : RangeTree α) (h : yield entry = .ok false) :
    hashTrieMapIter yield (.siblings (.chain (entry :: tail)) rest) =
      ([entry], .ok false) := by
  simp [hashTrieMapIter, iterChain, h]

end GoLean.Internal.Sync
