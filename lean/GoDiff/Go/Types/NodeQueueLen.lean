import GoDiff.Math.Bits.Tuple
import GoLean.Go.Types.NodeQueueLen

open GoLean.Go.Types.NodeQueueLen

def main : IO Unit := runTuple fun row => do
  let [live, capacity] := row | throw (IO.userError "expected queue length and capacity")
  return toString (len ⟨live.toNat, capacity.toNat⟩)
