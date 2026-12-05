import GoLean.Math.Log
import GoLean.Math.Exp
import Init.Data.SInt.Float

namespace GoLean.Internal.Trace.Traceviewer

structure Histogram where
  count : Nat
  buckets : List Nat
  minimum : Nat
  maximum : Nat

private def sampleBucket (arm64 : Bool) (divisor : Float) (duration : Int) : Nat :=
  if duration ≤ 0 then 0
  else
    let bits := BitVec.ofNat 64 (Float.ofInt duration).toBits.toNat
    let ln := (GoLean.Math.logWord arm64 bits).getD 0
    ((Float.ofBits ln.toUInt64 / divisor).toUInt64).toNat

/-- Go 1.27.0, src/internal/trace/traceviewer/histogram.go:26–43.
Unused capacity exposed as trailing zero buckets is omitted. -/
def histogramAdd (arm64 : Bool) (divisor : Float) (state : Histogram) (duration : Int) :
    Histogram :=
  let bucket := sampleBucket arm64 divisor duration
  let extended := state.buckets ++ List.replicate (bucket + 1 - state.buckets.length) 0
  let buckets := extended.zipIdx.map fun (count, index) => if index = bucket then count + 1 else count
  ⟨state.count + 1, buckets,
    if bucket < state.minimum ∨ state.maximum = 0 then bucket else state.minimum,
    max bucket state.maximum⟩

/-- Go 1.27.0, src/internal/trace/traceviewer/histogram.go:46–48.
The result is in the range representable by a duration on the tested domain. -/
def bucketMin (arm64 fused : Bool) (divisor : Float) (bucket : Int) : Int :=
  let product := Float.ofInt bucket * divisor
  let word := GoLean.Math.expWord arm64 fused (BitVec.ofNat 64 product.toBits.toNat)
  (Float.ofBits word.toUInt64).toInt64.toInt

theorem histogramAdd_count (arm64 : Bool) (divisor : Float) (state : Histogram) (duration : Int) :
    (histogramAdd arm64 divisor state duration).count = state.count + 1 := rfl

theorem histogramAdd_nonpositiveBucket (arm64 : Bool) (divisor : Float) (duration : Int)
    (nonpositive : duration ≤ 0) :
    (histogramAdd arm64 divisor ⟨0, [], 0, 0⟩ duration).buckets = [1] := by
  simp [histogramAdd, sampleBucket, nonpositive]

theorem bucketMin_operations (arm64 fused : Bool) (divisor : Float) (bucket : Int) :
    bucketMin arm64 fused divisor bucket =
      (Float.ofBits (GoLean.Math.expWord arm64 fused
        (BitVec.ofNat 64 (Float.ofInt bucket * divisor).toBits.toNat)).toUInt64).toInt64.toInt := rfl

end GoLean.Internal.Trace.Traceviewer
