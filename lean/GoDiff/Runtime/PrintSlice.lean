import GoDiff.Math.Bits.Tuple
import GoLean.Runtime.PrintSlice

open GoLean.Runtime.PrintSlice

def main : IO Unit := runTuple fun row => do
  let [word, width, length, capacity, address] := row
    | throw (IO.userError "incomplete slice profile")
  return printslice length.toNat capacity.toNat width (← wordInput word.toNat address)
