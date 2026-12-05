namespace GoLean.Go.Types.ContextUpdate

structure Instance where
  identity : Nat
  typeClass : Nat

structure Entry where
  origin : Nat
  args : List Nat
  instanceType : Instance

abbrev Buckets := Nat → List Entry

private def matchesType (candidate : Entry) (entry : Entry) : Bool :=
  entry.instanceType.typeClass == candidate.instanceType.typeClass

/-- Go 1.27.0, go/types/context.go:108–135. Nil instance asserts.
Otherwise the first structurally identical instance in the selected
bucket wins. Only a miss appends the candidate and metadata. -/
def update (buckets : Buckets) (hash : Nat) (candidate : Option Entry) :
    Buckets × Except Unit Nat :=
  match candidate with
  | none => (buckets, .error ())
  | some entry =>
    match (buckets hash).find? (matchesType entry) with
    | some found => (buckets, .ok found.instanceType.identity)
    | none =>
      (fun bucket => if bucket == hash then buckets bucket ++ [entry] else buckets bucket,
        .ok entry.instanceType.identity)

theorem nil_no_change (buckets : Buckets) (hash : Nat) :
    update buckets hash none = (buckets, .error ()) := rfl

theorem other_bucket_unchanged (buckets : Buckets) (hash other : Nat) (candidate : Option Entry)
    (different : other ≠ hash) :
    (update buckets hash candidate).1 other = buckets other := by
  cases candidate with
  | none => rfl
  | some entry =>
    cases found : (buckets hash).find? (matchesType entry) <;> simp [update, found, different]

private theorem find_skips_misses (candidate : Entry) (before after : List Entry)
    (miss : ∀ entry ∈ before, entry.instanceType.typeClass ≠ candidate.instanceType.typeClass) :
    (before ++ after).find? (matchesType candidate) = after.find? (matchesType candidate) := by
  induction before with
  | nil => rfl
  | cons head tail ih =>
    have headMiss := miss head (by simp)
    have tailMiss : ∀ entry ∈ tail, entry.instanceType.typeClass ≠ candidate.instanceType.typeClass :=
      fun entry member => miss entry (by simp [member])
    simp [matchesType, headMiss, ih tailMiss]

theorem first_instance (buckets : Buckets) (hash : Nat) (candidate found : Entry)
    (before after : List Entry) (bucket : buckets hash = before ++ found :: after)
    (miss : ∀ entry ∈ before, entry.instanceType.typeClass ≠ candidate.instanceType.typeClass)
    (same : found.instanceType.typeClass = candidate.instanceType.typeClass) :
    update buckets hash (some candidate) = (buckets, .ok found.instanceType.identity) := by
  rw [update, bucket, find_skips_misses candidate before _ miss]
  simp [matchesType, same]

theorem miss_appends (buckets : Buckets) (hash : Nat) (candidate : Entry)
    (miss : ∀ entry ∈ buckets hash, entry.instanceType.typeClass ≠ candidate.instanceType.typeClass) :
    let result := update buckets hash (some candidate)
    result.1 hash = buckets hash ++ [candidate] ∧ result.2 = .ok candidate.instanceType.identity := by
  have equation := find_skips_misses candidate (buckets hash) [] miss
  simp only [List.append_nil, List.find?_nil] at equation
  simp [update, equation]

end GoLean.Go.Types.ContextUpdate
