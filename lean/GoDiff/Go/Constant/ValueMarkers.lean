import GoLean.Go.Constant.ValueMarkers
import GoDiff.Math.Bits.Tuple

open GoLean.Go.Constant

def main : IO Unit := runTuple fun row => do
  let x :: y :: b :: nilTag :: raw := row | throw (IO.userError "expected marker state")
  let bytes := raw.map Int.toNat
  let stringState := if nilTag == 0 then some bytes else none
  let den := y.natAbs + 1
  let divisor := x.natAbs.gcd den
  let (n, d) := ratValueMarker (x / Int.ofNat divisor, den / divisor)
  let (mant, prec) := floatValueMarker (y, 79)
  let (re, im) := complexValueMarker (x, y)
  let str := (stringValueMarker stringState).map (String.intercalate "," ∘ List.map toString)
  let () := unknownValueMarker ()
  return s!"unit|{boolValueMarker (b != 0)}|{str.getD "nil"}|{int64ValueMarker x}|{n}:{d}|{intValueMarker (x * 2^64)}|{mant}:{prec}|{re}:{im}"
