import GoLean.Math.Big.RatIEEE
import GoDiff.Math.Bits.Tuple

open GoLean.Math.Big.RatIEEE

private def wire (v : Nat × Bool) : String := s!"{v.1}:{v.2}"

def main : IO Unit := runTuple fun row => do
  let [n,d,raw] := row | throw (IO.userError "expected rational and binary64 encoding")
  let common := n.natAbs.gcd d.toNat
  let x : Ratio := ⟨n / Int.ofNat common, d.toNat / common⟩
  let word ← wordInput 64 raw
  let (ok, after) := ratSetFloat64 x word
  return String.intercalate "|" [
    wire (ratFloat32 x), wire (ratFloat64 x),
    wire (quotToFloat32 x.numerator.natAbs x.denominator),
    wire (quotToFloat64 x.numerator.natAbs x.denominator),
    s!"{ok}:{after.numerator}/{after.denominator}"]
