import GoDiff.Math.Bits.Tuple
import GoLean.Runtime.PrintFloat32

open GoLean.Runtime.PrintFloat32

def main : IO Unit := runTuple fun row => do
  let [carrier] := row | throw (IO.userError "expected one binary32 carrier")
  let bits ← wordInput 32 carrier
  return String.ofList ((printfloat32 bits).map Char.ofNat)
