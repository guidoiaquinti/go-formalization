namespace GoLean.IO

structure TeeReaderState (α β : Type) where
  reader : α
  writer : β

/-- Go 1.27.0 io/io.go:618–620. Retains the exact reader and writer
interfaces for the returned wrapper without invoking either endpoint. -/
def teeReader (reader : α) (writer : β) : TeeReaderState α β :=
  ⟨reader, writer⟩

theorem teeReader_reader (reader : α) (writer : β) :
    (teeReader reader writer).reader = reader := rfl

theorem teeReader_writer (reader : α) (writer : β) :
    (teeReader reader writer).writer = writer := rfl

end GoLean.IO

namespace GoLean.IO

/-- Go 1.27.0 io/io.go:627–637. The writer callback receives the
positive count returned by the reader. A write error supersedes both
the read count and its error. -/
def teeReaderRead (n : Nat) (readError : Option α)
    (write : Nat → Nat × Option α) : Nat × Option α :=
  if n = 0 then (n, readError)
  else
    let (written, failure) := write n
    if failure.isSome then (written, failure) else (n, readError)

theorem teeReaderRead_empty (readError : Option α) (write : Nat → Nat × Option α) :
    teeReaderRead 0 readError write = (0, readError) := rfl

theorem teeReaderRead_writeFailure (n written : Nat) (readError : Option α)
    (failure : α) (positive : n ≠ 0) :
    teeReaderRead n readError (fun _ => (written, some failure)) = (written, some failure) := by
  simp [teeReaderRead, positive]

theorem teeReaderRead_writeSuccess (n written : Nat) (readError : Option α) :
    teeReaderRead n readError (fun _ => (written, none)) = (n, readError) := by
  by_cases empty : n = 0 <;> simp [teeReaderRead, empty]

/-- For a positive reader count, an arbitrary writer is called with exactly
that count. The returned read result is replaced only by a write error. -/
theorem teeReaderRead_delegates (n : Nat) (readError : Option α)
    (write : Nat → Nat × Option α) (positive : n ≠ 0) :
    teeReaderRead n readError write =
      match write n with
      | (written, some error) => (written, some error)
      | (_, none) => (n, readError) := by
  simp only [teeReaderRead, positive, ite_false]
  obtain ⟨written, failure⟩ := write n
  cases failure <;> rfl

/-- Specializing the writer to list slices sends precisely the reader's
prefix of the post-read buffer. A zero-byte read skips the writer. -/
theorem teeReaderRead_prefix (buffer : List β) (n : Nat) (readError : Option α)
    (write : List β → Nat × Option α) :
    teeReaderRead n readError (fun count => write (buffer.take count)) =
      if n = 0 then (0, readError) else
        match write (buffer.take n) with
        | (written, some error) => (written, some error)
        | (_, none) => (n, readError) := by
  by_cases empty : n = 0
  · subst n
    simp [teeReaderRead_empty]
  · simpa only [empty, ite_false] using
      teeReaderRead_delegates n readError (fun count => write (buffer.take count)) empty

end GoLean.IO
