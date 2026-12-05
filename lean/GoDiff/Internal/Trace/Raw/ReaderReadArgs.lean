import GoDiff.Math.Bits.Tuple
import GoLean.Internal.Trace.Raw.ReaderReadArgs

open GoLean.Internal.Trace.Raw

def main : IO Unit := runTuple fun row => do
  let count :: bytes := row | throw (IO.userError "expected count and bytes")
  let (result, rest) := readerReadArgs .eof count.toNat (bytes.map (BitVec.ofNat 8 ∘ Int.toNat))
  let outcome := match result with
    | .error .eof => "eof"
    | .error .unexpectedEOF => "truncated"
    | .error .overflow => "overflow"
    | .error .other => "other"
    | .ok args => String.intercalate "," ("ok" :: args.map (toString ∘ BitVec.toNat))
  return s!"{outcome}|{String.intercalate "," (rest.map (toString ∘ BitVec.toNat))}"
