import Init.Data.BitVec.Lemmas

namespace GoLean.Encoding.Gob

/-- Go 1.27.0 encoding/gob/decoder.go:113–119. The logical shift
    discards the low flag bit before the conditional complement. -/
def gobToInt (x : BitVec 64) : Int :=
  let half := x >>> (1 : Nat)
  if x.getLsbD 0 then (~~~half).toInt else half.toInt

/-- The arithmetic interpretation agrees with the signed-word
    projection used by the existing WireIntegers model. -/
theorem gobToInt_spec (x : BitVec 64) :
    gobToInt x = if x.toNat % 2 = 0 then Int.ofNat (x.toNat / 2)
      else -Int.ofNat (x.toNat / 2) - 1 := by
  have shift : (x >>> (1 : Nat)).toNat = x.toNat / 2 := by
    simp [Nat.shiftRight_eq_div_pow]
  have bounded : x.toNat < 18446744073709551616 := x.isLt
  unfold gobToInt
  rw [← BitVec.testBit_toNat, Nat.testBit_zero]
  split
  · rw [BitVec.toInt_eq_toNat_cond, BitVec.toNat_not, shift]
    simp only [show (2 : Nat)^64 = 18446744073709551616 by decide, Int.ofNat_eq_natCast]
    split <;> split <;> simp_all only [decide_eq_true_eq] <;> omega
  · rw [BitVec.toInt_eq_toNat_cond, shift]
    simp only [show (2 : Nat)^64 = 18446744073709551616 by decide, Int.ofNat_eq_natCast]
    split <;> split <;> simp_all only [decide_eq_true_eq] <;> omega

end GoLean.Encoding.Gob
