import GoDiff.Math.Bits.Tuple
import GoLean.Go.Types.CmpPos

open GoLean.Go.Types.CmpPos

def main : IO Unit := runTuple fun row => do
  let [width, p, q] := row | throw (IO.userError "incomplete cmpPos profile")
  return toString (cmpPos (BitVec.ofInt width.toNat p) (BitVec.ofInt width.toNat q))
