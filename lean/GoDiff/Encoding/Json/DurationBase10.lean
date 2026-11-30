import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.DurationBase10

def main : IO Unit := runTuple fun row => do
  let duration :: width :: out := row | throw (IO.userError "missing duration and exponent")
  let data := GoLean.Encoding.Json.appendDurationBase10 (out.map Int.toNat) duration width.toNat
  return String.intercalate "," (data.map toString)
