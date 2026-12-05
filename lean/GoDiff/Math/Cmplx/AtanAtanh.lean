import GoDiff.Math.Bits.Tuple
import GoLean.Math.Cmplx.AtanAtanh

private def render (result : GoLean.Math.Cmplx.ComplexWords) : String :=
  s!"{(result.1.map toString).getD "NaN"} {(result.2.map toString).getD "NaN"}"

def main : IO Unit := runTuple fun row => do
  let [arm, fused, re, im] := row
    | throw (IO.userError "expected scalar profiles and two binary64 words")
  let x := BitVec.ofNat 64 re.toNat
  let y := BitVec.ofNat 64 im.toNat
  let atan := GoLean.Math.Cmplx.atan (arm == 1) (fused == 1) x y
  let atanh := GoLean.Math.Cmplx.atanh (arm == 1) (fused == 1) x y
  return s!"{render atan} | {render atanh}"
