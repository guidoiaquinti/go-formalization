import GoDiff.Math.Bits.Tuple
import GoLean.Internal.Trace.Raw.ReadData

open GoLean.Internal.Trace.Raw

def main : IO Unit := runTuple fun row => do
  let _ :: bytes := row | throw (IO.userError "expected input row")
  return match readData (bytes.map Int.toNat) with
    | .error .malformed => "malformed"
    | .error .invalidQuote => "invalid"
    | .ok payload => String.intercalate "," ("ok" :: payload.map toString)
