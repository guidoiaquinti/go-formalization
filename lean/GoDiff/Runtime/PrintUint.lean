import GoDiff.Math.Bits.Tuple
import GoLean.Runtime.PrintUint

open GoLean.Runtime.PrintUint

def main : IO Unit := runTuple fun row => do
  let [value] := row | throw (IO.userError "expected one unsigned integer")
  return printuint value.toNat
