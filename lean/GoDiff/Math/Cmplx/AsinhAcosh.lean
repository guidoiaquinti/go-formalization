import GoDiff.Math.Bits.Tuple
import GoLean.Math.Cmplx.AsinAcos

private def render (result : GoLean.Math.Cmplx.ComplexWords) : String :=
  s!"{(result.1.map toString).getD "NaN"} {(result.2.map toString).getD "NaN"}"

def main : IO Unit := runTuple fun row => do
  let [arm, fused, re, im] := row
    | throw (IO.userError "expected scalar profiles and two binary64 words")
  let x := BitVec.ofNat 64 re.toNat
  let y := BitVec.ofNat 64 im.toNat
  let asinh := GoLean.Math.Cmplx.asinh (arm == 1) (fused == 1) x y
  let acosh := GoLean.Math.Cmplx.acosh (arm == 1) (fused == 1) x y
  return s!"{render asinh} | {render acosh}"
