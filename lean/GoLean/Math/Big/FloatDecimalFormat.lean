import GoLean.Math.Big.DecimalRound

namespace GoLean.Math.Big.FloatDecimalFormat

open GoLean.Math.Big.DecimalRound (Decimal digits atDigit)

private def ascii (s : String) : List Nat := s.toUTF8.data.toList.map UInt8.toNat

-- Go 1.27.0 math/big/ftoa.go:250–291.
def fmtE (prefixBytes : List Nat) (marker : Nat) (prec : Int) (d : Decimal) : List Nat :=
  let fractional :=
    if prec ≤ 0 then []
    else 46 :: (List.range prec.toNat).map (fun i => atDigit d (Int.ofNat i + 1))
  let exponent := if d.used == 0 then 0 else d.exponent - 1
  let sign := if exponent < 0 then 45 else 43
  let expDigits := ascii (toString exponent.natAbs)
  prefixBytes ++ [atDigit d 0] ++ fractional ++ [marker, sign] ++
    (if exponent.natAbs < 10 then 48 :: expDigits else expDigits)

-- Go 1.27.0 math/big/ftoa.go:294–316.
def fmtF (prefixBytes : List Nat) (prec : Int) (d : Decimal) : List Nat :=
  let integer :=
    if d.exponent ≤ 0 then [48]
    else (List.range d.exponent.toNat).map (fun i => atDigit d (Int.ofNat i))
  let fractional :=
    if prec ≤ 0 then []
    else 46 :: (List.range prec.toNat).map (fun i => atDigit d (d.exponent + Int.ofNat i))
  prefixBytes ++ integer ++ fractional

theorem fmtEZero (prefixBytes : List Nat) :
    fmtE prefixBytes 69 2 ⟨[], 0, -25⟩ = prefixBytes ++ [48,46,48,48,69,43,48,48] := by
  have suffix : fmtE [] 69 2 ⟨[], 0, -25⟩ = [48,46,48,48,69,43,48,48] := by decide
  simpa [fmtE, List.append_assoc] using congrArg (prefixBytes ++ ·) suffix

theorem fmtFBelowPoint (prefixBytes : List Nat) :
    fmtF prefixBytes 4 ⟨[49,53], 2, -1⟩ = prefixBytes ++ [48,46,48,49,53,48] := by
  have suffix : fmtF [] 4 ⟨[49,53], 2, -1⟩ = [48,46,48,49,53,48] := by decide
  simpa [fmtF, List.append_assoc] using congrArg (prefixBytes ++ ·) suffix

end GoLean.Math.Big.FloatDecimalFormat
