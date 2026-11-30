import Init

namespace GoLean.Math.Big.LehmerSimulate

structure Coefficients where
  u0 : Nat
  u1 : Nat
  v0 : Nat
  v1 : Nat
  even : Bool
deriving Repr, DecidableEq

private def advance : Nat → Nat → Nat → Coefficients → Nat → Nat → Coefficients
  | 0, _, _, current, _, _ => current
  | fuel + 1, a, b, current, u2, v2 =>
    if b >= v2 && a - b >= current.v1 + v2 then
      let q := a / b
      let next := ⟨current.u1, u2, current.v1, v2, !current.even⟩
      advance fuel b (a % b) next (current.u1 + q * u2) (current.v1 + q * v2)
    else current

/-- Use the highest normalized word of each operand at the same bit position. -/
def simulate (wordBits a b : Nat) : Coefficients :=
  let shift := a.log2 + 1 - wordBits
  advance (2 * wordBits + 3) (a >>> shift) (b >>> shift) ⟨0, 1, 0, 0, false⟩ 0 1

theorem simulate_singleStep : simulate 8 513 257 = ⟨1, 0, 0, 1, true⟩ := by decide

theorem simulate_disjointLeadingWords :
    simulate 8 16777216 257 = ⟨0, 1, 0, 0, false⟩ := by decide

end GoLean.Math.Big.LehmerSimulate
