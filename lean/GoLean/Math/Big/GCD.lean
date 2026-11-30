import Init

namespace GoLean.Math.Big.GCD

structure Result where
  gcd : Nat
  x : Int
  y : Int
deriving Repr, DecidableEq

private def extended : Nat → Nat → Nat → Int → Int → Int → Int → Result
  | 0, a, _, x, _, y, _ => ⟨a, x, y⟩
  | fuel + 1, a, b, x, xb, y, yb =>
    if b == 0 then ⟨a, x, y⟩
    else
      let q := Int.ofNat (a / b)
      extended fuel b (a % b) xb (x - q * xb) yb (y - q * yb)

def lehmerGCD (a b : Int) : Result :=
  let result := extended (2 * (min a.natAbs b.natAbs).log2 + 4) a.natAbs b.natAbs 1 0 0 1
  ⟨result.gcd, if a < 0 then -result.x else result.x,
    if b < 0 then -result.y else result.y⟩

def gcd (a b : Int) : Result :=
  if a == 0 && b == 0 then ⟨0, 0, 0⟩ else lehmerGCD a b

theorem gcd_zeros : gcd 0 0 = ⟨0, 0, 0⟩ := rfl

theorem gcd_signed : gcd (-30) 21 = ⟨3, 2, 3⟩ := by decide

theorem lehmerGCD_swap : lehmerGCD 21 30 = ⟨3, 3, -2⟩ := by decide

end GoLean.Math.Big.GCD
