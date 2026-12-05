import GoLean.Unicode.RangeIs

namespace GoLean.Unicode.RangeIs

def is16 (ranges : List Span) (r : Nat) : Bool := ranges.any (contains r)
def is32 (ranges : List Span) (r : Nat) : Bool := ranges.any (contains r)

def isExcludingLatin (table : Option Table) (offset : Nat) (r : Int) : Option Bool :=
  is (table.map fun t => { t with bmp := t.bmp.drop offset }) r

theorem is16_spec (ranges : List Span) (r : Nat) :
    is16 ranges r = true ↔ ∃ (lo hi stride : Nat),
      (lo, hi, stride) ∈ ranges ∧ lo ≤ r ∧ r ≤ hi ∧ (r - lo) % stride = 0 := by
  rw [is16, List.any_eq_true]
  constructor
  · rintro ⟨⟨lo, hi, stride⟩, member, hit⟩
    exact ⟨lo, hi, stride, member, by simpa [contains, and_assoc] using hit⟩
  · rintro ⟨lo, hi, stride, member, hit⟩
    exact ⟨(lo, hi, stride), member, by simpa [contains, and_assoc] using hit⟩

theorem is32_spec (ranges : List Span) (r : Nat) :
    is32 ranges r = true ↔ ∃ (lo hi stride : Nat),
      (lo, hi, stride) ∈ ranges ∧ lo ≤ r ∧ r ≤ hi ∧ (r - lo) % stride = 0 :=
  is16_spec ranges r

theorem isExcludingLatin_spec (t : Table) (offset : Nat) (r : Int) :
    isExcludingLatin (some t) offset r = is (some ⟨t.bmp.drop offset, t.supplementary⟩) r := rfl

theorem isExcludingLatin_nil (offset : Nat) (r : Int) :
    isExcludingLatin none offset r = none := rfl

end GoLean.Unicode.RangeIs
