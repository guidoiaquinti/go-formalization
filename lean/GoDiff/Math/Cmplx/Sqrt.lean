import GoDiff.Math.Bits.Tuple
import GoLean.Math.Cmplx.Sqrt

def main : IO Unit := runTuple fun row => do
  let [hypotFused, sqrtFused, re, im] := row | throw (IO.userError "expected scalar profile and two binary64 words")
  let result := GoLean.Math.Cmplx.sqrt (hypotFused == 1) (sqrtFused == 1) (BitVec.ofNat 64 re.toNat) (BitVec.ofNat 64 im.toNat)
  return s!"{(result.1.map toString).getD "NaN"} {(result.2.map toString).getD "NaN"}"
