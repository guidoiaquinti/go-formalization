import GoDiff.Math.Bits.Tuple
import GoLean.Go.Types.AssignOp

open GoLean.Go.Types.AssignOp

def main : IO Unit := runTuple fun row => do
  let [op] := row | throw (IO.userError "incomplete assignment token profile")
  return toString (assignOp op)
