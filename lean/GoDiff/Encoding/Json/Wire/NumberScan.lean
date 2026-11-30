import GoLean.Encoding.Json.Wire.NumberScan
import GoDiff.Math.Bits.Tuple

open GoLean.Encoding.Json.Wire.NumberScan

private def statusText : Status → String
  | .ok => "ok"
  | .eof => "eof"
  | .invalid => "invalid"

private def describe (value : Scan) : String :=
  s!"{value.position} {value.state} {statusText value.status}"

def main : IO Unit := runTuple fun row => do
  let cut :: raw := row | throw (IO.userError "expected streaming cut index")
  let bytes ← raw.mapM fun byte => (·.toNat) <$> wordInput 8 byte
  let complete := consumeNumberResumable bytes 0 0
  let (numberEnd, numberStatus) := consumeNumber bytes
  let prefixScan := consumeNumberResumable (bytes.take cut.toNat) 0 0
  let resumed := if prefixScan.status == .eof || (prefixScan.status == .ok && prefixScan.position == cut.toNat) then
    describe (consumeNumberResumable bytes prefixScan.position prefixScan.state)
  else "-"
  return s!"{consumeSimpleNumber bytes}|{numberEnd} {statusText numberStatus}|{describe complete}|{describe prefixScan}|{resumed}"
