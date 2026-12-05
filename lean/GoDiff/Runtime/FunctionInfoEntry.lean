import GoDiff.Math.Bits.Tuple
import GoLean.Runtime.FunctionInfoEntry

open GoLean.Runtime.FunctionInfoEntry

def main : IO Unit := runTuple fun row => do
  let [width, base, offset] := row
    | throw (IO.userError "incomplete entry address profile")
  return toString (entry width.toNat base.toNat offset.toNat)
