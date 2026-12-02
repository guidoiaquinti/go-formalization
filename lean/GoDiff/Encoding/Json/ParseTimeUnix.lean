import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.ParseTimeUnix

open GoLean.Encoding.Json

def main : IO Unit := runTuple fun row => do
  let width :: bytes := row | throw (IO.userError "expected scale and input bytes")
  return match parseTimeUnix (bytes.map Int.toNat) width.toNat with
    | .error status => status
    | .ok (seconds, nanos) => s!"{seconds}:{nanos}"
