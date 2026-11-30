import GoLean.Runtime.IncTail
import GoDiff.Math.Bits.Tuple

open GoLean.Runtime.IncTail

def main : IO Unit := runTuple fun row => do
  let [x] := row | throw (IO.userError "expected one packed head-tail word")
  match incTail (← wordInput 64 x) with
  | .returned word => return s!"returned {word.toNat}"
  | .fatal word => return s!"fatal {(word >>> 32).toNat} {(word.setWidth 32).toNat}"
