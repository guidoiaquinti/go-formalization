import GoLean.Math.Big.DecimalRound

namespace GoLean.Math.Big.RoundShortest

open DecimalRound (Decimal digits atDigit round roundUp roundDown)

def decimalOfDyadic (m : Nat) (exp : Int) : Decimal :=
  if m == 0 then ⟨[], 0, 0⟩
  else
    let coefficient := m * 2 ^ exp.toNat * 5 ^ (-exp).toNat
    let full := (Nat.toDigits 10 coefficient).map Char.toNat
    let trimmed := (full.reverse.dropWhile (· == 48)).reverse
    ⟨trimmed, trimmed.length, Int.ofNat full.length + min 0 exp⟩

private def truncate (d lower upper : Decimal) (inclusive : Bool) :
    List Nat → Nat → Decimal
  | [], _ => d
  | m :: rest, i =>
    let l := atDigit lower (Int.ofNat i)
    let u := atDigit upper (Int.ofNat i)
    let down := l != m || (inclusive && i + 1 == lower.used)
    let up := m != u && (inclusive || m + 1 < u || i + 1 < upper.used ||
      (i ≥ upper.used && m < 57))
    if down && up then round d (Int.ofNat (i+1))
    else if down then roundDown d (Int.ofNat (i+1))
    else if up then roundUp d (Int.ofNat (i+1))
    else truncate d lower upper inclusive rest (i+1)

/-- Choose the shortest spelling within an explicitly supplied rounding interval. -/
def roundShortestBetween (d lower upper : Decimal) (inclusive : Bool) : Decimal :=
  truncate d lower upper inclusive (digits d) 0

/-- Go 1.27.0 math/big/ftoa.go:173–254. The normalized mantissa
    window contains precision plus one bits, so its low bit is one
    half unit in the last place. -/
def roundShortest (d : Decimal) (mantissa precision : Nat) (exp : Int) : Decimal :=
  if d.used == 0 then d
  else
    let bits := mantissa.log2 + 1
    let m := mantissa * 2 ^ (precision + 1 - bits) / 2 ^ (bits - (precision + 1))
    let step := exp - Int.ofNat (precision + 1)
    let lower := decimalOfDyadic (m - 1) step
    let upper := decimalOfDyadic (m + 1) step
    truncate d lower upper (m / 2 % 2 == 0) (digits d) 0

theorem roundShortest_empty (backing : List Nat) (m p : Nat) (exp old : Int) :
    roundShortest ⟨backing,0,old⟩ m p exp = ⟨backing,0,old⟩ := rfl

theorem roundShortest_one :
    (roundShortest (decimalOfDyadic 8 (-3)) 8 4 1).used = 1 := rfl

end GoLean.Math.Big.RoundShortest
