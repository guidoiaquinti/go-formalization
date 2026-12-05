namespace GoLean.IO

/-- Go 1.27.0 io/multi.go:127–137. Each input group is either one
ordinary writer or the already flattened contents of a nested writer. -/
def multiWriter (groups : List (List α)) : List α := groups.flatten

theorem multiWriter_appends (first : List α) (rest : List (List α)) :
    multiWriter (first :: rest) = first ++ multiWriter rest := rfl

/-- Observations give the selected method and raw payload. The first
two fields hold the returned count and error (2 is ErrShortWrite). -/
abbrev WriterResult (α : Type) := Nat × Nat × List (Bool × List α)

private def writeAll (bytes : List α) :
    List (Bool × (List α → Nat × Nat)) → WriterResult α
  | [] => (bytes.length, 0, [])
  | (direct, callback) :: rest =>
    let (n, err) := callback bytes
    if err ≠ 0 then (n, err, [(direct, bytes)])
    else if n ≠ bytes.length then (n, 2, [(direct, bytes)])
    else
      let (count, tag, trace) := writeAll bytes rest
      (count, tag, (direct, bytes) :: trace)

/-- Go 1.27.0 io/multi.go:83–95. All delegates receive the byte method. -/
def multiWriterWriteTrace (bytes : List α) (writers : List (List α → Nat × Nat)) :
    WriterResult α :=
  writeAll bytes (writers.map (false, ·))

/-- The result projection when delegate outcomes are already supplied. -/
def multiWriterWrite (length : Nat) (outcomes : List (Nat × Nat)) : Nat × Nat :=
  let (n, err, _) := multiWriterWriteTrace (List.replicate length ()) (outcomes.map fun result _ => result)
  (n, err)

private def dispatchString (writer : Option (List α → Nat × Nat) × (List α → Nat × Nat)) :
    Bool × (List α → Nat × Nat) :=
  match writer.1 with
  | some callback => (true, callback)
  | none => (false, writer.2)

/-- Go 1.27.0 io/multi.go:99–118. Each delegate chooses its string
method if present. The byte view is created lazily in Go. -/
def multiWriterWriteStringTrace (bytes : List α)
    (writers : List (Option (List α → Nat × Nat) × (List α → Nat × Nat))) : WriterResult α :=
  writeAll bytes (writers.map dispatchString)

def multiWriterWriteString (bytes : List α)
    (writers : List (Option (List α → Nat × Nat) × (List α → Nat × Nat))) : Nat × Nat :=
  let (n, err, _) := multiWriterWriteStringTrace bytes writers
  (n, err)

private def writerPrefix (bytes : List α) (outcomes : List (Bool × Nat × Nat)) :
    WriterResult α :=
  let succeeded (entry : Bool × Nat × Nat) := entry.2.1 == bytes.length && entry.2.2 == 0
  let calls := (outcomes.takeWhile succeeded).map fun entry => (entry.1, bytes)
  match (outcomes.dropWhile succeeded).head? with
  | none => (bytes.length, 0, calls)
  | some (direct, n, err) => (n, if err = 0 then 2 else err, calls ++ [(direct, bytes)])

private theorem writeAll_prefix (bytes : List α) (writers : List (Bool × (List α → Nat × Nat))) :
    writeAll bytes writers =
      writerPrefix bytes (writers.map fun (direct, callback) => (direct, callback bytes)) := by
  induction writers with
  | nil => rfl
  | cons writer rest ih =>
    rcases writer with ⟨direct, callback⟩
    cases result : callback bytes with
    | mk n err =>
      by_cases good : n = bytes.length ∧ err = 0
      · simp [writeAll, result, good.1, good.2, writerPrefix] at ih ⊢
        rw [ih]
        split <;> rfl
      · by_cases failed : err = 0
        · have short : n ≠ bytes.length := fun h => good ⟨h, failed⟩
          simp [writeAll, result, writerPrefix, failed, short]
        · simp [writeAll, result, writerPrefix, failed]

/-- Every successful writer before the first failure is visited, followed by
that failing writer when one exists. Their observed method is Write. -/
theorem multiWriterWrite_prefix (bytes : List α) (writers : List (List α → Nat × Nat)) :
    multiWriterWriteTrace bytes writers =
      writerPrefix bytes (writers.map fun write => (false, write bytes)) := by
  simp [multiWriterWriteTrace, writeAll_prefix, List.map_map, Function.comp_def]

theorem multiWriterWrite_result (length : Nat) (outcomes : List (Nat × Nat)) :
    multiWriterWrite length outcomes =
      let (n, err, _) := writerPrefix (List.replicate length ()) (outcomes.map (false, ·))
      (n, err) := by
  simp [multiWriterWrite, multiWriterWrite_prefix, List.map_map, Function.comp_def]

/-- Select the direct string route at each visited delegate independently.
The prefix characterization applies after those choices, with the original
bytes supplied to either method. -/
theorem multiWriterWriteString_prefix (bytes : List α)
    (writers : List (Option (List α → Nat × Nat) × (List α → Nat × Nat))) :
    multiWriterWriteStringTrace bytes writers =
      writerPrefix bytes (writers.map fun (stringWrite, write) =>
        if let some send := stringWrite then (true, send bytes) else (false, write bytes)) := by
  simp only [multiWriterWriteStringTrace, writeAll_prefix, List.map_map, Function.comp_def]
  congr 1
  apply List.map_congr_left
  intro writer _
  rcases writer with ⟨optional, write⟩
  cases optional <;> rfl

theorem multiWriterWriteString_result (bytes : List α)
    (writers : List (Option (List α → Nat × Nat) × (List α → Nat × Nat))) :
    multiWriterWriteString bytes writers =
      let (n, err, _) := writerPrefix bytes (writers.map fun (stringWrite, write) =>
        if let some send := stringWrite then (true, send bytes) else (false, write bytes))
      (n, err) := by
  simp only [multiWriterWriteString, multiWriterWriteString_prefix]

theorem multiWriterWrite_error (length n err : Nat) (rest : List (Nat × Nat))
    (failure : err ≠ 0) : multiWriterWrite length ((n, err) :: rest) = (n, err) := by
  simp [multiWriterWrite_result, writerPrefix, failure]

theorem multiWriterWrite_short (length n : Nat) (rest : List (Nat × Nat))
    (short : n ≠ length) : multiWriterWrite length ((n, 0) :: rest) = (n, 2) := by
  simp [multiWriterWrite_result, writerPrefix, short]

theorem multiWriterWriteString_direct (bytes : List α)
    (stringWrite write : List α → Nat × Nat) :
    multiWriterWriteString bytes [(some stringWrite, write)] =
      multiWriterWrite bytes.length [stringWrite bytes] := by
  rcases result : stringWrite bytes with ⟨n, err⟩
  by_cases failure : err = 0 <;> by_cases full : n = bytes.length <;>
    simp [multiWriterWriteString_result, multiWriterWrite_result, writerPrefix, result, failure, full]

theorem multiWriterWriteString_bytes (bytes : List α) (write : List α → Nat × Nat) :
    multiWriterWriteString bytes [(none, write)] =
      multiWriterWrite bytes.length [write bytes] := by
  rcases result : write bytes with ⟨n, err⟩
  by_cases failure : err = 0 <;> by_cases full : n = bytes.length <;>
    simp [multiWriterWriteString_result, multiWriterWrite_result, writerPrefix, result, failure, full]

end GoLean.IO
