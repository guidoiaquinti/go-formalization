import GoDiff.Math.Bits.Tuple
import GoLean.Runtime.FunctionInfoValid

open GoLean.Runtime.FunctionInfoValid

def main : IO Unit := runTuple fun row => do
  let [hasFunction, hasModule] := row
    | throw (IO.userError "incomplete function info profile")
  return toString (valid (hasFunction == 1) (hasModule == 1))
