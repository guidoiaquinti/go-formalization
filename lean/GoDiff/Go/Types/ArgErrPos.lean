import GoDiff.Math.Bits.Tuple
import GoLean.Go.Types.ArgErrPos

open GoLean.Go.Types.ArgErrPos

def main : IO Unit := runTuple fun row => do
  let [start, close] := row | throw (IO.userError "incomplete argument error position")
  let span := argErrPos start.toNat close.toNat
  return s!"{span.start}:{span.highlight}:{span.finish}"
