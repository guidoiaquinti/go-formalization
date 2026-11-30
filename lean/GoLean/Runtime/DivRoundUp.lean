import Init.Data.BitVec.Basic
import Init.Data.Nat.Div.Lemmas

namespace GoLean.Runtime

/-- The Go numerator wraps at the native uintptr width before division.
    None denotes a divide-by-zero panic. -/
def divRoundUp (n a : BitVec width) : Option Nat :=
  if a.toNat = 0 then none
  else some (((n.toNat + a.toNat - 1) % (2 ^ width)) / a.toNat)

theorem divRoundUp_zero (n : BitVec width) : divRoundUp n (0 : BitVec width) = none := by
  simp [divRoundUp]

theorem divRoundUp_exact (n a : BitVec width) (positive : a.toNat ≠ 0)
    (fits : n.toNat + a.toNat - 1 < 2 ^ width) :
    divRoundUp n a = some ((n.toNat + a.toNat - 1) / a.toNat) := by
  simp [divRoundUp, positive, Nat.mod_eq_of_lt fits]

theorem divRoundUp_wrap (n : BitVec 64) (maxWord : n.toNat = 18446744073709551615) :
    divRoundUp n (2 : BitVec 64) = some 0 := by
  rw [divRoundUp, maxWord]
  decide

end GoLean.Runtime
