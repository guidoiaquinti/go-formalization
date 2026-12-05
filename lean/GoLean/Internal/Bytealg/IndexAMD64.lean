import Init.Data.BitVec.Lemmas

namespace GoLean.Internal.Bytealg

/-- Go 1.27.0 src/internal/bytealg/index_amd64.go:23–26. The addition
    wraps at native word width before signed division truncates toward zero. -/
def amd64Cutover (processed : BitVec 64) : Int :=
  ((processed + 16).toInt).tdiv 8

/-- The int64 sum can only overflow at the positive end. Correct
    it by one full word, then divide the magnitude and restore the sign.
    This states the arithmetic without bit-vector addition or tdiv. -/
theorem amd64Cutover_spec (processed : BitVec 64) :
    let n := processed.toInt
    let adjusted := if n ≤ 9223372036854775791 then n + 16 else n + 16 - 18446744073709551616
    amd64Cutover processed = if adjusted < 0 then -((-adjusted) / 8) else adjusted / 8 := by
  let n := processed.toInt
  let adjusted := if n ≤ 9223372036854775791 then n + 16 else n + 16 - 18446744073709551616
  have lower : -18446744073709551616 ≤ 2 * n := BitVec.le_two_mul_toInt
  have upper : n < 9223372036854775808 := BitVec.toInt_lt
  have sum : (processed + 16#64).toInt = adjusted := by
    rw [BitVec.toInt_add]
    change (n + 16).bmod 18446744073709551616 = adjusted
    by_cases fits : n ≤ 9223372036854775791
    · simp only [adjusted, fits, ite_true]
      exact Int.bmod_eq_of_le (by omega) (by omega)
    · simp only [adjusted, fits, ite_false]
      calc
        (n + 16).bmod 18446744073709551616 =
            (n + 16 - 18446744073709551616).bmod 18446744073709551616 := by
              simpa [Int.sub_eq_add_neg] using
                (Int.add_neg_bmod_self (n + 16) 18446744073709551616).symm
        _ = n + 16 - 18446744073709551616 :=
          Int.bmod_eq_of_le (by omega) (by omega)
  change amd64Cutover processed =
    if adjusted < 0 then -((-adjusted) / 8) else adjusted / 8
  change ((processed + 16#64).toInt).tdiv 8 = _
  rw [sum]
  by_cases negative : adjusted < 0
  · rw [ite_eq_left negative, ← Int.tdiv_eq_ediv_of_nonneg (by omega : 0 ≤ -adjusted),
      Int.neg_tdiv, Int.neg_neg]
  · rw [ite_eq_right negative, Int.tdiv_eq_ediv_of_nonneg (by omega : 0 ≤ adjusted)]

/-- Go 1.27.0 src/internal/bytealg/index_amd64.go:11–17.
    The initialized MaxLen overwrites that variable's old value. -/
def amd64IndexInit (hasAVX2 : Bool) : Nat :=
  if hasAVX2 then 63 else 31

theorem amd64Cutover_initial : amd64Cutover 0 = 2 := rfl

theorem amd64Cutover_truncation :
    amd64Cutover (BitVec.ofInt 64 (-17)) = 0 := rfl

theorem amd64Cutover_overflow :
    amd64Cutover 0x7fffffffffffffff = -1152921504606846974 := rfl

theorem amd64IndexInit_avx2 : amd64IndexInit true = 63 := rfl

theorem amd64IndexInit_base : amd64IndexInit false = 31 := rfl

end GoLean.Internal.Bytealg
