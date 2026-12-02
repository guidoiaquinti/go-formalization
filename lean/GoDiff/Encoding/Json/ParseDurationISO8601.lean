import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.ParseDurationISO8601

open GoLean.Encoding.Json

def main : IO Unit := runTuple fun row => do
  let (value, status) := parseDurationISO8601 (row.map Int.toNat)
  return s!"{value}:{status}"
