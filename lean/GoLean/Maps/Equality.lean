namespace GoLean.Maps.Equality

def lookup (keyEqual : K → K → Bool) (key : K) (entries : List (K × V)) : Option V :=
  (entries.find? fun entry => keyEqual key entry.1).map Prod.snd

private def scan (keyEqual : K → K → Bool) (compareValues : V₁ → V₂ → Option Bool)
    (right : List (K × V₂)) : List (K × V₁) → Option Bool
  | [] => some true
  | (key, value) :: rest => do
    match lookup keyEqual key right with
    | none => some false
    | some other =>
      if ← compareValues value other then scan keyEqual compareValues right rest
      else some false

/-- Go 1.27.0 maps/maps.go:25–37. The left list fixes a permissible map
iteration order. A missing comparison result represents a callback panic. -/
def equalFunc (keyEqual : K → K → Bool) (compareValues : V₁ → V₂ → Option Bool)
    (left : List (K × V₁)) (right : List (K × V₂)) : Option Bool :=
  if left.length = right.length then scan keyEqual compareValues right left else some false

/-- Go 1.27.0 maps/maps.go:15–25. Key and value equality are supplied
separately, so either can reject a nonreflexive value. -/
def equal (keyEqual : K → K → Bool) (valueEqual : V → V → Bool)
    (left right : List (K × V)) : Bool :=
  (equalFunc keyEqual (fun a b => some (valueEqual a b)) left right).getD false

private theorem scan_true (keyEqual : K → K → Bool)
    (compareValues : V₁ → V₂ → Option Bool) (right : List (K × V₂))
    (left : List (K × V₁)) :
    scan keyEqual compareValues right left = some true ↔
      ∀ entry ∈ left, ∃ other, lookup keyEqual entry.1 right = some other ∧
        compareValues entry.2 other = some true := by
  induction left with
  | nil => simp [scan]
  | cons entry rest ih =>
    obtain ⟨key, value⟩ := entry
    cases h : lookup keyEqual key right with
    | none => simp [scan, h]
    | some other =>
      cases c : compareValues value other with
      | none => simp [scan, h, c]
      | some b => cases b <;> simp [scan, h, c, ih]

theorem equalFunc_true (keyEqual : K → K → Bool)
    (compareValues : V₁ → V₂ → Option Bool)
    (left : List (K × V₁)) (right : List (K × V₂)) :
    equalFunc keyEqual compareValues left right = some true ↔
      left.length = right.length ∧
      ∀ entry ∈ left, ∃ other, lookup keyEqual entry.1 right = some other ∧
        compareValues entry.2 other = some true := by
  by_cases lengths : left.length = right.length <;>
    simp [equalFunc, lengths, scan_true]

theorem equalFunc_mismatch (keyEqual : K → K → Bool)
    (compareValues : V₁ → V₂ → Option Bool)
    (left : List (K × V₁)) (right : List (K × V₂)) (size : left.length ≠ right.length) :
    equalFunc keyEqual compareValues left right = some false := by
  simp [equalFunc, size]

theorem equalFunc_missingFirst (keyEqual : K → K → Bool)
    (compareValues : V₁ → V₂ → Option Bool) (key : K) (value : V₁)
    (rest : List (K × V₁)) (right : List (K × V₂))
    (size : (List.cons (key, value) rest).length = right.length)
    (missing : lookup keyEqual key right = none) :
    equalFunc keyEqual compareValues ((key, value) :: rest) right = some false := by
  simp [equalFunc, scan, size, missing]

theorem equalFunc_firstFalse (keyEqual : K → K → Bool)
    (compareValues : V₁ → V₂ → Option Bool) (key : K) (value : V₁) (other : V₂)
    (rest : List (K × V₁)) (right : List (K × V₂))
    (size : (List.cons (key, value) rest).length = right.length)
    (present : lookup keyEqual key right = some other)
    (rejected : compareValues value other = some false) :
    equalFunc keyEqual compareValues ((key, value) :: rest) right = some false := by
  simp [equalFunc, scan, size, present, rejected]

theorem equalFunc_firstPanic (keyEqual : K → K → Bool)
    (compareValues : V₁ → V₂ → Option Bool) (key : K) (value : V₁) (other : V₂)
    (rest : List (K × V₁)) (right : List (K × V₂))
    (size : (List.cons (key, value) rest).length = right.length)
    (present : lookup keyEqual key right = some other)
    (failure : compareValues value other = none) :
    equalFunc keyEqual compareValues ((key, value) :: rest) right = none := by
  simp [equalFunc, scan, size, present, failure]

theorem equal_true (keyEqual : K → K → Bool) (valueEqual : V → V → Bool)
    (left right : List (K × V)) :
    equal keyEqual valueEqual left right = true ↔
      left.length = right.length ∧
      ∀ entry ∈ left, ∃ other, lookup keyEqual entry.1 right = some other ∧
        valueEqual entry.2 other = true := by
  have result := equalFunc_true keyEqual (fun a b => some (valueEqual a b)) left right
  simpa [equal, Option.getD_eq_iff] using result

end GoLean.Maps.Equality
