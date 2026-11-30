import GoLean.Math.Big.LehmerSimulate
import GoDiff.Math.Bits.Tuple

open GoLean.Math.Big.LehmerSimulate

def main : IO Unit := runTuple fun row => do
  let [width, a, b] := row
    | throw (IO.userError "expected word width and two ordered naturals")
  let r := simulate width.toNat a.toNat b.toNat
  return s!"{r.u0}|{r.u1}|{r.v0}|{r.v1}|{r.even}"
