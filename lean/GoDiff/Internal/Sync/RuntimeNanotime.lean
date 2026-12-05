import GoDiff.Math.Bits.Tuple
import GoLean.Internal.Sync.RuntimeNanotime

def main : IO Unit := runTuple fun row => do
  let [reading] := row | throw (IO.userError "expected a signed clock reading")
  return toString (GoLean.Internal.Sync.runtimeNanotime reading)
