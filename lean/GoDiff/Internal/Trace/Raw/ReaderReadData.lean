import GoDiff.Math.Bits.Tuple
import GoLean.Internal.Trace.Raw.ReaderReadData

open GoLean.Internal.Trace.Raw

def main : IO Unit := runTuple fun row => do
  let width :: bytes := row | throw (IO.userError "expected int width and bytes")
  let (result, rest) := readerReadData width.toNat .eof (bytes.map (BitVec.ofNat 8 ∘ Int.toNat))
  let outcome := match result with
    | .error .eof => "eof"
    | .error .unexpectedEOF => "truncated"
    | .error .overflow => "overflow"
    | .error .other => "other"
    | .ok payload => String.intercalate "," ("ok" :: payload.map (toString ∘ BitVec.toNat))
  return s!"{outcome}|{String.intercalate "," (rest.map (toString ∘ BitVec.toNat))}"
