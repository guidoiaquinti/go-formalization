import GoDiff.Math.Bits.Tuple
import GoLean.Go.Types.NodeQueueLess

open GoLean.Go.Types.NodeQueueLess

def main : IO Unit := runTuple fun row => do
  let [xc, xd, xo, yc, yd, yo] := row | throw (IO.userError "expected two queue keys")
  return toString (less ⟨xc == 1, xd.toNat, xo.toNat⟩ ⟨yc == 1, yd.toNat, yo.toNat⟩)
