namespace GoLean.IO

structure OffsetWriterState (α : Type) where
  writer : α
  base : Int
  offset : Int

/-- Go 1.27.0 io/io.go:578–580. Initializes both offsets to the same value. -/
def newOffsetWriter (writer : α) (offset : Int) : OffsetWriterState α :=
  ⟨writer, offset, offset⟩

theorem newOffsetWriter_fields (writer : α) (offset : Int) :
    (newOffsetWriter writer offset).writer = writer ∧
    (newOffsetWriter writer offset).base = offset ∧
    (newOffsetWriter writer offset).offset = offset := by
  simp [newOffsetWriter]

private def wrapOffsetWriterInt64 (value : Int) : Int :=
  (value + 2^63) % 2^64 - 2^63

/-- Go 1.27.0 io/io.go:582–586. The callback models the wrapped
WriterAt on the supplied data; the model records its offset and result. -/
def offsetWriterWrite (state : OffsetWriterState α) (write : Int → Nat × Option β) :
    Int × Nat × Option β × Int :=
  let (n, failure) := write state.offset
  (state.offset, n, failure, wrapOffsetWriterInt64 (state.offset + n))

theorem offsetWriterWrite_advances (state : OffsetWriterState α)
    (write : Int → Nat × Option β) :
    offsetWriterWrite state write =
      (state.offset, (write state.offset).1, (write state.offset).2,
        wrapOffsetWriterInt64 (state.offset + (write state.offset).1)) := by
  simp [offsetWriterWrite]

/-- Go 1.27.0 io/io.go:588–595. A negative relative offset is rejected;
otherwise the wrapped WriterAt receives the translated absolute offset. -/
def offsetWriterWriteAt (state : OffsetWriterState α) (relative : Int)
    (write : Int → Nat × Option β) (invalidOffset : β) :
    Option Int × Nat × Option β × Int :=
  if relative < 0 then (none, 0, some invalidOffset, state.offset)
  else
    let absolute := wrapOffsetWriterInt64 (relative + state.base)
    let (n, failure) := write absolute
    (some absolute, n, failure, state.offset)

theorem offsetWriterWriteAt_negative (state : OffsetWriterState α) (relative : Int)
    (write : Int → Nat × Option β) (err : β) (negative : relative < 0) :
    offsetWriterWriteAt state relative write err = (none, 0, some err, state.offset) := by
  simp [offsetWriterWriteAt, negative]

theorem offsetWriterWriteAt_preservesCursor (state : OffsetWriterState α) (relative : Int)
    (write : Int → Nat × Option β) (err : β) :
    (offsetWriterWriteAt state relative write err).2.2.2 = state.offset := by
  by_cases negative : relative < 0 <;> simp [offsetWriterWriteAt, negative]

/-- Go 1.27.0 io/io.go:597–612. The result gives the reported relative
offset and the new absolute cursor. Errors leave the original cursor intact. -/
def offsetWriterSeek (state : OffsetWriterState α) (delta whence : Int) :
    Except String (Int × Int) :=
  let seekFrom (origin : Int) : Except String (Int × Int) :=
    let next := wrapOffsetWriterInt64 (origin + delta)
    if next < state.base then .error "offset"
    else .ok (wrapOffsetWriterInt64 (next - state.base), next)
  match whence with
  | 0 => seekFrom state.base
  | 1 => seekFrom state.offset
  | _ => .error "whence"

theorem offsetWriterSeek_end (state : OffsetWriterState α) (delta : Int) :
    offsetWriterSeek state delta 2 = .error "whence" := rfl

theorem offsetWriterSeek_current (state : OffsetWriterState α) (delta : Int)
    (valid : ¬ wrapOffsetWriterInt64 (state.offset + delta) < state.base) :
    offsetWriterSeek state delta 1 =
      .ok (wrapOffsetWriterInt64 (wrapOffsetWriterInt64 (state.offset + delta) - state.base),
        wrapOffsetWriterInt64 (state.offset + delta)) := by
  simp [offsetWriterSeek, valid]

theorem offsetWriterSeek_start (state : OffsetWriterState α) (delta : Int) :
    offsetWriterSeek state delta 0 =
      let next := wrapOffsetWriterInt64 (state.base + delta)
      if next < state.base then .error "offset"
      else .ok (wrapOffsetWriterInt64 (next - state.base), next) := rfl

theorem offsetWriterSeek_current_belowBase (state : OffsetWriterState α) (delta : Int)
    (below : wrapOffsetWriterInt64 (state.offset + delta) < state.base) :
    offsetWriterSeek state delta 1 = .error "offset" := by
  simp [offsetWriterSeek, below]

theorem offsetWriterSeek_unsupported (state : OffsetWriterState α) (delta whence : Int)
    (notStart : whence ≠ 0) (notCurrent : whence ≠ 1) :
    offsetWriterSeek state delta whence = .error "whence" := by
  cases whence with
  | negSucc n => rfl
  | ofNat n =>
    cases n with
    | zero => exact (notStart rfl).elim
    | succ n =>
      cases n with
      | zero => exact (notCurrent rfl).elim
      | succ n => rfl

private theorem offsetWriterWrap_eq_int64 (value : Int) :
    wrapOffsetWriterInt64 value = (Int64.ofInt value).toInt := by
  rw [Int64.toInt_ofInt]
  simp only [wrapOffsetWriterInt64, Int.bmod, Int64.size]
  split <;> omega

/-- The nonnegative branch makes one wrapped absolute-offset request, forwards
both parts of its result, and leaves the cursor as it was. -/
theorem offsetWriterWriteAt_int64 (state : OffsetWriterState α) (relative : Int)
    (write : Int → Nat × Option β) (invalidOffset : β) :
    offsetWriterWriteAt state relative write invalidOffset =
      if 0 ≤ relative then
        let absolute := (Int64.ofInt (state.base + relative)).toInt
        (some absolute, (write absolute).1, (write absolute).2, state.offset)
      else (none, 0, some invalidOffset, state.offset) := by
  by_cases negative : relative < 0
  · simp [offsetWriterWriteAt, negative, Int.not_le.mpr negative]
  · have nonnegative : 0 ≤ relative := by omega
    simp [offsetWriterWriteAt, negative, nonnegative, offsetWriterWrap_eq_int64,
      Int.add_comm relative state.base]

theorem offsetWriterSeek_int64 (state : OffsetWriterState α) (delta whence : Int) :
    offsetWriterSeek state delta whence =
      if whence = 0 ∨ whence = 1 then
        let origin := if whence = 0 then state.base else state.offset
        let next := (Int64.ofInt (origin + delta)).toInt
        if next < state.base then .error "offset"
        else .ok ((Int64.ofInt (next - state.base)).toInt, next)
      else .error "whence" := by
  by_cases start : whence = 0
  · subst whence
    simp [offsetWriterSeek_start, offsetWriterWrap_eq_int64]
  by_cases current : whence = 1
  · subst whence
    simp [offsetWriterSeek, offsetWriterWrap_eq_int64]
  simp [offsetWriterSeek_unsupported state delta whence start current, start, current]

end GoLean.IO
