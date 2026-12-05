import GoDiff.Math.Bits.Tuple
import GoLean.Go.Types.NamedStateHas

open GoLean.Go.Types.NamedStateHas

def main : IO Unit := runTuple fun row => do
  let [state, mask] := row | throw (IO.userError "expected state and mask")
  return toString (stateHas (← wordInput 32 state) (← wordInput 32 mask))
