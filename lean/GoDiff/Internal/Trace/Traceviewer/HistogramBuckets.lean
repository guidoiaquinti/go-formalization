import GoDiff.Math.Bits.Tuple
import GoLean.Internal.Trace.Traceviewer.HistogramBuckets

open GoLean.Internal.Trace.Traceviewer

def main : IO Unit := runTuple fun row => do
  let [arm64, fused, divisor, first, second, bucket] := row
    | throw (IO.userError "expected floating-point profile, durations and bucket")
  let divisor ← wordInput 64 divisor
  let divisor := Float.ofBits divisor.toNat.toUInt64
  let result := histogramAdd (arm64 != 0) divisor
    (histogramAdd (arm64 != 0) divisor ⟨0, [], 0, 0⟩ first) second
  let counts := String.intercalate "," (result.buckets.map toString)
  return s!"{result.count}:{result.minimum}:{result.maximum}:{counts}|{bucketMin (arm64 != 0) (fused != 0) divisor bucket}"
