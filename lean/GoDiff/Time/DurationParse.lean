import GoLean.Time.DurationParse
import GoDiff.Math.Bits.Tuple

open GoLean.Time

private def wire (s : Octets) := String.intercalate "," (s.map toString)

def main : IO Unit := runTuple fun row => do
  let inLen :: msgLen :: layoutLen :: elemLen :: raw := row |
    throw (IO.userError "expected duration and error fields")
  let raw := raw.map Int.toNat
  let input := raw.take inLen.toNat
  let tail := raw.drop inLen.toNat
  let msg := tail.take msgLen.toNat
  let tail := tail.drop msgLen.toNat
  let layout := tail.take layoutLen.toNat
  let tail := tail.drop layoutLen.toNat
  let layoutElem := tail.take elemLen.toNat
  let valueElem := tail.drop elemLen.toNat
  let duration := match parseDuration input with
    | .ok secs => "ok:" ++ toString secs
    | .error err => "error:" ++ wire err
  return s!"{duration}|{wire (quoteTimeText input)}|{wire (durationErrorText msg input)}|{wire (parseErrorText layout input layoutElem valueElem msg)}"
