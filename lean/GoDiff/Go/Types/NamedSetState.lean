import GoDiff.Math.Bits.Tuple
import GoLean.Go.Types.NamedSetState

open GoLean.Go.Types.NamedSetState

def main : IO Unit := runTuple fun row => do
  let [state, mask] := row | throw (IO.userError "expected state and mask")
  return toString ((setState (← wordInput 32 state) (← wordInput 32 mask)).toNat)
