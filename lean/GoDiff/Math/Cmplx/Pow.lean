import GoDiff.Math.Bits.Tuple
import GoLean.Math.Cmplx.Pow

def main : IO Unit := runTuple fun row => do
  let [arm, expFused, trigFused, xr, xi, yr, yi] := row
    | throw (IO.userError "expected scalar profiles and four binary64 words")
  let word := fun x : Int => BitVec.ofNat 64 x.toNat
  match GoLean.Math.Cmplx.pow (arm == 1) (expFused == 1) (trigFused == 1)
      (word xr, word xi) (word yr, word yi) with
  | .error message => return "panic: " ++ message
  | .ok (r, i) => return s!"{(r.map toString).getD "NaN"} {(i.map toString).getD "NaN"}"
