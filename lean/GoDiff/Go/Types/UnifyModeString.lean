import GoDiff.Math.Bits.Tuple
import GoLean.Go.Types.UnifyModeString

def main : IO Unit := runTuple fun row => do
  let [mode] := row | throw (IO.userError "expected one unsigned mode")
  if mode < 0 then throw (IO.userError "mode must be unsigned")
  return GoLean.Go.Types.UnifyModeString.render mode.toNat
