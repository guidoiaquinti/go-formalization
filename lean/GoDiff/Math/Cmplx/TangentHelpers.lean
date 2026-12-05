import GoDiff.Math.Bits.Tuple
import GoLean.Math.Cmplx.Tan

def main : IO Unit := runTuple fun row => do
  let [mode, fused, x, y] := row
    | throw (IO.userError "expected helper, arithmetic profile and input words")
  let result := if mode == 0 then GoLean.Math.Cmplx.reducePi (fused == 1) x.toNat
    else GoLean.Math.Cmplx.tanSeries (fused == 1)
      (GoLean.Math.Cmplx.doubleWord x.toNat) (GoLean.Math.Cmplx.doubleWord y.toNat)
  return toString result
