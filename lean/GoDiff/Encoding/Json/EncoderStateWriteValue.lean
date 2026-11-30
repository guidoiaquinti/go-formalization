import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.EncoderStateWriteValue

open GoLean.Encoding.Json

def main : IO Unit := runTuple fun row => do
  let accepted :: failed :: bytes := row | throw (IO.userError "expected writer response and bytes")
  let (valid, size, state, flush) := writeEncoderStateValue {} 2 0 64 (bytes.map Int.toNat)
    (fun _ => (accepted.toNat, failed == 1))
  let status := if !valid then "syntax" else if flush.failed then "io" else "ok"
  let octets (data : List Nat) := String.intercalate "," (data.map toString)
  return s!"{status} {size} {(TokenStack.depthLength state).2} {flush.offset}|{octets flush.pending}|{octets flush.sent}"
