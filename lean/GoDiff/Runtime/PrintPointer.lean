import GoDiff.Math.Bits.Tuple
import GoLean.Runtime.PrintPointer

open GoLean.Runtime.PrintPointer

def main : IO Unit := runTuple fun row => do
  let [word, width, address] := row | throw (IO.userError "incomplete pointer profile")
  return String.ofList (printpointer width (← wordInput word.toNat address))
