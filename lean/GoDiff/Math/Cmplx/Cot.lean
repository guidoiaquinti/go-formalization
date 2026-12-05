import GoDiff.Math.Bits.Tuple
import GoLean.Math.Cmplx.Tan

def main : IO Unit := runTuple fun row => do
  let [arm, expFused, trigFused, re, im] := row
    | throw (IO.userError "expected scalar profiles and two binary64 words")
  let (r, i) := GoLean.Math.Cmplx.cot (arm == 1) (expFused == 1) (trigFused == 1)
    (BitVec.ofNat 64 re.toNat) (BitVec.ofNat 64 im.toNat)
  return s!"{(r.map toString).getD "NaN"} {(i.map toString).getD "NaN"}"
