import GoDiff.Math.Bits.Tuple
import GoLean.Runtime.PCValueCacheKey

open GoLean.Runtime.PCValueCacheKey

def main : IO Unit := runTuple fun row => do
  let [pointerBytes, pc] := row
    | throw (IO.userError "incomplete PC cache key profile")
  return toString (key pointerBytes.toNat pc.toNat)
