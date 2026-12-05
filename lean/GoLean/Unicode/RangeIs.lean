namespace GoLean.Unicode.RangeIs

abbrev Span := Nat × Nat × Nat

structure Table where
  bmp : List Span
  supplementary : List Span

def contains (r : Nat) (span : Span) : Bool :=
  let (lo, hi, stride) := span
  lo ≤ r && r ≤ hi && (r - lo) % stride == 0

def is (table : Option Table) (r : Int) : Option Bool := do
  let t ← table
  return if r < 0 then false
    else if r < 65536 then t.bmp.any (contains r.toNat)
    else t.supplementary.any (contains r.toNat)

theorem is_nil (r : Int) : is none r = none := rfl

theorem is_negative (t : Table) (r : Int) (h : r < 0) :
    is (some t) r = some false := by simp [is, h]

theorem is_bmp (t : Table) (r : Int) (lo : 0 ≤ r) (hi : r < 65536) :
    is (some t) r = some true ↔
      ∃ s ∈ t.bmp, contains r.toNat s = true := by
  simp [is, Int.not_lt.mpr lo, hi, List.any_eq_true]

theorem is_supplementary (t : Table) (r : Int) (lo : 65536 ≤ r) :
    is (some t) r = some true ↔
      ∃ s ∈ t.supplementary, contains r.toNat s = true := by
  have nonnegative : ¬ r < 0 := by omega
  simp [is, nonnegative, Int.not_lt.mpr lo, List.any_eq_true]

theorem is_bmp_stride (t : Table) (r : Int) (lo : 0 ≤ r) (hi : r < 65536) :
    is (some t) r = some true ↔
      ∃ (first last stride : Nat), (first, last, stride) ∈ t.bmp ∧
        first ≤ r.toNat ∧ r.toNat ≤ last ∧ (r.toNat - first) % stride = 0 := by
  rw [is_bmp t r lo hi]
  constructor
  · rintro ⟨⟨first, last, stride⟩, member, hit⟩
    exact ⟨first, last, stride, member, by simpa [contains, and_assoc] using hit⟩
  · rintro ⟨first, last, stride, member, hit⟩
    exact ⟨(first, last, stride), member, by simpa [contains, and_assoc] using hit⟩

theorem is_supplementary_stride (t : Table) (r : Int) (lo : 65536 ≤ r) :
    is (some t) r = some true ↔
      ∃ (first last stride : Nat), (first, last, stride) ∈ t.supplementary ∧
        first ≤ r.toNat ∧ r.toNat ≤ last ∧ (r.toNat - first) % stride = 0 := by
  rw [is_supplementary t r lo]
  constructor
  · rintro ⟨⟨first, last, stride⟩, member, hit⟩
    exact ⟨first, last, stride, member, by simpa [contains, and_assoc] using hit⟩
  · rintro ⟨first, last, stride, member, hit⟩
    exact ⟨(first, last, stride), member, by simpa [contains, and_assoc] using hit⟩

def inTables (r : Int) : List (Option Table) → Option Bool
  | [] => some false
  | first :: rest =>
    match is first r with
    | none => none
    | some true => some true
    | some false => inTables r rest

def isOneOf (tables : List (Option Table)) (r : Int) : Option Bool :=
  inTables r tables

theorem inTables_empty (r : Int) : inTables r [] = some false := rfl

theorem inTables_step (r : Int) (first : Option Table) (rest : List (Option Table)) :
    inTables r (first :: rest) =
      if is first r = some false then inTables r rest else is first r := by
  cases h : is first r with
  | none => simp [inTables, h]
  | some value => cases value <;> simp [inTables, h]

theorem isOneOf_step (r : Int) (first : Option Table) (rest : List (Option Table)) :
    isOneOf (first :: rest) r =
      if is first r = some false then isOneOf rest r else is first r :=
  inTables_step r first rest

theorem isOneOf_empty (r : Int) : isOneOf [] r = some false := rfl

end GoLean.Unicode.RangeIs
