namespace GoLean.Go.Types.ContextLookup

structure Entry where
  origin : Nat
  args : List Nat
  instanceID : Nat

abbrev Buckets := Nat → List Entry

private def matchesEntry (origin : Nat) (args : List Nat) (entry : Entry) : Bool :=
  args == entry.args && origin == entry.origin

/-- Go 1.27.0, go/types/context.go:90–106 and predicates.go:512–518.
Search only the requested hash bucket and return the first entry
with both identical ordered arguments and identical origin. IDs
stand for equivalence classes of Go's Identical relation. -/
def lookup (buckets : Buckets) (hash origin : Nat) (args : List Nat) : Option Nat :=
  ((buckets hash).find? (matchesEntry origin args)).map (·.instanceID)

theorem bucket_local (first second : Buckets) (hash origin : Nat) (args : List Nat)
    (same : first hash = second hash) :
    lookup first hash origin args = lookup second hash origin args := by
  simp [lookup, same]

theorem empty_bucket (buckets : Buckets) (hash origin : Nat) (args : List Nat)
    (empty : buckets hash = []) :
    lookup buckets hash origin args = none := by
  simp [lookup, empty]

private theorem find_skips_misses (origin : Nat) (args : List Nat) (before after : List Entry)
    (miss : ∀ entry ∈ before, entry.origin ≠ origin ∨ entry.args ≠ args) :
    (before ++ after).find? (matchesEntry origin args) = after.find? (matchesEntry origin args) := by
  induction before with
  | nil => rfl
  | cons head tail ih =>
    have headMiss := miss head (by simp)
    have tailMiss : ∀ entry ∈ tail, entry.origin ≠ origin ∨ entry.args ≠ args :=
      fun entry member => miss entry (by simp [member])
    cases headMiss with
    | inl other => simp [matchesEntry, Ne.symm other, ih tailMiss]
    | inr other => simp [matchesEntry, Ne.symm other, ih tailMiss]

theorem first_identical (buckets : Buckets) (hash origin : Nat) (args : List Nat)
    (before after : List Entry) (found : Entry)
    (bucket : buckets hash = before ++ found :: after)
    (miss : ∀ entry ∈ before, entry.origin ≠ origin ∨ entry.args ≠ args)
    (sameOrigin : found.origin = origin) (sameArgs : found.args = args) :
    lookup buckets hash origin args = some found.instanceID := by
  rw [lookup, bucket, find_skips_misses origin args before _ miss]
  simp [matchesEntry, sameOrigin, sameArgs]

theorem no_identical (buckets : Buckets) (hash origin : Nat) (args : List Nat)
    (miss : ∀ entry ∈ buckets hash, entry.origin ≠ origin ∨ entry.args ≠ args) :
    lookup buckets hash origin args = none := by
  unfold lookup
  have equation := find_skips_misses origin args (buckets hash) [] miss
  simpa using congrArg (Option.map Entry.instanceID) equation

end GoLean.Go.Types.ContextLookup
