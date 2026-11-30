import GoLean.Math.Big.FloatFormatter
import GoDiff.Math.Bits.Tuple

open GoLean.Math.Big.FloatFormatter
open GoLean.Math.Big.FloatState (State Magnitude)

def main : IO Unit := runTuple fun row => do
  let [kind,negative,value,scale,precision,mode,verb,width,requested,flags] := row
    | throw (IO.userError "expected float format state")
  let magnitude : Magnitude := if kind == 2 then .infinity else if kind == 1 then
    .finite value.toNat scale else .zero
  let x : State := ⟨magnitude,negative != 0,precision.toNat,mode.toNat,0⟩
  let has := fun i => flags.toNat / 2^i % 2 == 1
  let p := if requested < 0 then none else some requested.toNat
  return format x (Char.ofNat verb.toNat) width.toNat p ⟨has 0, has 1, has 2, has 3⟩
