namespace GoLean.Internal.Saferio

private def chunk : Nat := 10 * 2^20

/-- Go 1.27.0 src/internal/saferio/io.go:111–125. Width is the machine
int width, and size and count represent uint64 inputs. -/
def sliceCapWithSize (width size count : Nat) : Int :=
  if count ≥ 2^(width-1) then -1
  else if size > 0 ∧ count > (2^64-1) / size then -1
  else if count * size > chunk then Int.ofNat (max 1 (chunk / size))
  else count

theorem sliceCapWithSize_outOfRange (width size count : Nat)
    (tooLarge : count ≥ 2^(width-1)) :
    sliceCapWithSize width size count = -1 := by
  simp [sliceCapWithSize, tooLarge]

theorem sliceCapWithSize_overflow (width size count : Nat)
    (fits : count < 2^(width-1)) (positive : size > 0)
    (overflow : count > (2^64-1) / size) :
    sliceCapWithSize width size count = -1 := by
  simp [sliceCapWithSize, Nat.not_le.mpr fits, positive, overflow]

theorem sliceCapWithSize_zeroSize (width count : Nat) (fits : count < 2^(width-1)) :
    sliceCapWithSize width 0 count = count := by
  simp [sliceCapWithSize, Nat.not_le.mpr fits, chunk]

theorem sliceCapWithSize_clamped (width size count : Nat)
    (fits : count < 2^(width-1))
    (valid : ¬ (size > 0 ∧ count > (2^64-1) / size))
    (large : count * size > chunk) :
    sliceCapWithSize width size count = Int.ofNat (max 1 (chunk / size)) := by
  simp [sliceCapWithSize, Nat.not_le.mpr fits, valid, large]

/-- The arithmetic specification uses the exact byte cutoff and an unbounded
product to express the uint64 validity check independently of the model's division. -/
theorem sliceCapWithSize_spec (width size count : Nat) :
    sliceCapWithSize width size count =
      if count ≥ 2^(width-1) ∨ count * size ≥ 18446744073709551616 then -1
      else if count * size ≤ 10485760 then Int.ofNat count
      else if size > 10485760 then 1
      else Int.ofNat (10485760 / size) := by
  have overflow :
      (size > 0 ∧ count > (2^64-1) / size) ↔
        count * size ≥ 18446744073709551616 := by
    by_cases zero : size = 0
    · simp [zero]
    · have positive := Nat.pos_of_ne_zero zero
      simp only [positive, true_and, Nat.div_lt_iff_lt_mul positive]
      omega
  unfold sliceCapWithSize
  simp only [overflow]
  by_cases countLarge : count ≥ 2^(width-1)
  · simp [countLarge]
  by_cases productLarge : count * size ≥ 18446744073709551616
  · simp [countLarge, productLarge]
  simp only [countLarge, productLarge, false_or, ite_false]
  change (if count * size > 10485760 then Int.ofNat (max 1 (10485760 / size))
    else Int.ofNat count) = _
  by_cases fits : count * size ≤ 10485760
  · simp [fits, Nat.not_lt.mpr fits]
  by_cases sizeLarge : size > 10485760
  · simp [fits, Nat.lt_of_not_ge fits, sizeLarge, Nat.div_eq_of_lt sizeLarge]
  · have positive : size > 0 := by
      cases size with
      | zero => simp at fits
      | succ _ => omega
    have quotient : 1 ≤ 10485760 / size :=
      (Nat.le_div_iff_mul_le positive).2 (by simp; omega)
    simp [fits, Nat.lt_of_not_ge fits, sizeLarge, Nat.max_eq_right quotient]

/-- Go 1.27.0 src/internal/saferio/io.go:128–132. The generic wrapper
takes the ABI size of its element type as an input to the capacity check. -/
def sliceCap (width elementSize count : Nat) : Int :=
  sliceCapWithSize width elementSize count

theorem sliceCap_elementSize (width elementSize count : Nat) :
    sliceCap width elementSize count = sliceCapWithSize width elementSize count := rfl

theorem sliceCap_zeroSize (width count : Nat) (fits : count < 2^(width-1)) :
    sliceCap width 0 count = count :=
  sliceCapWithSize_zeroSize width count fits

end GoLean.Internal.Saferio
