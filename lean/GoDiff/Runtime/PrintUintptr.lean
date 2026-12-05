import GoDiff.Math.Bits.Tuple
import GoLean.Runtime.PrintUintptr

open GoLean.Runtime.PrintUintptr

def main : IO Unit := runTuple fun row => do
  let [wordBits, width, value] := row | throw (IO.userError "expected native word size, width, and value")
  let unsigned ← wordInput wordBits.toNat value
  return String.ofList (printuintptr width unsigned.toNat)
