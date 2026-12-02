import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.ConsumeTagOption

open GoLean.Encoding.Json

def main : IO Unit := runTuple fun row => do
  let allowed :: bytes := row | throw (IO.userError "expected quote mode")
  let (value, size, status) := consumeTagOption (bytes.map Int.toNat) (allowed == 1)
  return s!"{size}|{status}|{String.intercalate "," (value.map toString)}"
