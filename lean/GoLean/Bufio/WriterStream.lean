import GoLean.Bufio.WriterSmall

namespace GoLean.Bufio

private def writeLoop (s : SmallWriter) (input : List Nat) (count : Nat) :
    Nat → Nat × SmallWriter
  | 0 => (count, s)
  | fuel + 1 =>
    if s.error ≠ 0 then (count, s)
    else if input.length ≤ remaining s then
      (count + input.length, {s with data := s.data ++ input})
    else if s.data.isEmpty then
      let (next, written, err) := callWriter s false input
      writeLoop {next with error := err} (input.drop written) (count + written) fuel
    else
      let written := remaining s
      let next := writerFlush {s with data := s.data ++ input.take written}
      writeLoop next (input.drop written) (count + written) fuel

/-- Go 1.27.0 src/bufio/bufio.go:676–698. Large unbuffered writes
are sent directly to the underlying writer. Progressing callback
scripts need at most one continuation per input byte plus a final step. -/
def writerWrite (s : SmallWriter) (input : List Nat) : Nat × SmallWriter :=
  writeLoop s input 0 (input.length + 2)

theorem writerWrite_sticky (s : SmallWriter) (input : List Nat) (h : s.error ≠ 0) :
    writerWrite s input = (0, s) := by
  simp [writerWrite, writeLoop, h]

/-- Go 1.27.0 src/bufio/bufio.go:747–778. The shared loop also
implements WriteRune's small-buffer fallback. -/
def writerWriteString (s : SmallWriter) (input : List Nat) : Nat × SmallWriter :=
  writeStringSmall s input 0 (input.length + 2)

theorem writerWriteString_sticky (s : SmallWriter) (input : List Nat) (h : s.error ≠ 0) :
    writerWriteString s input = (0, s) := by
  simp [writerWriteString, writeStringSmall, h]

structure ScriptedSource where
  bytes : List Nat
  emptyReads : Nat
  terminal : Nat
  requests : List Nat

structure CopyResult where
  writer : SmallWriter
  source : ScriptedSource
  count : Nat
  error : Nat
  delegated : Bool

private def readBatch (s : ScriptedSource) (available : Nat) :
    ScriptedSource × List Nat × Nat :=
  let idle := min 100 s.emptyReads
  let next := {s with
    emptyReads := s.emptyReads - idle
    requests := s.requests ++ List.replicate idle available}
  if idle = 100 then (next, [], 4)
  else
    let delivered := s.bytes.take available
    let rest := s.bytes.drop available
    if delivered.isEmpty && s.terminal = 3 then
      ({next with requests := next.requests ++ List.replicate (100 - idle) available}, [], 4)
    else
      let err := if s.terminal = 0 && delivered.isEmpty then 3
        else if rest.isEmpty && s.terminal = 1 then 3
        else if rest.isEmpty && s.terminal = 2 then 1
        else 0
      ({next with bytes := rest, requests := next.requests ++ [available]}, delivered, err)

private def copyLoop (writer : SmallWriter) (source : ScriptedSource)
    (delegate : Bool) (delegateCount delegateError count : Nat) : Nat → CopyResult
  | 0 => ⟨writer, source, count, 4, false⟩
  | fuel + 1 =>
    let writer := if remaining writer = 0 then writerFlush writer else writer
    if writer.error ≠ 0 then ⟨writer, source, count, writer.error, false⟩
    else if delegate && writer.data.isEmpty then
      ⟨{writer with error := delegateError}, source, count + delegateCount, delegateError, true⟩
    else
      let (source, bytes, err) := readBatch source (remaining writer)
      let writer := {writer with data := writer.data ++ bytes}
      let count := count + bytes.length
      if err = 3 then
        let writer := if remaining writer = 0 then writerFlush writer else writer
        ⟨writer, source, count, writer.error, false⟩
      else if err ≠ 0 then ⟨writer, source, count, err, false⟩
      else copyLoop writer source delegate delegateCount delegateError count fuel

/-- Go 1.27.0 src/bufio/bufio.go:784–827. Model ReaderFrom dispatch,
the 100-empty-read limit, buffered copy, and EOF's full-buffer flush. -/
def writerReadFrom (writer : SmallWriter) (source : ScriptedSource) (delegate : Bool)
    (delegateCount delegateError : Nat) : CopyResult :=
  if writer.error ≠ 0 then ⟨writer, source, 0, writer.error, false⟩
  else copyLoop writer source delegate delegateCount delegateError 0 (source.bytes.length + 2)

theorem writerReadFrom_sticky (writer : SmallWriter) (source : ScriptedSource) (delegate : Bool)
    (count err : Nat) (sticky : writer.error ≠ 0) :
    writerReadFrom writer source delegate count err = ⟨writer, source, 0, writer.error, false⟩ := by
  simp [writerReadFrom, sticky]

end GoLean.Bufio
