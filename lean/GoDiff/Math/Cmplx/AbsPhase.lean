import GoDiff.Math.Bits.Tuple
import GoLean.Math.Cmplx.AbsPhase

private def observe (word : Option Nat) : String :=
  (word.map toString).getD "NaN"

def main : IO Unit := runTuple fun row => do
  let [hypotFused, atanFused, re, im] := row
    | throw (IO.userError "expected two scalar profiles and two binary64 words")
  let x := (BitVec.ofNat 64 re.toNat, BitVec.ofNat 64 im.toNat)
  let (radius, angle) := GoLean.Math.Cmplx.polar (hypotFused == 1) (atanFused == 1) x
  return s!"{observe radius} {observe angle}"
