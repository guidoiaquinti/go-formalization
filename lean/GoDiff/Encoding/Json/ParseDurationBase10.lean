import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.ParseDurationBase10

open GoLean.Encoding.Json

def main : IO Unit := runTuple fun row => do
  let width :: raw := row | throw (IO.userError "expected scale exponent")
  let (result, status) := parseDurationBase10 (raw.map Int.toNat) width.toNat
  return s!"{result} {status}"
