import GoDiff.Math.Bits.Tuple
import GoLean.Runtime.PrintHex

open GoLean.Runtime.PrintHex

def main : IO Unit := runTuple fun row => do
  let [width, value] := row | throw (IO.userError "expected width and value")
  let unsigned ← wordInput 64 value
  return String.ofList (printhex width unsigned.toNat)
