import GoDiff.Math.Bits.Tuple
import GoLean.Math.Cmplx.SinhCosh

private def render (result : GoLean.Math.Cmplx.ComplexWords) : String :=
  s!"{(result.1.map toString).getD "NaN"} {(result.2.map toString).getD "NaN"}"

def main : IO Unit := runTuple fun row => do
  let [arm, expFused, trigFused, re, im] := row
    | throw (IO.userError "expected scalar profiles and two binary64 words")
  let x := BitVec.ofNat 64 re.toNat
  let y := BitVec.ofNat 64 im.toNat
  let sinh := GoLean.Math.Cmplx.sinh (arm == 1) (expFused == 1) (trigFused == 1) x y
  let cosh := GoLean.Math.Cmplx.cosh (arm == 1) (expFused == 1) (trigFused == 1) x y
  return s!"{render sinh} | {render cosh}"
