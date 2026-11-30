import Lean

namespace GoLean.Math.Big.DecimalConvert

structure Decimal where
  digits : List Nat
  exponent : Int
  deriving DecidableEq

private def trimRight (digits : List Nat) : List Nat :=
  (digits.reverse.dropWhile (· == 0)).reverse

private def divideDigits (divisor : Nat) : List Nat → Nat → List Nat × Nat
  | [], residue => ([], residue)
  | d :: rest, residue =>
    let column := 10 * residue + d
    let (out, finalResidue) := divideDigits divisor rest (column % divisor)
    (column / divisor :: out, finalResidue)

private def extend (divisor : Nat) : Nat → Nat → List Nat
  | 0, _ => []
  | fuel + 1, residue =>
    if residue == 0 then []
    else
      let column := 10 * residue
      column / divisor :: extend divisor fuel (column % divisor)

-- Go 1.27.0 math/big/decimal.go:104–158.
-- The logical long division reads the visible digits, then brings down zero
-- digits until the residue vanishes. A power-of-two denominator needs at most
-- one further zero per shift bit. The model abstracts storage reuse.
def rsh (x : Decimal) (shift : Nat) : Decimal :=
  if x.digits.all (· == 0) then ⟨[], x.exponent⟩
  else
    let divisor := 2 ^ shift
    let (body, residue) := divideDigits divisor x.digits 0
    let quotient := body ++ extend divisor shift residue
    let visible := quotient.dropWhile (· == 0)
    let leading := quotient.length - visible.length
    ⟨trimRight visible, x.exponent - Int.ofNat leading⟩

private def cancelTwos : Nat → Nat → Nat × Nat
  | 0, value => (value, 0)
  | remaining + 1, value =>
    if value % 2 == 0 then cancelTwos remaining (value / 2)
    else (value, remaining + 1)

private def integerDigits (value : Nat) : Decimal :=
  let chars := Nat.toDigits 10 value
  let d := chars.map (fun c => c.toNat - 48)
  ⟨trimRight d, Int.ofNat d.length⟩

-- Go 1.27.0 math/big/decimal.go:55–101.
-- Cancel binary trailing zeros, expand positive shifts before conversion,
-- then divide in bounded decimal chunks at the native maxShift.
def init (width magnitude : Nat) (shift : Int) : Decimal :=
  if magnitude == 0 then ⟨[], 0⟩
  else if shift ≥ 0 then integerDigits (magnitude * 2 ^ shift.toNat)
  else
    let (reduced, remaining) := cancelTwos shift.natAbs magnitude
    let chunk := width - 4
    let first := integerDigits reduced
    let passes := (remaining - 1) / chunk
    let afterFull := (List.replicate passes chunk).foldl rsh first
    if remaining == 0 then afterFull else rsh afterFull (remaining - passes * chunk)

theorem rshEmpty (e : Int) (shift : Nat) :
    rsh ⟨[], e⟩ shift = ⟨[], e⟩ := rfl

theorem rshOneEighth : rsh ⟨[1], 1⟩ 3 = ⟨[1, 2, 5], 0⟩ := by decide

theorem initZero (width : Nat) (shift : Int) : init width 0 shift = ⟨[], 0⟩ := rfl

theorem initCancelsTrailingBits : init 64 48 (-6) = ⟨[7, 5], 0⟩ := by decide

end GoLean.Math.Big.DecimalConvert
