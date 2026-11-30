import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.IsLetterOrDigit

open GoLean.Encoding.Json

def main : IO Unit := runTuple fun row => do
  let [start, count] := row | throw (IO.userError "expected range start and count")
  return String.ofList ((List.range count.toNat).map fun i =>
    if isTagLetterOrDigit (start + Int.ofNat i) then '1' else '0')
