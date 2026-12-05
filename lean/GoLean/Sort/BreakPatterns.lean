import Init.Data.BitVec.Lemmas

namespace GoLean.Sort

/-- Go 1.27.0 src/sort/sort.go:70. The returned word is also the updated state. -/
def xorshiftNext (state : BitVec 64) : BitVec 64 :=
  let left := state ^^^ (state <<< 13)
  let right := left ^^^ (left >>> 7)
  right ^^^ (right <<< 17)

/-- The nonnil pointer receiver exposes both the stored and returned word. -/
def xorshiftStep (state : BitVec 64) : BitVec 64 × BitVec 64 :=
  let next := xorshiftNext state
  (next, next)

/-- The finite-word recurrence computes the same value for both observations. -/
theorem xorshiftStep_spec (state : BitVec 64) :
    let first := state.toNat ^^^ ((state.toNat * 8192) % 2^64)
    let second := first ^^^ (first / 128)
    let expected := second ^^^ ((second * 131072) % 2^64)
    ((xorshiftStep state).1.toNat, (xorshiftStep state).2.toNat) =
      (expected, expected) := by
  simp [xorshiftStep, xorshiftNext, Nat.shiftLeft_eq, Nat.shiftRight_eq_div_pow]

theorem xorshiftNext_zero : xorshiftNext 0 = 0 := by decide

theorem xorshiftNext_one : xorshiftNext 1 = 1082269761 := by decide

/-- Go 1.27.0 src/sort/sort.go:77, operating on the unsigned image of the int. -/
def nextPowerOfTwo (word : BitVec width) : BitVec width :=
  let n := word.toNat
  let shift := if n = 0 then 0 else n.log2 + 1
  (1 : BitVec width) <<< shift

/-- The least exponent whose power exceeds the unsigned input determines
the result. The represented word is zero exactly when that power cannot fit. -/
theorem nextPowerOfTwo_spec (word : BitVec width) :
    ∃ k : Nat, word.toNat < 2 ^ k ∧
      (∀ j : Nat, word.toNat < 2 ^ j → k ≤ j) ∧
      (nextPowerOfTwo word).toNat = if k < width then 2 ^ k else 0 := by
  let n := word.toNat
  let k := if n = 0 then 0 else n.log2 + 1
  refine ⟨k, ?_, ?_, ?_⟩
  · by_cases zero : n = 0
    · simp [k, ← show n = word.toNat from rfl, zero]
    · simpa [k, zero] using Nat.lt_log2_self (n := n)
  · intro j greater
    by_cases zero : n = 0
    · simp [k, zero]
    · have h := (Nat.log2_lt zero).mpr greater
      simpa [k, zero] using Nat.succ_le_of_lt h
  · have wordResult : nextPowerOfTwo word = BitVec.ofNat width (2 ^ k) := by
      rw [← BitVec.toNat_inj]
      simp [nextPowerOfTwo, k, n, Nat.shiftLeft_eq, Nat.mod_mul_mod]
    rw [wordResult, BitVec.toNat_ofNat]
    split
    · rename_i fits
      exact Nat.mod_eq_of_lt (Nat.pow_lt_pow_right (by decide) fits)
    · rename_i overflows
      exact Nat.mod_eq_zero_of_dvd (Nat.pow_dvd_pow 2 (Nat.le_of_not_gt overflows))

theorem nextPowerOfTwo_zero : nextPowerOfTwo (0 : BitVec 64) = 1 := by decide

theorem nextPowerOfTwo_strictAtEight : nextPowerOfTwo (8 : BitVec 64) = 16 := by decide

theorem nextPowerOfTwo_signedMin : nextPowerOfTwo (9223372036854775808 : BitVec 64) = 0 := by decide

/-- Go 1.27.0 src/sort/zsortinterface.go:240. Valid nonnegative bounds give
three Swap arguments around the midpoint for ranges at least eight wide. -/
def breakPatterns (width a b : Nat) : List (Nat × Nat) :=
  let size := b - a
  if size < 8 then [] else
    let mask := nextPowerOfTwo (BitVec.ofNat width size) - 1
    let first := a + (size / 4) * 2 - 1
    let state := BitVec.ofNat 64 size
    let random1 := xorshiftNext state
    let random2 := xorshiftNext random1
    let random3 := xorshiftNext random2
    let destination (random : BitVec 64) :=
      let candidate := (BitVec.ofNat width random.toNat &&& mask).toNat
      a + (if candidate ≥ size then candidate - size else candidate)
    [(first, destination random1), (first + 1, destination random2), (first + 2, destination random3)]

def breakPatternsFunc := breakPatterns

theorem breakPatterns_short (width a b : Nat) (h : b - a < 8) :
    breakPatterns width a b = [] := by simp [breakPatterns, h]

theorem breakPatterns_count (width a b : Nat) (h : 8 ≤ b - a) :
    (breakPatterns width a b).length = 3 := by simp [breakPatterns, Nat.not_lt.mpr h]

theorem breakPatternsFunc_same (width a b : Nat) :
    breakPatternsFunc width a b = breakPatterns width a b := rfl

end GoLean.Sort
