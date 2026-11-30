import GoLean.Compress.Flate.StoredSize
import GoDiff.Math.Bits.Tuple

open GoLean.Compress.Flate

def main : IO Unit := runTuple fun row => do
  let [length] := row | throw (IO.userError "expected one slice length")
  if length < -1 then throw (IO.userError "expected -1 for nil or a nonnegative length")
  let (bits, fits) := storedSize (if length == -1 then none else some length.toNat)
  return s!"{bits} {fits}"
