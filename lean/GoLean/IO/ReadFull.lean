namespace GoLean.IO

inductive ReadFailure where
  | eof | unexpectedEOF | other | shortBuffer
  deriving DecidableEq

private def readsUntil (bufferLength threshold n : Nat)
    (steps : List (Nat × Option ReadFailure)) : Nat × Option ReadFailure :=
  if n ≥ threshold then (n, none)
  else
    match steps with
    | [] => (n, some .eof)
    | (available, failure) :: rest =>
      let next := n + min available (bufferLength - n)
      if let some problem := failure then (next, some problem)
      else readsUntil bufferLength threshold next rest

/-- Go 1.27.0 io/io.go:329–347. Scripted reads return up to the
remaining buffer length. The exhausted script supplies EOF. -/
def readAtLeast (bufferLength : Nat) (threshold : Int)
    (steps : List (Nat × Option ReadFailure)) : Nat × Option ReadFailure :=
  if (bufferLength : Int) < threshold then (0, some .shortBuffer)
  else
    let (n, failure) := readsUntil bufferLength threshold.toNat 0 steps
    if n ≥ threshold.toNat then (n, none)
    else if n > 0 && failure == some .eof then (n, some .unexpectedEOF)
    else (n, failure)

theorem readAtLeast_shortBuffer (bufferLength : Nat) (threshold : Int)
    (steps : List (Nat × Option ReadFailure)) (short : (bufferLength : Int) < threshold) :
    readAtLeast bufferLength threshold steps = (0, some .shortBuffer) := by
  simp [readAtLeast, short]

theorem readAtLeast_nonpositive (bufferLength : Nat) (threshold : Int)
    (steps : List (Nat × Option ReadFailure)) (nonpositive : threshold ≤ 0) :
    readAtLeast bufferLength threshold steps = (0, none) := by
  have enough : ¬ (bufferLength : Int) < threshold := by omega
  have empty : threshold.toNat = 0 := by omega
  simp [readAtLeast, enough, empty]
  cases steps <;> rfl

theorem readAtLeast_completeWithError (bufferLength threshold available : Nat) (failure : ReadFailure)
    (fits : threshold ≤ bufferLength) (positive : 0 < threshold) (enough : threshold ≤ available)
    (rest : List (Nat × Option ReadFailure)) :
    readAtLeast bufferLength threshold ((available, some failure) :: rest) =
      (min available bufferLength, none) := by
  have short : ¬ (bufferLength : Int) < (threshold : Int) := by omega
  have done : threshold ≤ min available bufferLength := Nat.le_min.mpr ⟨enough, fits⟩
  simp [readAtLeast, readsUntil, short, Nat.not_le.mpr positive, done]

/-- Go 1.27.0 io/io.go:353–355. ReadFull requests the entire buffer. -/
def readFull (bufferLength : Nat) (steps : List (Nat × Option ReadFailure)) :
    Nat × Option ReadFailure :=
  readAtLeast bufferLength bufferLength steps

theorem readFull_empty (steps : List (Nat × Option ReadFailure)) :
    readFull 0 steps = (0, none) := by
  cases steps <;> rfl

theorem readFull_completeWithError (size available : Nat) (failure : ReadFailure)
    (enough : size ≤ available) (rest : List (Nat × Option ReadFailure)) :
    readFull size ((available, some failure) :: rest) = (size, none) := by
  cases size with
  | zero => exact readFull_empty _
  | succ size => simp [readFull, readAtLeast, readsUntil, Nat.min_eq_right enough]

theorem readFull_partialEOF (size available : Nat) (rest : List (Nat × Option ReadFailure))
    (positive : 0 < available) (short : available < size) :
    readFull size ((available, some .eof) :: rest) = (available, some .unexpectedEOF) := by
  have room : ¬ size ≤ 0 := by omega
  simp [readFull, readAtLeast, readsUntil, room, Nat.min_eq_left (Nat.le_of_lt short), Nat.not_le.mpr short,
    positive]

theorem readAtLeast_accumulates (size threshold first second : Nat)
    (failure : ReadFailure) (rest : List (Nat × Option ReadFailure))
    (fits : threshold ≤ size) (firstShort : first < threshold) (complete : threshold ≤ first + second) :
    readAtLeast size threshold ((first, none) :: (second, some failure) :: rest) =
      (min (first + second) size, none) := by
  have room : ¬ (size : Int) < (threshold : Int) := by omega
  have firstFits : first ≤ size := by omega
  have initial : ¬ threshold ≤ 0 := by omega
  have count : first + min second (size - first) = min (first + second) size := by omega
  have reached : threshold ≤ min (first + second) size := Nat.le_min.mpr ⟨complete, fits⟩
  simp [readAtLeast, readsUntil, room, initial, Nat.min_eq_left firstFits,
    Nat.not_le.mpr firstShort, count, reached]

theorem readFull_accumulates (size first second : Nat) (failure : ReadFailure)
    (rest : List (Nat × Option ReadFailure))
    (firstShort : first < size) (complete : size ≤ first + second) :
    readFull size ((first, none) :: (second, some failure) :: rest) = (size, none) := by
  simpa [readFull, Nat.min_eq_right complete] using
    readAtLeast_accumulates size size first second failure rest (Nat.le_refl _) firstShort complete

/-- Scan the sums of offered bytes. At the first completing prefix, cap just
the returned total. At the first incomplete error or at exhaustion, the
uncapped total is still below the threshold and fits in the buffer. -/
private def prefixResult (size goal total : Nat) :
    List (Nat × Option ReadFailure) → Nat × Option ReadFailure
  | [] => if total = 0 then (0, some .eof) else (total, some .unexpectedEOF)
  | (offered, failure) :: tail =>
    let sum := total + offered
    if goal ≤ sum then (min sum size, none)
    else match failure with
    | none => prefixResult size goal sum tail
    | some .eof => if sum = 0 then (0, some .eof) else (sum, some .unexpectedEOF)
    | some error => (sum, some error)

def readScriptSpec (size : Nat) (threshold : Int)
    (steps : List (Nat × Option ReadFailure)) : Nat × Option ReadFailure :=
  if threshold ≤ 0 then (0, none)
  else if (size : Int) < threshold then (0, some .shortBuffer)
  else prefixResult size threshold.toNat 0 steps

private def finishRead (goal : Nat) (result : Nat × Option ReadFailure) :
    Nat × Option ReadFailure :=
  if goal ≤ result.1 then (result.1, none)
  else if result.1 > 0 && result.2 == some .eof then (result.1, some .unexpectedEOF)
  else result

private theorem alreadyComplete (size goal n : Nat)
    (steps : List (Nat × Option ReadFailure)) (done : goal ≤ n) :
    readsUntil size goal n steps = (n, none) := by
  cases steps <;> simp [readsUntil, done]

private theorem prefixResult_eq (size goal : Nat) (fits : goal ≤ size)
    (steps : List (Nat × Option ReadFailure)) (n : Nat) (pending : n < goal) :
    finishRead goal (readsUntil size goal n steps) = prefixResult size goal n steps := by
  induction steps generalizing n with
  | nil =>
    by_cases zero : n = 0
    · simp [readsUntil, finishRead, prefixResult, zero, show ¬ goal ≤ 0 by omega]
    · have positive : 0 < n := by omega
      simp [readsUntil, finishRead, prefixResult, Nat.not_le.mpr pending, zero, positive]
  | cons step tail ih =>
    obtain ⟨offered, failure⟩ := step
    have cap : n + min offered (size - n) = min (n + offered) size := by omega
    by_cases done : goal ≤ n + offered
    · have reached : goal ≤ min (n + offered) size := Nat.le_min.mpr ⟨done, fits⟩
      cases failure <;> simp [readsUntil, finishRead, prefixResult, Nat.not_le.mpr pending,
        cap, reached, done, alreadyComplete]
    · have within : n + offered ≤ size := by omega
      have count : n + min offered (size - n) = n + offered := by omega
      cases failure with
      | none =>
        simpa [readsUntil, prefixResult, Nat.not_le.mpr pending, count, done] using
          ih (n + offered) (Nat.lt_of_not_ge done)
      | some error =>
        by_cases zero : n + offered = 0
        · cases error <;> simp [readsUntil, finishRead, prefixResult, Nat.not_le.mpr pending,
            count, zero, show ¬ goal ≤ 0 by omega]
        · have positive : 0 < n + offered := by omega
          cases error <;> simp [readsUntil, finishRead, prefixResult, Nat.not_le.mpr pending,
            count, done, positive, beq_iff_eq] <;> omega

theorem readAtLeast_scriptSpec (size : Nat) (threshold : Int)
    (steps : List (Nat × Option ReadFailure)) :
    readAtLeast size threshold steps = readScriptSpec size threshold steps := by
  by_cases positive : threshold ≤ 0
  · rw [readAtLeast_nonpositive _ _ _ positive]
    simp [readScriptSpec, positive]
  · by_cases short : (size : Int) < threshold
    · rw [readAtLeast_shortBuffer _ _ _ short]
      simp [readScriptSpec, positive, short]
    · have fits : threshold.toNat ≤ size := by omega
      have pending : 0 < threshold.toNat := by omega
      have wrap : readAtLeast size threshold steps =
          finishRead threshold.toNat (readsUntil size threshold.toNat 0 steps) := by
        simp only [readAtLeast, short, ite_false]
        cases readsUntil size threshold.toNat 0 steps <;> rfl
      rw [wrap]
      simpa [readScriptSpec, positive, short] using
        prefixResult_eq size threshold.toNat fits steps 0 pending

theorem readFull_scriptSpec (size : Nat) (steps : List (Nat × Option ReadFailure)) :
    readFull size steps = readScriptSpec size size steps :=
  readAtLeast_scriptSpec size size steps

end GoLean.IO
