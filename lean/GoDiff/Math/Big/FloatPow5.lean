import GoLean.Math.Big.FloatPow5
import GoLean.Math.Big.FloatBinaryFormat
import GoDiff.Math.Bits.Tuple

open GoLean.Math.Big.FloatPow5
open GoLean.Math.Big.FloatState (State)
open GoLean.Math.Big.FloatBinaryFormat (fmtB)

def main : IO Unit := runTuple fun row => do
  let [n,prec,mode,prior] := row | throw (IO.userError "expected Float power fixture")
  let z : State := ⟨if prior < 2 then .zero else .infinity,prior % 2 == 1,prec.toNat,mode.toNat,0⟩
  let result := pow5 z n.toNat
  return s!"{fmtB result}:{result.precision}:{result.mode}:{result.accuracy}"
