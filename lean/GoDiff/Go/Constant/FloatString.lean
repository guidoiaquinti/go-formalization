import GoLean.Go.Constant.FloatString
import GoDiff.Math.Bits.Tuple

open GoLean.Go.Constant
open GoLean.Math.Big.FloatState (State)

def main : IO Unit := runTuple fun row => do
  let [profile, tag, n, d, exp, precision] := row |
    throw (IO.userError "expected profile, tag, numerator, denominator, exponent and precision")
  let arm64 := profile == 2
  let fused := profile == 1
  if tag == 0 then return ratString arm64 fused ⟨n, d.toNat⟩
  let magnitude := if tag == 1 then .finite n.natAbs exp
    else if tag == 2 then .zero else .infinity
  let state : State := ⟨magnitude, n < 0, precision.toNat, 0, 0⟩
  return floatString arm64 fused state
