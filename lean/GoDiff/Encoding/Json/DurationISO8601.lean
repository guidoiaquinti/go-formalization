import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.DurationISO8601

def main : IO Unit := runTuple fun row => do
  let duration :: out := row | throw (IO.userError "missing duration")
  let data := GoLean.Encoding.Json.appendDurationISO8601 (out.map Int.toNat) duration
  return String.intercalate "," (data.map toString)
