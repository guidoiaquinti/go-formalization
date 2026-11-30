import GoLean.Math.Big.WordExponent

namespace GoLean.Math.Big.ModSqrtShort

open WordExponent (powMod)

def sqrt3Mod4 (x : Int) (p : Nat) : Nat :=
  powMod (x % Int.ofNat p).toNat ((p + 1) / 4) p

def sqrt5Mod8 (x : Int) (p : Nat) : Nat :=
  let modulus := Int.ofNat p
  let twice := 2 * x
  let alpha := Int.ofNat (powMod (twice % modulus).toNat (p / 8) p)
  let beta := (twice * alpha ^ 2) % modulus
  (x * alpha * (beta - 1) % modulus).toNat

theorem sqrt3Mod4_negative : sqrt3Mod4 (-2) 11 = 3 := by decide

theorem sqrt5Mod8_small : sqrt5Mod8 4 5 = 3 := by decide

theorem sqrt5Mod8_larger : sqrt5Mod8 9 13 = 3 := by decide

end GoLean.Math.Big.ModSqrtShort
