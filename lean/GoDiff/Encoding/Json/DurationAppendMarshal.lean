import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.DurationAppendMarshal

open GoLean.Encoding.Json

def main : IO Unit := runTuple fun row => do
  let mode :: duration :: prefixBytes := row | throw (IO.userError "expected format and duration")
  let format : DurationFormat :=
    if mode == 0 then .units else if mode == 1 then .iso8601 else .decimal ((mode - 2).toNat * 3)
  return String.intercalate "," ((appendMarshaledDuration (prefixBytes.map Int.toNat) duration format).map toString)
