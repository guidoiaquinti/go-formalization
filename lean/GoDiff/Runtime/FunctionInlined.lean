import GoDiff.Math.Bits.Tuple
import GoLean.Runtime.FunctionInlined

open GoLean.Runtime.FunctionInlined

def main : IO Unit := runTuple fun row => do
  let [offset] := row
    | throw (IO.userError "incomplete entry offset profile")
  return toString (isInlined (← wordInput 32 offset))
