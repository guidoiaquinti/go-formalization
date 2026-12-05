import GoDiff.Math.Bits.Tuple
import GoLean.Internal.Trace.Traceviewer.LinkedWindow

open GoLean.Internal.Trace.Traceviewer

private def parseRanges : List Int → List TraceRange
  | start :: stop :: ending :: rest => ⟨start, stop, ending⟩ :: parseRanges rest
  | _ => []

def main : IO Unit := runTuple fun row => do
  let time :: utilization :: duration :: ranges := row | throw (IO.userError "expected utilization window and ranges")
  let bits ← wordInput 64 utilization
  let (w, url) := newLinkedUtilWindow (parseRanges ranges) ⟨time, bits.toNat.toUInt64⟩ duration
  let rendered := String.fromUTF8! ⟨(url.map UInt8.ofNat).toArray⟩
  return s!"{w.time}|{w.utilizationBits}|{rendered}"
