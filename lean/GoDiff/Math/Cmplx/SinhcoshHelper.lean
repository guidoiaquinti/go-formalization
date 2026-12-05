import GoDiff.Math.Bits.Tuple
import GoLean.Math.Cmplx.SinCos

def main : IO Unit := runTuple fun row => do
  let [arm, expFused, trigFused, word] := row
    | throw (IO.userError "expected scalar profiles and one binary64 word")
  let x := BitVec.ofNat 64 word.toNat
  return match GoLean.Math.Cmplx.sinhcoshWords (arm == 1) (expFused == 1) (trigFused == 1) x with
  | none => "NaN NaN"
  | some (s, c) => s!"{s} {c}"
