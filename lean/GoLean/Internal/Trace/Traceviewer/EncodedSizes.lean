namespace GoLean.Internal.Trace.Traceviewer

/-- Go 1.27.0, src/internal/trace/traceviewer/emitter.go:218–221. -/
def countingWriterWrite (bits : Nat) (stored : Int) (length : Nat) : Int × Nat :=
  ((BitVec.ofInt bits (stored + length)).toInt, length)

private def positiveDigits (value : Nat) : Nat :=
  if zero : value = 0 then 0 else
    have smaller : value / 10 < value := Nat.div_lt_self (Nat.pos_of_ne_zero zero) (by decide)
    1 + positiveDigits (value / 10)
termination_by value

/-- Go 1.27.0, src/internal/trace/traceviewer/emitter.go:223–266.
Name length counts raw bytes. The parent component applies only to
positive IDs, and the per-entry estimate includes a trailing comma. -/
def stackFrameEncodedSize (bits id nameLength : Nat) (parent : Int) : Int :=
  let key := positiveDigits id
  let parentSize := if parent > 0 then 10 + positiveDigits parent.toNat else 0
  (BitVec.ofNat bits (15 + nameLength + key + parentSize)).toInt

theorem countingWriterWrite_reportsLength (bits : Nat) (stored : Int) (length : Nat) :
    (countingWriterWrite bits stored length).2 = length := rfl

theorem stackFrameEncodedSize_nonPositiveParent (bits id nameLength : Nat) (parent : Int)
    (nonpositive : parent ≤ 0) :
    stackFrameEncodedSize bits id nameLength parent =
      stackFrameEncodedSize bits id nameLength 0 := by
  simp [stackFrameEncodedSize, Int.not_lt.mpr nonpositive]

end GoLean.Internal.Trace.Traceviewer
