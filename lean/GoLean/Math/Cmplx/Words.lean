import GoLean.Math.Cbrt

namespace GoLean.Math.Cmplx

private def infinity : Nat := 0x7ff0000000000000

/-- Extend the scalar finite product to IEEE special values and signed zero.
    A missing component denotes a NaN, compared by classification. -/
def multiplyWordsIEEE (a b : Nat) : Option Nat :=
  let x := a % 2^63
  let y := b % 2^63
  let sign := if decide (a ≥ 2^63) == decide (b ≥ 2^63) then 0 else 2^63
  if x > infinity ∨ y > infinity then none
  else if x = infinity ∨ y = infinity then
    if x = 0 ∨ y = 0 then none else some (sign + infinity)
  else if x = 0 ∨ y = 0 then some sign
  else some (GoLean.Math.multiplyWords a b)

/-- IEEE division with NaN observed by classification. -/
def divideWordsIEEE (a b : Nat) : Option Nat :=
  let x := a % 2^63
  let y := b % 2^63
  let sign := if decide (a ≥ 2^63) == decide (b ≥ 2^63) then 0 else 2^63
  if x > infinity ∨ y > infinity then none
  else if (x = infinity ∧ y = infinity) ∨ (x = 0 ∧ y = 0) then none
  else if x = infinity ∨ y = 0 then some (sign + infinity)
  else if x = 0 ∨ y = infinity then some sign
  else some (GoLean.Math.divideWords a b)

abbrev ComplexWords := Option Nat × Option Nat

end GoLean.Math.Cmplx
