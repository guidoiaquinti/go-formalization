import Init.Data.BitVec.Lemmas

namespace GoLean.Runtime.FloatBits

/-- IEEE 754 binary64 storage, including every NaN encoding. -/
structure Binary64 where
  storage : BitVec 64

/-- Runtime float.go:52 and :58 reinterpret storage without arithmetic. -/
def float64bits (f : Binary64) : BitVec 64 := f.storage

def float64frombits (bits : BitVec 64) : Binary64 := ⟨bits⟩

private def sign : BitVec 64 := 1 <<< 63

/-- Runtime float.go:39 clears only the sign bit. -/
def abs (x : Binary64) : Binary64 :=
  float64frombits (float64bits x &&& ~~~sign)

/-- Runtime float.go:46 copies the sign bit and retains the magnitude storage. -/
def copysign (x y : Binary64) : Binary64 :=
  float64frombits ((float64bits x &&& ~~~sign) ||| (float64bits y &&& sign))

theorem float64bits_reinterpret (b : BitVec 64) :
    float64bits ⟨b⟩ = b := rfl

theorem float64frombits_reinterpret (b : BitVec 64) :
    (float64frombits b).storage = b := rfl

private theorem sign_bit (i : Nat) : sign.getLsbD i = decide (63 = i) := by
  change (BitVec.twoPow 64 63).getLsbD i = _
  simp

theorem abs_sign (b : BitVec 64) : (abs ⟨b⟩).storage.msb = false := by
  rw [BitVec.msb_eq_getLsbD_last]
  change (b &&& ~~~sign).getLsbD 63 = false
  simp only [BitVec.getLsbD_and, BitVec.getLsbD_not, sign_bit]
  simp

theorem abs_magnitude (b : BitVec 64) :
    ((abs ⟨b⟩).storage.truncate 63) = b.truncate 63 := by
  apply BitVec.eq_of_getLsbD_eq
  intro i hi
  change ((b &&& ~~~sign).truncate 63).getLsbD i = (b.truncate 63).getLsbD i
  simp only [BitVec.truncate_eq_setWidth, BitVec.getLsbD_setWidth, BitVec.getLsbD_and,
    BitVec.getLsbD_not, sign_bit]
  simp [hi, show i < 64 by omega, show 63 ≠ i by omega]

theorem copysign_sign (x y : BitVec 64) : (copysign ⟨x⟩ ⟨y⟩).storage.msb = y.msb := by
  rw [BitVec.msb_eq_getLsbD_last, BitVec.msb_eq_getLsbD_last]
  change ((x &&& ~~~sign) ||| (y &&& sign)).getLsbD 63 = y.getLsbD 63
  simp only [BitVec.getLsbD_or, BitVec.getLsbD_and, BitVec.getLsbD_not, sign_bit]
  simp

theorem copysign_magnitude (x y : BitVec 64) :
    (copysign ⟨x⟩ ⟨y⟩).storage.truncate 63 = x.truncate 63 := by
  apply BitVec.eq_of_getLsbD_eq
  intro i hi
  change (((x &&& ~~~sign) ||| (y &&& sign)).truncate 63).getLsbD i = (x.truncate 63).getLsbD i
  simp only [BitVec.truncate_eq_setWidth, BitVec.getLsbD_setWidth, BitVec.getLsbD_or,
    BitVec.getLsbD_and, BitVec.getLsbD_not, sign_bit]
  simp [hi, show i < 64 by omega, show 63 ≠ i by omega]

end GoLean.Runtime.FloatBits
