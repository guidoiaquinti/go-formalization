namespace GoLean.Go.Types.CheckerHasVarSize

inductive Shape where
  | fixed
  | parameter
  | array (element : Shape)
  | fields (first rest : Shape)
  | alias (rhs : Shape)
  | named (identity : Nat) (rhs : Shape) (simd : Bool)

abbrev Cache := Nat → Option Bool

private def write (cache : Cache) (id : Nat) (value : Bool) : Cache :=
  fun key => if key = id then some value else cache key

def hasVarSize : Shape → Cache → Bool × Cache
  | .fixed, cache => (false, cache)
  | .parameter, cache => (true, cache)
  | .array element, cache => hasVarSize element cache
  | .fields first rest, cache =>
    let (isVariable, afterFirst) := hasVarSize first cache
    if isVariable then (true, afterFirst) else hasVarSize rest afterFirst
  | .alias rhs, cache => hasVarSize rhs cache
  | .named id rhs simd, cache =>
    match cache id with
    | some isVariable => (isVariable, cache)
    | none =>
      let (isVariable, afterRHS) := hasVarSize rhs cache
      let result := isVariable || simd
      (result, write afterRHS id result)

theorem scalar_shape (cache : Cache) :
    hasVarSize .fixed cache = (false, cache) ∧ hasVarSize .parameter cache = (true, cache) := by
  exact ⟨rfl, rfl⟩

theorem wrappers (rhs : Shape) (cache : Cache) :
    hasVarSize (.array rhs) cache = hasVarSize rhs cache ∧
    hasVarSize (.alias rhs) cache = hasVarSize rhs cache := by
  exact ⟨rfl, rfl⟩

theorem fields_short_circuit (first rest : Shape) (cache afterFirst : Cache) (isVariable : Bool)
    (firstResult : hasVarSize first cache = (isVariable, afterFirst)) :
    hasVarSize (.fields first rest) cache =
      if isVariable then (true, afterFirst) else hasVarSize rest afterFirst := by
  simp [hasVarSize, firstResult]

theorem named_cached (id : Nat) (rhs : Shape) (simd : Bool) (cache : Cache) (isVariable : Bool)
    (cached : cache id = some isVariable) :
    hasVarSize (.named id rhs simd) cache = (isVariable, cache) := by
  simp [hasVarSize, cached]

theorem named_resolved (id : Nat) (rhs : Shape) (cache afterRHS : Cache) (isVariable : Bool)
    (cold : cache id = none) (result : hasVarSize rhs cache = (isVariable, afterRHS)) :
    (hasVarSize (.named id rhs false) cache).1 = isVariable ∧
    (hasVarSize (.named id rhs false) cache).2 id = some isVariable ∧
    ∀ key, key ≠ id → (hasVarSize (.named id rhs false) cache).2 key = afterRHS key := by
  simp [hasVarSize, cold, result, write]
  intro key other
  simp [other]

theorem simd_override (id : Nat) (rhs : Shape) (cache afterRHS : Cache) (isVariable : Bool)
    (cold : cache id = none) (result : hasVarSize rhs cache = (isVariable, afterRHS)) :
    (hasVarSize (.named id rhs true) cache).1 = true ∧
    (hasVarSize (.named id rhs true) cache).2 id = some true ∧
    ∀ key, key ≠ id → (hasVarSize (.named id rhs true) cache).2 key = afterRHS key := by
  simp [hasVarSize, cold, result, write]
  intro key other
  simp [other]

end GoLean.Go.Types.CheckerHasVarSize
