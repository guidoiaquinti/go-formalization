import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Gob.IgnoreContainers

open GoLean.Encoding.Gob

private def describe : WireRead Unit → String
  | .ok _ b => s!"ok:{decBufferLen b}"
  | .error status b => s!"{status}:{decBufferLen b}"

def main : IO Unit := runTuple fun row => do
  let op :: count :: data := row | throw (IO.userError "incomplete discard profile")
  let octets := data.map Int.toNat
  let b : DecBuffer := ⟨octets,0,octets.length⟩
  return describe (match op with
    | 0 => decoderIgnoreArrayHelper count.toNat b
    | 1 => decoderIgnoreArray b count.toNat
    | 2 => decoderIgnoreMap b
    | 3 => decoderIgnoreSlice b
    | _ => decoderIgnoreGobDecoder b)
