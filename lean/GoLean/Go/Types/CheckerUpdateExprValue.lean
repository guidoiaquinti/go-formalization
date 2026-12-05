namespace GoLean.Go.Types.CheckerUpdateExprValue

structure Entry (Value : Type) where
  isLeftShiftOperand : Bool
  mode : Nat
  basicType : Nat
  value : Value

abbrev Cache (Value : Type) := Option (List (Nat × Entry Value))

private def replaceValue {Value : Type} (target : Nat) (value : Value) :
    List (Nat × Entry Value) → List (Nat × Entry Value)
  | [] => []
  | (key, entry) :: rest =>
    if key = target then (key, {entry with value}) :: rest
    else (key, entry) :: replaceValue target value rest

/-- Go 1.27.0, go/types/expr.go:375–380. The cache's keys are unique
AST node identities. Updating an existing node changes just the value.
Both absent caches and missing entries remain as they were. -/
def checkerUpdateExprVal {Value : Type} (cache : Cache Value) (target : Nat) (value : Value) :
    Cache Value :=
  cache.map (replaceValue target value)

theorem checkerUpdateExprVal_at_head {Value : Type} (target : Nat) (value : Value)
    (entry : Entry Value) (rest : List (Nat × Entry Value)) :
    checkerUpdateExprVal (some ((target, entry) :: rest)) target value =
      some ((target, {entry with value}) :: rest) := by
  simp [checkerUpdateExprVal, replaceValue]

theorem checkerUpdateExprVal_unrelated {Value : Type} (target key : Nat) (value : Value)
    (entry : Entry Value) (rest : List (Nat × Entry Value)) (different : key ≠ target) :
    checkerUpdateExprVal (some ((key, entry) :: rest)) target value =
      (checkerUpdateExprVal (some rest) target value).map (fun entries => (key, entry) :: entries) := by
  simp [checkerUpdateExprVal, replaceValue, different]

theorem checkerUpdateExprVal_missing {Value : Type} (target : Nat) (value : Value)
    (entries : List (Nat × Entry Value)) (absent : ∀ entry ∈ entries, entry.1 ≠ target) :
    checkerUpdateExprVal (some entries) target value = some entries := by
  induction entries with
  | nil => rfl
  | cons item rest ih =>
    obtain ⟨key, entry⟩ := item
    have different := absent (key, entry) List.mem_cons_self
    have tailAbsent : ∀ item ∈ rest, item.1 ≠ target :=
      fun item found => absent item (List.mem_cons_of_mem _ found)
    rw [checkerUpdateExprVal_unrelated target key value entry rest different, ih tailAbsent]
    rfl

theorem checkerUpdateExprVal_uninitialized {Value : Type} (target : Nat) (value : Value) :
    checkerUpdateExprVal none target value = none := rfl

end GoLean.Go.Types.CheckerUpdateExprValue
