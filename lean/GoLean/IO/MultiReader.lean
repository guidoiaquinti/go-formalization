namespace GoLean.IO

/-- Go 1.27.0 io/multi.go:9–11. The sentinel returns EOF without
touching the supplied buffer. -/
def eofReaderRead (buffer : List α) : Nat × Bool × List α := (0, true, buffer)

theorem eofReaderRead_unchanged (buffer : List α) :
    eofReaderRead buffer = (0, true, buffer) := rfl

/-- Go 1.27.0 io/multi.go:73–77. Models the copied reader slice by value. -/
def multiReader (readers : List α) : List α := readers

theorem multiReader_preservesOrder (readers : List α) :
    multiReader readers = readers := rfl

/-- The returned count and status, remaining delegates, and observed replies. -/
abbrev ReaderResult := Nat × Nat × List (Nat × Nat) × List (Nat × Nat)

/-- Go 1.27.0 io/multi.go:17–40. Each input denotes one delegated
result after singleton nesting is flattened. Tag 1 denotes EOF. -/
def multiReaderReadTrace : List (Nat × Nat) → ReaderResult
  | [] => (0, 1, [], [])
  | (n, tag) :: rest =>
    if tag = 1 then
      if n = 0 then
        let (count, err, left, calls) := multiReaderReadTrace rest
        (count, err, left, (n, tag) :: calls)
      else (n, if rest.isEmpty then 1 else 0, rest, [(n, tag)])
    else (n, tag, (n, tag) :: rest, [(n, tag)])

def multiReaderRead (responses : List (Nat × Nat)) : Nat × Nat × Nat :=
  let (n, tag, remaining, _) := multiReaderReadTrace responses
  (n, tag, remaining.length)

private def readerPrefix (responses : List (Nat × Nat)) : ReaderResult :=
  let skip (reply : Nat × Nat) := reply.1 == 0 && reply.2 == 1
  let skipped := responses.takeWhile skip
  match responses.dropWhile skip with
  | [] => (0, 1, [], skipped)
  | (n, tag) :: rest =>
    let calls := skipped ++ [(n, tag)]
    if tag = 1 then
      (n, if rest.isEmpty then 1 else 0, rest, calls)
    else (n, tag, (n, tag) :: rest, calls)

/-- Empty EOF replies form the initial skipped prefix. The next reply is
observed once, and its reader remains active exactly when it was not EOF. -/
theorem multiReaderRead_prefix (responses : List (Nat × Nat)) :
    multiReaderReadTrace responses = readerPrefix responses := by
  induction responses with
  | nil => rfl
  | cons reply rest ih =>
    rcases reply with ⟨n, tag⟩
    by_cases eof : tag = 1
    · by_cases empty : n = 0
      · simp [multiReaderReadTrace, readerPrefix, eof, empty] at ih ⊢
        rw [ih]
        split <;> first | rfl | (split <;> rfl)
      · simp [multiReaderReadTrace, readerPrefix, eof, empty]
    · simp [multiReaderReadTrace, readerPrefix, eof]

theorem multiReaderRead_result (responses : List (Nat × Nat)) :
    multiReaderRead responses =
      let (n, tag, remaining, _) := readerPrefix responses
      (n, tag, remaining.length) := by
  simp only [multiReaderRead, multiReaderRead_prefix]

theorem multiReaderRead_skipsEOF (rest : List (Nat × Nat)) :
    multiReaderRead ((0, 1) :: rest) = multiReaderRead rest := rfl

theorem multiReaderRead_retainsError (n tag : Nat) (rest : List (Nat × Nat))
    (notEOF : tag ≠ 1) :
    multiReaderRead ((n, tag) :: rest) = (n, tag, rest.length + 1) := by
  simp [multiReaderRead, multiReaderReadTrace, notEOF]

end GoLean.IO

namespace GoLean.IO

/-- Go 1.27.0 io/multi.go:48–65. Each delegate supplies its transfer
count and an error tag. The result retains the suffix at the failed reader. -/
def multiReaderWriteToWithBuffer : List (Nat × Nat) → Nat × Nat × Nat
  | [] => (0, 0, 0)
  | (n, tag) :: rest =>
    if tag ≠ 0 then (n, tag, rest.length + 1)
    else
      let (later, failure, remaining) := multiReaderWriteToWithBuffer rest
      (n + later, failure, remaining)

theorem multiReaderWriteToWithBuffer_error (n tag : Nat) (rest : List (Nat × Nat))
    (failure : tag ≠ 0) :
    multiReaderWriteToWithBuffer ((n, tag) :: rest) = (n, tag, rest.length + 1) := by
  simp [multiReaderWriteToWithBuffer, failure]

theorem multiReaderWriteToWithBuffer_successPrefix (counts : List Nat)
    (rest : List (Nat × Nat)) :
    multiReaderWriteToWithBuffer (counts.map (fun n => (n, 0)) ++ rest) =
      let (later, failure, remaining) := multiReaderWriteToWithBuffer rest
      (counts.sum + later, failure, remaining) := by
  induction counts with
  | nil => simp
  | cons n restCounts ih =>
    simp [multiReaderWriteToWithBuffer, ih, Nat.add_assoc]

/-- Go 1.27.0 io/multi.go:44–46. Allocates the standard shared buffer
before invoking the recursive transfer. -/
def multiReaderWriteTo (steps : List (Nat × Nat)) : Nat × Nat × Nat × Nat :=
  let (n, err, remaining) := multiReaderWriteToWithBuffer steps
  (32768, n, err, remaining)

theorem multiReaderWriteTo_buffer (steps : List (Nat × Nat)) :
    (multiReaderWriteTo steps).1 = 32768 := by
  simp [multiReaderWriteTo]

theorem multiReaderWriteTo_result (steps : List (Nat × Nat)) :
    (multiReaderWriteTo steps).2 = multiReaderWriteToWithBuffer steps := by
  rcases h : multiReaderWriteToWithBuffer steps with ⟨n, err, remaining⟩
  simp [multiReaderWriteTo, h]

end GoLean.IO
