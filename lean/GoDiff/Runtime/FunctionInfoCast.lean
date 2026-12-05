import GoDiff.Math.Bits.Tuple
import GoLean.Runtime.FunctionInfoCast

open GoLean.Runtime.FunctionInfoCast

def main : IO Unit := runTuple fun row => do
  let [address, hasModule] := row
    | throw (IO.userError "incomplete function cast profile")
  let pointer := if address == 0 then none else some address.toNat
  return toString ((asFunc pointer (hasModule == 1)).getD 0)
