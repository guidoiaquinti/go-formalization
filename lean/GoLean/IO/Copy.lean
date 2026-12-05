namespace GoLean.IO

inductive CopyRoute where
  | writerTo
  | readerFrom
  | buffered (size : Nat)

/-- Go 1.27.0 io/io.go:407–431. Optional size tags distinguish a
provided scratch slice from an allocated one. -/
private def copyRoute (writerTo readerFrom : Bool) (buffer : Option Nat) : CopyRoute :=
  if writerTo then .writerTo
  else if readerFrom then .readerFrom
  else .buffered (buffer.getD (32 * 1024))

/-- Go 1.27.0 io/io.go:387–389. Copy supplies no scratch slice. -/
def copy (writerTo readerFrom : Bool) : CopyRoute :=
  copyRoute writerTo readerFrom none

/-- Go 1.27.0 io/io.go:398–403. A present empty slice panics before
the delegating method is selected. -/
def copyBuffer (writerTo readerFrom : Bool) (scratch : Option Nat) : Except Unit CopyRoute :=
  if scratch = some 0 then .error ()
  else .ok (copyRoute writerTo readerFrom scratch)

theorem copy_writerTo (readerFrom : Bool) : copy true readerFrom = .writerTo := rfl
theorem copy_readerFrom : copy false true = .readerFrom := rfl
theorem copy_default : copy false false = .buffered (32 * 1024) := rfl

theorem copyBuffer_empty (writerTo readerFrom : Bool) :
    copyBuffer writerTo readerFrom (some 0) = .error () := rfl

theorem copyBuffer_usesScratch (length : Nat) (nonempty : length ≠ 0) :
    copyBuffer false false (some length) = .ok (.buffered length) := by
  simp [copyBuffer, nonempty, copyRoute]

/-- The wrapper's scratch check takes precedence over all endpoint capabilities.
For valid scratch slices, only the ordinary buffered transfer observes the size. -/
theorem copyBuffer_dispatch (writerTo readerFrom : Bool) (scratch : Option Nat) :
    copyBuffer writerTo readerFrom scratch =
      match scratch, writerTo, readerFrom with
      | some 0, _, _ => .error ()
      | _, true, _ => .ok .writerTo
      | _, false, true => .ok .readerFrom
      | none, false, false => .ok (.buffered (32 * 1024))
      | some size, false, false => .ok (.buffered size) := by
  cases scratch with
  | none => cases writerTo <;> cases readerFrom <;> rfl
  | some size => cases size <;> cases writerTo <;> cases readerFrom <;> rfl

structure CopyStep where
  readCount : Nat
  readError : Nat
  writeCount : Int
  writeError : Nat

/-- Go 1.27.0 io/io.go:432–458, for the buffered route. Tags 1, 4 and 5
denote EOF, ErrShortWrite and invalid-write error, respectively. -/
def copyBufferCore : List CopyStep → Nat × Nat
  | [] => (0, 0)
  | step :: rest =>
    let invalid := step.writeCount < 0 ∨ step.writeCount > Int.ofNat step.readCount
    let written := if step.readCount = 0 ∨ invalid then 0 else step.writeCount.toNat
    let writeError := if step.writeError = 0 ∧ invalid then 5 else step.writeError
    if step.readCount > 0 ∧ writeError ≠ 0 then (written, writeError)
    else if written ≠ step.readCount then (written, 4)
    else if step.readError ≠ 0 then (written, if step.readError = 1 then 0 else step.readError)
    else
      let (later, failure) := copyBufferCore rest
      (written + later, failure)

theorem copyBufferCore_normalizesEOF (n : Nat) (rest : List CopyStep) :
    copyBufferCore (⟨n, 1, n, 0⟩ :: rest) = (n, 0) := by
  have nonnegative : ¬ (n : Int) < 0 := by omega
  by_cases zero : n = 0 <;> simp [copyBufferCore, nonnegative, zero]

theorem copyBufferCore_shortWrite (n written : Nat) (short : written < n)
    (readError : Nat) (rest : List CopyStep) :
    copyBufferCore (⟨n, readError, written, 0⟩ :: rest) = (written, 4) := by
  have positive : n ≠ 0 := by omega
  have nonnegative : ¬ (written : Int) < 0 := by omega
  simp [copyBufferCore, positive, nonnegative, Nat.not_lt.mpr (Nat.le_of_lt short), Nat.ne_of_lt short]


private def readCompletion (written status : Nat) : Except (Nat × Nat) Nat :=
  if status = 0 then .ok written
  else .error (written, if status = 1 then 0 else status)

/-- Classify a buffered step independently of the loop. A write is applicable
only to a positive read. An invalid count contributes zero even if the writer
supplies its own error. A valid short count with no write error stops the loop. -/
private def bufferedStep (step : CopyStep) : Except (Nat × Nat) Nat :=
  if step.readCount = 0 then readCompletion 0 step.readError
  else
    let valid := 0 ≤ step.writeCount ∧ step.writeCount ≤ Int.ofNat step.readCount
    let count := if valid then step.writeCount.toNat else 0
    if step.writeError ≠ 0 then .error (count, step.writeError)
    else if ¬valid then .error (0, 5)
    else if count < step.readCount then .error (count, 4)
    else readCompletion count step.readError

private def bufferedSchedule (outcomes : List (Except (Nat × Nat) Nat)) : Nat × Nat :=
  let successful := outcomes.takeWhile fun outcome => outcome.isOk
  let prior := (successful.map fun outcome => outcome.toOption.getD 0).sum
  match (outcomes.dropWhile fun outcome => outcome.isOk).head? with
  | some (.error (last, failure)) => (prior + last, failure)
  | _ => (prior, 0)

private theorem bufferedSchedule_continue (count : Nat) (rest : List (Except (Nat × Nat) Nat)) :
    bufferedSchedule (.ok count :: rest) =
      let (later, err) := bufferedSchedule rest
      (count + later, err) := by
  have ok : (Except.ok count : Except (Nat × Nat) Nat).isOk = true := rfl
  simp only [bufferedSchedule, List.takeWhile_cons, List.dropWhile_cons, ok,
    eq_self, ite_true, List.map_cons, List.sum_cons, Except.toOption, Option.getD_some]
  cases (rest.dropWhile fun outcome => outcome.isOk).head? with
  | none => rfl
  | some result =>
    cases result with
    | error err => cases err <;> simp [Nat.add_assoc]
    | ok count => rfl

private theorem bufferedSchedule_stop (count error : Nat) (rest : List (Except (Nat × Nat) Nat)) :
    bufferedSchedule (.error (count, error) :: rest) = (count, error) := by
  simp [bufferedSchedule, Except.isOk, Except.toBool]

private theorem copyBufferCore_step (step : CopyStep) (tail : List CopyStep) :
    copyBufferCore (step :: tail) =
      match bufferedStep step with
      | .error result => result
      | .ok count =>
        let (later, failure) := copyBufferCore tail
        (count + later, failure) := by
  rcases step with ⟨n, readErr, written, writeErr⟩
  by_cases empty : n = 0
  · subst n
    by_cases readOK : readErr = 0 <;> simp [copyBufferCore, bufferedStep, readCompletion, readOK]
  · have positive : 0 < n := Nat.pos_of_ne_zero empty
    by_cases negative : written < 0
    · have nonnegative : ¬ 0 ≤ written := by omega
      by_cases writeOK : writeErr = 0 <;>
        simp [copyBufferCore, bufferedStep, empty, positive, negative, nonnegative, writeOK]
    by_cases tooLarge : (n : Int) < written
    · have exceeds : ¬ written ≤ (n : Int) := by omega
      by_cases writeOK : writeErr = 0 <;>
        simp [copyBufferCore, bufferedStep, empty, positive, negative, tooLarge, exceeds, writeOK]
    have nonnegative : 0 ≤ written := by omega
    have fits : written ≤ (n : Int) := by omega
    have countFits : written.toNat ≤ n := by omega
    by_cases writeOK : writeErr = 0
    · by_cases short : written.toNat < n
      · have unequal : written.toNat ≠ n := by omega
        simp [copyBufferCore, bufferedStep, empty, positive, negative, tooLarge,
          nonnegative, fits, writeOK, short, unequal]
      · have full : written.toNat = n := by omega
        by_cases readOK : readErr = 0 <;>
          simp [copyBufferCore, bufferedStep, readCompletion, empty, positive, negative,
            tooLarge, nonnegative, fits, writeOK, full, readOK]
    · simp [copyBufferCore, bufferedStep, empty, positive, negative, tooLarge,
        nonnegative, fits, writeOK]

/-- Add all full, successful steps before the first terminal classification,
then include the terminating count and return its error classification. -/
theorem copyBufferCore_schedule (script : List CopyStep) :
    copyBufferCore script = bufferedSchedule (script.map bufferedStep) := by
  induction script with
  | nil => rfl
  | cons step tail ih =>
    rw [copyBufferCore_step, List.map_cons, ih]
    cases bufferedStep step with
    | error result => cases result <;> rw [bufferedSchedule_stop]
    | ok count => rw [bufferedSchedule_continue]

end GoLean.IO
