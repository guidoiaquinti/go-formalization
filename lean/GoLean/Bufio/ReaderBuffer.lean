import Init

namespace GoLean.Bufio

structure ReaderFeed where
  bytes : List Nat
  chunk : Nat
  idle : Nat
  terminal : Nat
  calls : List Nat

structure BufferedReader where
  buffer : List Nat
  r : Nat
  w : Nat
  error : Nat
  lastByte : Int
  lastRune : Int
  feed : ReaderFeed

def readerLive (s : BufferedReader) : List Nat :=
  (s.buffer.drop s.r).take (s.w - s.r)

/-- A single scripted read, including zero progress without retries. -/
def readerRequestOnce (s : ReaderFeed) (room : Nat) :
    ReaderFeed × List Nat × Nat × Bool :=
  let next := {s with calls := s.calls ++ [room]}
  if s.idle > 0 then ({next with idle := s.idle - 1}, [], 0, false)
  else
    let bytes := s.bytes.take (min s.chunk room)
    let rest := s.bytes.drop bytes.length
    let err := if s.terminal = 0 && bytes.isEmpty then 1
      else if rest.isEmpty && s.terminal = 1 then 1
      else if rest.isEmpty && s.terminal = 2 then 2
      else 0
    ({next with bytes := rest}, bytes, err, bytes.isEmpty && s.terminal = 4)

private def readerRequest (s : ReaderFeed) (room : Nat) :
    ReaderFeed × List Nat × Nat × Bool :=
  let idle := min s.idle 100
  let next := {s with
    idle := s.idle - idle
    calls := s.calls ++ List.replicate idle room}
  if idle = 100 then (next, [], 3, false)
  else if (s.bytes.isEmpty || min s.chunk room = 0) && s.terminal = 3 then
    ({next with calls := next.calls ++ List.replicate (100 - idle) room}, [], 3, false)
  else readerRequestOnce next room

/-- Go 1.27.0 src/bufio/bufio.go:99–127. Compaction precedes both
the capacity guard and the bounded retrying read. Panic IDs identify
the full-buffer and negative-read cases. -/
def readerFill (s : BufferedReader) : Nat × BufferedReader :=
  let live := readerLive s
  let moved := if s.r = 0 then s else
    {s with buffer := live ++ s.buffer.drop live.length, r := 0, w := live.length}
  if moved.buffer.length ≤ moved.w then (1, moved)
  else
    let (feed, bytes, err, negative) := readerRequest moved.feed (moved.buffer.length - moved.w)
    if negative then (2, {moved with feed := feed})
    else
      (0, {moved with
        buffer := moved.buffer.take moved.w ++ bytes ++ moved.buffer.drop (moved.w + bytes.length)
        w := moved.w + bytes.length
        error := if err = 0 then moved.error else err
        feed := feed})

theorem readerFill_full (s : BufferedReader) (h : s.r = 0) (full : s.buffer.length ≤ s.w) :
    readerFill s = (1, s) := by
  simp [readerFill, h, full]

/-- Go 1.27.0 src/bufio/bufio.go:129–133. Return the saved error and clear it. -/
def readerReadErr (s : BufferedReader) : Nat × BufferedReader :=
  (s.error, {s with error := 0})

theorem readerReadErr_cleared (s : BufferedReader) : (readerReadErr s).2.error = 0 := rfl

private def peekFill (s : BufferedReader) (n : Nat) : Nat → Nat × BufferedReader
  | 0 => (0, s)
  | fuel + 1 =>
    let available := s.w - s.r
    if available < n && available < s.buffer.length && s.error = 0 then
      let (panic, next) := readerFill s
      if panic = 0 then peekFill next n fuel else (panic, next)
    else (0, s)

/-- Go 1.27.0 src/bufio/bufio.go:143–170. Return a lookahead slice
without consuming it. Preserve a pending error for an oversize request. -/
def readerPeek (s : BufferedReader) (n : Int) :
    Nat × Option (List Nat) × Nat × BufferedReader :=
  if n < 0 then (0, none, 4, s)
  else
    let (panic, next) := peekFill {s with lastByte := -1, lastRune := -1} n.toNat (s.buffer.length + 1)
    if panic ≠ 0 then (panic, none, 0, next)
    else if next.buffer.length < n.toNat then (0, some (readerLive next), 5, next)
    else if next.w - next.r < n.toNat then
      let (err, cleared) := readerReadErr next
      (0, some (readerLive next), if err = 0 then 5 else err, cleared)
    else (0, some ((readerLive next).take n.toNat), 0, next)

theorem readerPeek_negative (s : BufferedReader) (n : Int) (h : n < 0) :
    readerPeek s n = (0, none, 4, s) := by simp [readerPeek, h]

private def discardLoop (s : BufferedReader) (remain count : Nat) :
    Nat → Nat × Nat × Nat × BufferedReader
  | 0 => (0, count, 3, s)
  | fuel + 1 =>
    let (panic, next) := if s.r = s.w then readerFill s else (0, s)
    if panic ≠ 0 then (panic, 0, 0, next)
    else
      let skipped := min remain (next.w - next.r)
      let advanced := {next with r := next.r + skipped}
      if skipped = remain then (0, count + skipped, 0, advanced)
      else if advanced.error ≠ 0 then
        let (err, cleared) := readerReadErr advanced
        (0, count + skipped, err, cleared)
      else discardLoop advanced (remain - skipped) (count + skipped) fuel

/-- Go 1.27.0 src/bufio/bufio.go:177–203. The empty-buffer case
fills before reporting any pending error. -/
def readerDiscard (s : BufferedReader) (n : Int) : Nat × Nat × Nat × BufferedReader :=
  if n < 0 then (0, 0, 4, s)
  else if n = 0 then (0, 0, 0, s)
  else discardLoop {s with lastByte := -1, lastRune := -1} n.toNat 0 (n.toNat + 1)

theorem readerDiscard_zero (s : BufferedReader) : readerDiscard s 0 = (0, 0, 0, s) := by
  simp [readerDiscard]

end GoLean.Bufio
