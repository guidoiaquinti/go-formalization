import GoLean.Internal.Strconv.Bool2
import GoDiff.Math.Bits.Tuple

open GoLean.Internal.Strconv

def main : IO Unit := runTuple fun row => do
  let input ← match row with
    | [0] => pure false
    | [1] => pure true
    | _ => throw (IO.userError "expected 0 or 1")
  return toString (bool2 input)
