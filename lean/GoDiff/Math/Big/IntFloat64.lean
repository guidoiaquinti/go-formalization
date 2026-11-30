import GoLean.Math.Big.IntFloat64
import GoDiff.Math.Bits.Tuple

open GoLean.Math.Big.IntFloat64

def main : IO Unit := runTuple fun row => do
  let [value] := row | throw (IO.userError "expected an integer")
  let (word, accuracy) := intFloat64 value
  return s!"{word}:{accuracy}"
