import Init

namespace GoLean.Math.Big.Mod2

-- The normalized value of Go's word copy followed by the partial-word mask.
def trunc (x width : Nat) : Nat :=
  x % 2 ^ width

-- Go reduces the operands before selecting the subtraction direction.
-- The complement and increment in the negative branch add the modulus.
private def subMod2NDisjoint (x y width : Nat) : Nat :=
  let left := trunc x width
  let right := trunc y width
  if right ≤ left then left - right else 2 ^ width - (right - left)

-- When all three slices share backing, the first truncation can shorten
-- its own view while leaving the other view with a zero top word.
private def subMod2NShared (x width wordBits : Nat) : Nat :=
  let words := (width + wordBits - 1) / wordBits
  let result := trunc x width
  if width % wordBits != 0 &&
      x ≥ 2 ^ width && x < 2 ^ (words * wordBits) &&
      result < 2 ^ ((words - 1) * wordBits) then
    2 ^ width
  else
    0

def subMod2N (x y width wordBits : Nat) (allShared : Bool) : Nat :=
  if allShared then subMod2NShared x width wordBits else subMod2NDisjoint x y width

theorem subMod2NShared_one : subMod2N 2 2 1 64 true = 2 := rfl

theorem subMod2NShared_fullWord : subMod2N x x (wordBits * n) wordBits true = 0 := by
  simp [subMod2N, subMod2NShared, Nat.mul_mod_right]

theorem trunc_lt (x width : Nat) : trunc x width < 2 ^ width :=
  Nat.mod_lt _ (Nat.two_pow_pos width)

theorem subMod2N_lt (x y width wordBits : Nat) :
    subMod2N x y width wordBits false < 2 ^ width := by
  have hx := trunc_lt x width
  have hy := trunc_lt y width
  simp only [subMod2N, Bool.false_eq_true, ite_false, subMod2NDisjoint]
  split <;> omega

end GoLean.Math.Big.Mod2
