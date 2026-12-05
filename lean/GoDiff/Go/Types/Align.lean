import GoDiff.Math.Bits.Tuple
import GoLean.Go.Types.Align

open GoLean.Go.Types.Align

def main : IO Unit := runTuple fun row => do
  let [x, a] := row | throw (IO.userError "incomplete signed alignment profile")
  return match align (BitVec.ofInt 64 x) (BitVec.ofInt 64 a) with
  | none => "assertion panic"
  | some rounded => toString rounded
