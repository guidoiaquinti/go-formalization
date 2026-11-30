namespace GoLean.Crypto.Internal.Fips140.Alias

structure Slice where
  base : Nat
  length : Nat

/-- Go 1.27.0 crypto/internal/fips140/alias/alias.go:13–17.
Nonempty slices point to contiguous, addressable bytes. -/
def anyOverlap (x y : Slice) : Bool :=
  x.length > 0 && y.length > 0 &&
    x.base ≤ y.base + y.length - 1 && y.base ≤ x.base + x.length - 1

/-- Go 1.27.0 crypto/internal/fips140/alias/alias.go:25–30. -/
def inexactOverlap (x y : Slice) : Bool :=
  if x.length == 0 || y.length == 0 || x.base == y.base then false
  else anyOverlap x y

theorem anyOverlap_intersection (x y : Slice) :
    anyOverlap x y = true ↔
      ∃ address, x.base ≤ address ∧ address < x.base + x.length ∧
        y.base ≤ address ∧ address < y.base + y.length := by
  simp only [anyOverlap, Bool.and_eq_true, decide_eq_true_eq]
  constructor
  · intro overlaps
    have xStart := Nat.le_max_left x.base y.base
    have yStart := Nat.le_max_right x.base y.base
    refine ⟨max x.base y.base, xStart, ?_, yStart, ?_⟩
    · omega
    · omega
  · rintro ⟨address, xStart, xEnd, yStart, yEnd⟩
    omega

theorem inexactOverlap_distinctStart (x y : Slice) :
    inexactOverlap x y = true ↔ x.base ≠ y.base ∧ anyOverlap x y = true := by
  unfold inexactOverlap
  by_cases xEmpty : x.length = 0
  · simp [anyOverlap, xEmpty]
  by_cases yEmpty : y.length = 0
  · simp [anyOverlap, yEmpty]
  by_cases start : x.base = y.base
  · simp [start]
  · simp [xEmpty, yEmpty, start]

end GoLean.Crypto.Internal.Fips140.Alias
