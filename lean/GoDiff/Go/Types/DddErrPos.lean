import GoDiff.Math.Bits.Tuple
import GoLean.Go.Types.DddErrPos

open GoLean.Go.Types.DddErrPos

def main : IO Unit := runTuple fun row => do
  let [ellipsis] := row | throw (IO.userError "incomplete ellipsis position")
  let (start, pos, finish) := pointSpan (dddErrPos ellipsis.toNat)
  return s!"{start}:{pos}:{finish}"
