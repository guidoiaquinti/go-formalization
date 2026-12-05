import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Gob.WireIntegers

open GoLean.Encoding.Gob

private def describe (format : α → String) : WireRead α → String
  | .ok value b => s!"ok:{format value}:{decBufferLen b}"
  | .error status b => s!"{status}::{decBufferLen b}"

def main : IO Unit := runTuple fun row => do
  let width :: data := row | throw (IO.userError "incomplete wire integer profile")
  let octets := data.map Int.toNat
  let b : DecBuffer := ⟨octets,0,octets.length⟩
  return String.intercalate "|" [
    describe toString (decoderStateDecodeUint b), describe toString (decoderStateDecodeInt b),
    describe (fun (n,ok) => s!"{n},{ok}") (decoderStateGetLength width.toNat b),
    describe (fun _ => "") (ignoreUint b), describe (fun _ => "") (ignoreTwoUints b)]
