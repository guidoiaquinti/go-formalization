import GoDiff.Math.Bits.Tuple
import GoLean.Math.Cmplx.Logarithms

private def render (result : GoLean.Math.Cmplx.ComplexWords) : String :=
  s!"{(result.1.map toString).getD "NaN"} {(result.2.map toString).getD "NaN"}"

def main : IO Unit := runTuple fun row => do
  let [arm, fused, re, im] := row
    | throw (IO.userError "expected scalar profiles and two binary64 words")
  let x := (BitVec.ofNat 64 re.toNat, BitVec.ofNat 64 im.toNat)
  let natural := GoLean.Math.Cmplx.log (arm == 1) (fused == 1) x
  let decimal := GoLean.Math.Cmplx.log10 (arm == 1) (fused == 1) x
  return s!"{render natural} | {render decimal}"
