import GoDiff.Math.Bits.Tuple
import GoLean.Math.Cmplx.RectExp
import GoLean.Math.Cmplx.SinCos

private def render (result : GoLean.Math.Cmplx.ComplexWords) : String :=
  s!"{(result.1.map toString).getD "NaN"} {(result.2.map toString).getD "NaN"}"

def main : IO Unit := runTuple fun row => do
  let [arm, expFused, trigFused, re, im] := row
    | throw (IO.userError "expected scalar profiles and two binary64 words")
  let x := BitVec.ofNat 64 re.toNat
  let y := BitVec.ofNat 64 im.toNat
  let rect := GoLean.Math.Cmplx.rect (arm == 1) (trigFused == 1) x y
  let exp := GoLean.Math.Cmplx.exp (arm == 1) (expFused == 1) (trigFused == 1) x y
  let sin := GoLean.Math.Cmplx.sin (arm == 1) (expFused == 1) (trigFused == 1) x y
  let cos := GoLean.Math.Cmplx.cos (arm == 1) (expFused == 1) (trigFused == 1) x y
  return s!"{render rect} | {render exp} | {render sin} | {render cos}"
