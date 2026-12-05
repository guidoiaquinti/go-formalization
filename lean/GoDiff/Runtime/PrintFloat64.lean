import GoDiff.Math.Bits.Tuple
import GoLean.Runtime.PrintFloat64

open GoLean.Runtime.PrintFloat64

def main : IO Unit := runTuple fun row => do
  let [carrier] := row | throw (IO.userError "expected one binary64 carrier")
  let bits ← wordInput 64 carrier
  return String.ofList ((printfloat64 bits).map Char.ofNat)
