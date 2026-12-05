import GoDiff.Math.Bits.Tuple
import GoLean.Internal.Trace.Traceviewer.EncodedSizes

open GoLean.Internal.Trace.Traceviewer

def main : IO Unit := runTuple fun row => do
  let [bits, size, length, id, parent, nameLength] := row | throw (IO.userError "expected size profile")
  let (updated, written) := countingWriterWrite bits.toNat size length.toNat
  return s!"{updated} {written} {stackFrameEncodedSize bits.toNat id.toNat nameLength.toNat parent}"
