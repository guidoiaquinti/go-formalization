import GoLean.Sync.MapLoad

namespace GoLean.Internal.Sync

/-- Go 1.27.0 internal/sync/hashtriemap.go:205–275.
Projects the sequential bindings and previous value from trie insertion or replacement. -/
def hashTrieMapSwap [BEq κ] (key : κ) (value : υ) (entries : List (κ × υ)) :
    Option υ × List (κ × υ) :=
  GoLean.Sync.mapSwap key value entries

theorem hashTrieMapSwap_previous [BEq κ] (key : κ) (value : υ) (entries : List (κ × υ)) :
    (hashTrieMapSwap key value entries).1 = GoLean.Sync.mapLoad key entries := rfl

theorem hashTrieMapSwap_updated [BEq κ] [LawfulBEq κ] (key : κ) (value : υ)
    (entries : List (κ × υ)) :
    GoLean.Sync.mapLoad key (hashTrieMapSwap key value entries).2 = some value :=
  GoLean.Sync.mapSwap_updated key value entries

/-- Go 1.27.0 internal/sync/hashtriemap.go:198–201.
At the sequential binding level, Store projects the updated state from Swap. -/
def hashTrieMapStore [BEq κ] (key : κ) (value : υ) (entries : List (κ × υ)) :
    List (κ × υ) :=
  (hashTrieMapSwap key value entries).2

theorem hashTrieMapStore_load [BEq κ] [LawfulBEq κ] (key : κ) (value : υ)
    (entries : List (κ × υ)) :
    GoLean.Sync.mapLoad key (hashTrieMapStore key value entries) = some value :=
  GoLean.Sync.mapSwap_updated key value entries

/-- Go 1.27.0 internal/sync/hashtriemap.go:88–163, projected to stable bindings. -/
def hashTrieMapLoadOrStore [BEq κ] (key : κ) (value : υ) (entries : List (κ × υ)) :
    υ × Bool × List (κ × υ) :=
  GoLean.Sync.mapLoadOrStore key value entries

theorem hashTrieMapLoadOrStore_present [BEq κ] (key : κ) (value existing : υ)
    (entries : List (κ × υ)) (h : GoLean.Sync.mapLoad key entries = some existing) :
    hashTrieMapLoadOrStore key value entries = (existing, true, entries) :=
  GoLean.Sync.mapLoadOrStore_present key value existing entries h

theorem hashTrieMapLoadOrStore_missing [BEq κ] [LawfulBEq κ] (key : κ) (value : υ)
    (entries : List (κ × υ)) (h : GoLean.Sync.mapLoad key entries = none) :
    (hashTrieMapLoadOrStore key value entries).1 = value ∧
    (hashTrieMapLoadOrStore key value entries).2.1 = false ∧
    GoLean.Sync.mapLoad key (hashTrieMapLoadOrStore key value entries).2.2 = some value :=
  GoLean.Sync.mapLoadOrStore_missing key value entries h

/-- Go 1.27.0 internal/sync/hashtriemap.go:309–356, projected to stable bindings. -/
def hashTrieMapLoadAndDelete [BEq κ] (key : κ) (entries : List (κ × υ)) :
    Option υ × List (κ × υ) :=
  GoLean.Sync.mapLoadAndDelete key entries

theorem hashTrieMapLoadAndDelete_previous [BEq κ] (key : κ) (entries : List (κ × υ)) :
    (hashTrieMapLoadAndDelete key entries).1 = GoLean.Sync.mapLoad key entries := rfl

theorem hashTrieMapLoadAndDelete_missing [BEq κ] (key : κ) (entries : List (κ × υ)) :
    GoLean.Sync.mapLoad key (hashTrieMapLoadAndDelete key entries).2 = none :=
  GoLean.Sync.mapLoadAndDelete_missing key entries

/-- Go 1.27.0 internal/sync/hashtriemap.go:358–361. -/
def hashTrieMapDelete [BEq κ] (key : κ) (entries : List (κ × υ)) : List (κ × υ) :=
  (hashTrieMapLoadAndDelete key entries).2

theorem hashTrieMapDelete_missing [BEq κ] (key : κ) (entries : List (κ × υ)) :
    GoLean.Sync.mapLoad key (hashTrieMapDelete key entries) = none :=
  hashTrieMapLoadAndDelete_missing key entries

theorem hashTrieMapDelete_absent [BEq κ] (key : κ) (entries : List (κ × υ))
    (h : GoLean.Sync.mapLoad key entries = none) : hashTrieMapDelete key entries = entries :=
  GoLean.Sync.mapDelete_absent key entries h

/-- Go 1.27.0 internal/sync/hashtriemap.go:368–415, for comparable values
and a stable sequential map. -/
def hashTrieMapCompareAndDelete [BEq κ] [BEq υ] (key : κ) (old : υ)
    (entries : List (κ × υ)) : Bool × List (κ × υ) :=
  GoLean.Sync.mapCompareAndDelete key old entries

theorem hashTrieMapCompareAndDelete_absent [BEq κ] [BEq υ] (key : κ) (old : υ)
    (entries : List (κ × υ)) (h : GoLean.Sync.mapLoad key entries = none) :
    hashTrieMapCompareAndDelete key old entries = (false, entries) :=
  GoLean.Sync.mapCompareAndDelete_absent key old entries h

theorem hashTrieMapCompareAndDelete_match [BEq κ] [BEq υ] [LawfulBEq υ] (key : κ) (old : υ)
    (entries : List (κ × υ)) (h : GoLean.Sync.mapLoad key entries = some old) :
    hashTrieMapCompareAndDelete key old entries = (true, GoLean.Sync.mapDelete key entries) :=
  GoLean.Sync.mapCompareAndDelete_match key old entries h

/-- Go 1.27.0 internal/sync/hashtriemap.go:280–304, on stable comparable bindings. -/
def hashTrieMapCompareAndSwap [BEq κ] [BEq υ] (key : κ) (old new : υ)
    (entries : List (κ × υ)) : Bool × List (κ × υ) :=
  GoLean.Sync.mapCompareAndSwap key old new entries

theorem hashTrieMapCompareAndSwap_absent [BEq κ] [BEq υ] (key : κ) (old new : υ)
    (entries : List (κ × υ)) (h : GoLean.Sync.mapLoad key entries = none) :
    hashTrieMapCompareAndSwap key old new entries = (false, entries) :=
  GoLean.Sync.mapCompareAndSwap_absent key old new entries h

theorem hashTrieMapCompareAndSwap_match [BEq κ] [LawfulBEq κ] [BEq υ] [LawfulBEq υ]
    (key : κ) (old new : υ) (entries : List (κ × υ))
    (h : GoLean.Sync.mapLoad key entries = some old) :
    (hashTrieMapCompareAndSwap key old new entries).1 = true ∧
    GoLean.Sync.mapLoad key (hashTrieMapCompareAndSwap key old new entries).2 = some new :=
  GoLean.Sync.mapCompareAndSwap_match key old new entries h

end GoLean.Internal.Sync
