import GoDiff.Math.Bits.Tuple
import GoLean.Internal.Trace.EventNames

open GoLean.Internal.Trace.TraceV2

def main : IO Unit := runTuple fun row => do
  let queryCount :: names := row | throw (IO.userError "expected query count and names")
  let names := names.map Int.toNat
  return String.intercalate " " ((List.range queryCount.toNat).map fun query =>
    (eventNames names query).elim "-" (fun event => toString event.toNat))
