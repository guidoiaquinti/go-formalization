import GoDiff.Math.Bits.Tuple
import GoLean.Runtime.PrintInt

open GoLean.Runtime.PrintInt

def main : IO Unit := runTuple fun row => do
  let [value] := row | throw (IO.userError "expected one signed integer")
  return printint value
