import Init.Data.Float.Model.Float
import GoLean.Math.Bits.Length

namespace GoLean.Runtime.TimeHistogram

private def minBits := 9
private def maxBits := 48
private def subBits := 2
private def subCount := 1 <<< subBits
private def bucketCount := maxBits - minBits + 1

/-- The histogram infinity helpers reinterpret the corresponding bit literals. -/
def float64Inf : Float.Model := .ofBits 0x7ff0000000000000
def float64NegInf : Float.Model := .ofBits 0xfff0000000000000

private def seconds (nanos : Nat) : Float.Model :=
  .ofNat nanos / .ofNat 1000000000

private def lowBoundaries : List Float.Model :=
  (List.range subCount).map fun j => seconds (j <<< (minBits - 1 - subBits))

private def regularBoundaries : List Float.Model :=
  (List.range (maxBits - minBits)).flatMap fun i =>
    (List.range subCount).map fun j =>
      let exponent := i + minBits - 1
      seconds ((1 <<< exponent) ||| (j <<< (exponent - subBits)))

/-- runtime/histogram.go:168–203 in increasing array-index order. -/
def metricsBuckets : List Float.Model :=
  float64NegInf :: (lowBoundaries ++ regularBoundaries ++
    [seconds (1 <<< (maxBits - 1)), float64Inf])

inductive Target where
  | underflow
  | normal (index : Nat)
  | overflow
  deriving DecidableEq

/-- runtime/histogram.go:105–135. The bit length chooses the group before
    the next two bits choose the sub-bucket. Only one atomic counter changes. -/
def record (duration : Int) (prior : BitVec 64) : Target × BitVec 64 :=
  let target :=
    if duration < 0 then .underflow
    else
      let length := GoLean.Math.Bits.len64 (BitVec.ofNat 64 duration.toNat)
      let bit := max length minBits
      let bucket := if length < minBits then 0 else length - minBits + 1
      if bucket ≥ bucketCount then .overflow
      else .normal (bucket * subCount +
        (duration.toNat >>> (bit - 1 - subBits)) % subCount)
  (target, prior + 1)

theorem float64Inf_bits : float64Inf.toBits = 0x7ff0000000000000 := by decide
theorem float64NegInf_bits : float64NegInf.toBits = 0xfff0000000000000 := by decide

theorem metricsBuckets_first : metricsBuckets.head? = some float64NegInf := rfl

theorem metricsBuckets_count : metricsBuckets.length = 163 := by
  simp [metricsBuckets, lowBoundaries, regularBoundaries, maxBits, minBits, subCount, subBits]
  decide
theorem record_negative (d : Int) (prior : BitVec 64) (h : d < 0) :
    record d prior = (.underflow, prior + 1) := by simp [record, h]

theorem record_zero (prior : BitVec 64) : record 0 prior = (.normal 0, prior + 1) := by rfl

theorem record_overflow_at_boundary (prior : BitVec 64) :
    record 140737488355328 prior = (.overflow, prior + 1) := by rfl

end GoLean.Runtime.TimeHistogram
