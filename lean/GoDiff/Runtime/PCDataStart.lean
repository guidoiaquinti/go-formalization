import GoDiff.Math.Bits.Tuple
import GoLean.Runtime.PCDataStart

open GoLean.Runtime.PCDataStart

def main : IO Unit := runTuple fun row => do
  let index :: offsets := row
    | throw (IO.userError "incomplete PC data offset profile")
  let some offset := start (offsets.map Int.toNat) index.toNat
    | throw (IO.userError "invalid PC data offset index")
  return toString offset
