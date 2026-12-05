namespace GoLean.Internal.Saferio

private def readChunk : Nat := 10 * 2^20

/-- Status codes: 0 means success, 1 EOF, 2 unexpected EOF, and 3 another
reader error. Each response supplies a byte count and status. -/
abbrev ReadResponse := Nat × Nat
abbrev ReadCall := Nat × Int

structure DataRead where
  status : Nat
  length : Nat
  calls : List ReadCall

private def readFull (remaining already : Nat) (responses : List ReadResponse) :
    Nat × List ReadCall × List ReadResponse :=
  if remaining = 0 then (0, [], responses)
  else
    match responses with
    | [] => (if already = 0 then 1 else 2, [(remaining, 0)], [])
    | (count, status) :: rest =>
      if count ≥ remaining then (0, [(remaining, 0)], rest)
      else if status ≠ 0 then
        (if status = 1 && already + count > 0 then 2 else status, [(remaining, 0)], rest)
      else
        let (finalStatus, calls, left) := readFull (remaining - count) (already + count) rest
        (finalStatus, (remaining, 0) :: calls, left)

private def streamChunks (fuel remaining initial : Nat) (responses : List ReadResponse) : DataRead :=
  match fuel with
  | 0 => ⟨2, 0, []⟩
  | f + 1 =>
    if remaining = 0 then ⟨0, initial, []⟩
    else
      let request := min remaining readChunk
      let (status, calls, left) := readFull request 0 responses
      if status = 0 then
        let later := streamChunks f (remaining - request) (initial + request) left
        ⟨later.status, later.length, calls ++ later.calls⟩
      else ⟨if status = 1 && initial > 0 then 2 else status, 0, calls⟩

/-- Go 1.27.0 src/internal/saferio/io.go:28–59. Stream responses model
valid Reader byte counts, including short reads and errors. The model
records the returned length, error class, and successive read requests. -/
def readData (width count : Nat) (responses : List ReadResponse) : DataRead :=
  if count ≥ 2^(width-1) then ⟨2, 0, []⟩
  else streamChunks (responses.length + 2) count 0 responses

private def addOffset (offset : Int) (count : Nat) : Int :=
  (offset + Int.ofNat count + 9223372036854775808) % 18446744073709551616 -
    9223372036854775808

private def readAtChunks (fuel remaining initial : Nat) (offset : Int)
    (responses : List ReadResponse) : DataRead :=
  match fuel with
  | 0 => ⟨2, 0, []⟩
  | f + 1 =>
    let request := min remaining readChunk
    let response := responses.headD (0, 1)
    if response.2 ≠ 0 && !(remaining == 0 && response.2 == 1) then
      ⟨response.2, 0, [(request, offset)]⟩
    else if remaining ≤ readChunk then
      ⟨0, initial + request, [(request, offset)]⟩
    else
      let later := readAtChunks f (remaining - request) (initial + request)
        (addOffset offset request) (responses.drop 1)
      ⟨later.status, later.length, (request, offset) :: later.calls⟩

/-- Go 1.27.0 src/internal/saferio/io.go:67–102. ReaderAt responses with
no error are full by contract. A zero-byte call still invokes the reader,
but tolerates EOF. Offset additions use signed int64 wraparound. -/
def readDataAt (width count : Nat) (offset : Int) (responses : List ReadResponse) : DataRead :=
  if count ≥ 2^(width-1) then ⟨2, 0, []⟩
  else readAtChunks (responses.length + 2) count 0 offset responses

/-- The outstanding part of one chunk is requested again after each short
successful response. A terminal response or exhaustion stops that chunk. -/
private def fullChunkSchedule (responses : List ReadResponse) (requested readSoFar : Nat) :
    Nat × List ReadCall × List ReadResponse :=
  match responses with
  | [] =>
    if requested = 0 then (0, [], []) else
      (if readSoFar = 0 then 1 else 2, [(requested, 0)], [])
  | (n, err) :: more =>
    if requested = 0 then (0, [], responses)
    else if requested ≤ n then (0, [(requested, 0)], more)
    else if err = 0 then
      let (status, calls, rest) := fullChunkSchedule more (requested - n) (readSoFar + n)
      (status, (requested, 0) :: calls, rest)
    else
      (if err = 1 ∧ readSoFar + n > 0 then 2 else err, [(requested, 0)], more)

private theorem readFull_schedule (responses : List ReadResponse) (requested readSoFar : Nat) :
    readFull requested readSoFar responses = fullChunkSchedule responses requested readSoFar := by
  induction responses generalizing requested readSoFar with
  | nil => simp [readFull, fullChunkSchedule]
  | cons response rest ih =>
    rcases response with ⟨n, err⟩
    by_cases zero : requested = 0
    · simp [readFull, fullChunkSchedule, zero]
    by_cases full : requested ≤ n
    · simp [readFull, fullChunkSchedule, zero, full]
    by_cases success : err = 0
    · simp [readFull, fullChunkSchedule, zero, full, success, ih]
    · simp [readFull, fullChunkSchedule, zero, full, success, Bool.and_eq_true]

private def scheduledRequest (remaining : Nat) : Nat :=
  if remaining ≤ 10485760 then remaining else 10485760

private theorem min_readChunk_eq_schedule (remaining : Nat) :
    min remaining readChunk = scheduledRequest remaining := by
  by_cases fits : remaining ≤ 10485760
  · simp [readChunk, scheduledRequest, fits, Nat.min_eq_left fits]
  · have bigger : 10485760 ≤ remaining := by omega
    simp [readChunk, scheduledRequest, fits, Nat.min_eq_right bigger]

private def streamSchedule (fuel remaining completed : Nat)
    (responses : List ReadResponse) : DataRead :=
  match fuel with
  | 0 => ⟨2, 0, []⟩
  | f + 1 =>
    if remaining = 0 then ⟨0, completed, []⟩
    else
      let next := scheduledRequest remaining
      let (err, calls, rest) := fullChunkSchedule responses next 0
      if err ≠ 0 then
        ⟨if err = 1 ∧ completed > 0 then 2 else err, 0, calls⟩
      else
        let later := streamSchedule f (remaining - next) (completed + next) rest
        ⟨later.status, later.length, calls ++ later.calls⟩

private theorem streamChunks_schedule (fuel remaining completed : Nat)
    (responses : List ReadResponse) :
    streamChunks fuel remaining completed responses = streamSchedule fuel remaining completed responses := by
  induction fuel generalizing remaining completed responses with
  | zero => rfl
  | succ f ih =>
    simp only [streamChunks, streamSchedule, min_readChunk_eq_schedule, readFull_schedule]
    split <;> try rfl
    rcases fullChunkSchedule responses (scheduledRequest remaining) 0 with ⟨err, calls, rest⟩
    by_cases success : err = 0 <;> simp [success, ih, Bool.and_eq_true]

private theorem addOffset_int64 (offset : Int) (count : Nat) :
    addOffset offset count = (Int64.ofInt (offset + Int.ofNat count)).toInt := by
  rw [Int64.toInt_ofInt]
  simp only [addOffset, Int.bmod, Int64.size]
  split <;> omega

private def positionedSchedule (fuel remaining completed : Nat) (offset : Int)
    (responses : List ReadResponse) : DataRead :=
  match fuel with
  | 0 => ⟨2, 0, []⟩
  | f + 1 =>
    let next := scheduledRequest remaining
    let response := responses.headD (0, 1)
    if response.2 = 0 ∨ (remaining = 0 ∧ response.2 = 1) then
      if remaining ≤ 10485760 then ⟨0, completed + next, [(next, offset)]⟩
      else
        let following := (Int64.ofInt (offset + next)).toInt
        let later := positionedSchedule f (remaining - next) (completed + next) following (responses.drop 1)
        ⟨later.status, later.length, (next, offset) :: later.calls⟩
    else ⟨response.2, 0, [(next, offset)]⟩

private theorem readAtChunks_schedule (fuel remaining completed : Nat) (offset : Int)
    (responses : List ReadResponse) :
    readAtChunks fuel remaining completed offset responses =
      positionedSchedule fuel remaining completed offset responses := by
  induction fuel generalizing remaining completed offset responses with
  | zero => rfl
  | succ f ih =>
    simp only [readAtChunks, positionedSchedule, min_readChunk_eq_schedule, addOffset_int64]
    have chunkEq : readChunk = 10485760 := rfl
    rw [chunkEq]
    by_cases success : (responses.headD (0, 1)).2 = 0
    · simp [-List.headD_eq_head?_getD, success, ih]
    by_cases empty : remaining = 0
    · by_cases eof : (responses.headD (0, 1)).2 = 1 <;>
        simp [-List.headD_eq_head?_getD, success, empty, eof, scheduledRequest]
    · simp [-List.headD_eq_head?_getD, success, empty]

/-- Every request follows the finite schedule with a fixed 10 MiB chunk
and a retry for the unfilled suffix after a short successful response. -/
theorem readData_schedule (width count : Nat) (responses : List ReadResponse) :
    readData width count responses =
      if count < 2^(width-1) then streamSchedule (responses.length + 2) count 0 responses
      else ⟨2, 0, []⟩ := by
  by_cases fits : count < 2^(width-1)
  · simp [readData, fits, Nat.not_le.mpr fits, streamChunks_schedule]
  · simp [readData, fits, Nat.le_of_not_gt fits]

/-- Positioned reads use exact chunk requests and wrap each next offset as
an Int64. An error stops the schedule except EOF on a zero-byte call. -/
theorem readDataAt_schedule (width count : Nat) (offset : Int) (responses : List ReadResponse) :
    readDataAt width count offset responses =
      if count < 2^(width-1) then positionedSchedule (responses.length + 2) count 0 offset responses
      else ⟨2, 0, []⟩ := by
  by_cases fits : count < 2^(width-1)
  · simp [readDataAt, fits, Nat.not_le.mpr fits, readAtChunks_schedule]
  · simp [readDataAt, fits, Nat.le_of_not_gt fits]

theorem readData_rejects (width count : Nat) (responses : List ReadResponse)
    (large : count ≥ 2^(width-1)) : readData width count responses = ⟨2, 0, []⟩ := by
  simp [readData, large]

theorem readData_zero (width : Nat) (responses : List ReadResponse) :
    readData width 0 responses = ⟨0, 0, []⟩ := by
  simp [readData, streamChunks]

theorem readDataAt_rejects (width count : Nat) (offset : Int) (responses : List ReadResponse)
    (large : count ≥ 2^(width-1)) : readDataAt width count offset responses = ⟨2, 0, []⟩ := by
  simp [readDataAt, large]

theorem readDataAt_zeroEOF (width : Nat) (offset : Int) (rest : List ReadResponse) :
    readDataAt width 0 offset ((0, 1) :: rest) = ⟨0, 0, [(0, offset)]⟩ := by
  simp [readDataAt, readAtChunks, readChunk]

theorem readData_afterChunkEOF :
    readData 64 (readChunk + 1) [(readChunk, 0), (0, 1)] =
      ⟨2, 0, [(readChunk, 0), (1, 0)]⟩ := rfl

theorem readDataAt_afterChunkEOF :
    readDataAt 64 (readChunk + 1) (-3) [(readChunk, 0), (0, 1)] =
      ⟨1, 0, [(readChunk, -3), (1, Int.ofNat readChunk - 3)]⟩ := rfl

end GoLean.Internal.Saferio
