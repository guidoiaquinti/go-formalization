import GoDiff.Math.Bits.Tuple
import GoLean.Math.Cmplx.Tan

private def render (result : GoLean.Math.Cmplx.ComplexWords) : String :=
  s!"{(result.1.map toString).getD "NaN"} {(result.2.map toString).getD "NaN"}"

def main : IO Unit := runTuple fun row => do
  let [arm, expFused, trigFused, re, im] := row
    | throw (IO.userError "expected scalar profiles and two binary64 words")
  let x := BitVec.ofNat 64 re.toNat
  let y := BitVec.ofNat 64 im.toNat
  let tan := GoLean.Math.Cmplx.tan (arm == 1) (expFused == 1) (trigFused == 1) x y
  let tanh := GoLean.Math.Cmplx.tanh (arm == 1) (expFused == 1) (trigFused == 1) x y
  return s!"{render tan} | {render tanh}"
