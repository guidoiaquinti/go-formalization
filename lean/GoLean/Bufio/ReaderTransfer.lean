import GoLean.Bufio.ReaderBuffer

namespace GoLean.Bufio

structure ReaderTransfer where
  reader : BufferedReader
  plans : List Nat
  writes : List (List Nat)
  writerTo : Bool
  readerFrom : Bool
  delegateCount : Nat
  delegateError : Nat
  delegated : Nat

/-- Go 1.27.0 src/bufio/bufio.go:562–569. Forward the current unread
slice and advance by the returned count. Panic 3 is a negative write. -/
def readerWriteBuf (s : ReaderTransfer) : Nat × Nat × Nat × ReaderTransfer :=
  let bytes := readerLive s.reader
  let size := bytes.length
  let plan := s.plans.headD 0
  let next := {s with plans := s.plans.drop 1, writes := s.writes ++ [bytes]}
  if plan = 5 then (3, 0, 0, next)
  else
    let (n, err) := match plan with
      | 1 => (min size (max 1 (size/2)), 0)
      | 2 => (size/2, 2)
      | 3 => (size, 2)
      | 4 => (0, 2)
      | _ => (size, 0)
    (0, n, err, {next with reader := {s.reader with r := s.reader.r + n}})

theorem readerWriteBuf_negative (s : ReaderTransfer) (negative : s.plans.head?.getD 0 = 5) :
    (readerWriteBuf s).1 = 3 ∧ (readerWriteBuf s).2.2.2.reader.r = s.reader.r := by
  simp [readerWriteBuf, negative]

private def writeToLoop (s : ReaderTransfer) (total : Nat) :
    Nat → Nat × Nat × Nat × ReaderTransfer
  | 0 => (0, total, 3, s)
  | fuel + 1 =>
    if s.reader.r < s.reader.w then
      let (panic, n, err, next) := readerWriteBuf s
      if panic ≠ 0 then (panic, 0, 0, next)
      else if err ≠ 0 then (0, total+n, err, next)
      else
        let (panic, filled) := readerFill next.reader
        let next := {next with reader := filled}
        if panic ≠ 0 then (panic, 0, 0, next) else writeToLoop next (total+n) fuel
    else
      let (err, next) := readerReadErr s.reader
      (0, total, if err = 1 then 0 else err, {s with reader := next})

/-- Go 1.27.0 src/bufio/bufio.go:515–557. Drain buffered bytes before
considering WriterTo and ReaderFrom dispatch, then use the fill/write loop. -/
def readerWriteTo (s : ReaderTransfer) : Nat × Nat × Nat × ReaderTransfer :=
  let s := {s with reader := {s.reader with lastByte := -1, lastRune := -1}}
  let (panic, n, err, next) :=
    if s.reader.r < s.reader.w then readerWriteBuf s else (0, 0, 0, s)
  if panic ≠ 0 then (panic, 0, 0, next)
  else if err ≠ 0 then (0, n, err, next)
  else if next.writerTo || next.readerFrom then
    (0, n + next.delegateCount, next.delegateError,
      {next with delegated := if next.writerTo then 1 else 2})
  else
    let (panic, filled) := if next.reader.w - next.reader.r < next.reader.buffer.length then
      readerFill next.reader else (0, next.reader)
    let next := {next with reader := filled}
    if panic ≠ 0 then (panic, 0, 0, next)
    else writeToLoop next n (s.reader.buffer.length + s.reader.feed.bytes.length + 2)

theorem readerWriteTo_writerTo_first (s : ReaderTransfer) (empty : s.reader.r = s.reader.w)
    (writerTo : s.writerTo = true) :
    (readerWriteTo s).2.2.2.delegated = 1 := by
  simp [readerWriteTo, empty, writerTo]

end GoLean.Bufio
