import GoLean.Bufio.ReaderBuffer

namespace GoLean.Bufio

private def recordByte (s : BufferedReader) (bytes : List Nat) : BufferedReader :=
  if bytes.isEmpty then s else {s with lastByte := bytes.getLastD 0, lastRune := -1}

private def copyBuffered (s : BufferedReader) (request : Nat) : List Nat × BufferedReader :=
  let bytes := (readerLive s).take request
  (bytes, recordByte {s with r := s.r + bytes.length} bytes)

/-- Go 1.27.0 src/bufio/bufio.go:216–263. An empty internal buffer
uses one source read, either directly into the destination or via
the internal buffer. Panic IDs agree with Reader.fill. -/
def readerRead (s : BufferedReader) (request : Nat) :
    Nat × List Nat × Nat × BufferedReader :=
  if s.r < s.w then
    let (bytes, next) := copyBuffered s request
    (0, bytes, 0, next)
  else if request = 0 || s.error ≠ 0 then
    let (err, next) := readerReadErr s
    (0, [], err, next)
  else if s.buffer.length ≤ request then
    let (feed, bytes, err, negative) := readerRequestOnce s.feed request
    let next := {s with feed := feed, error := err}
    if negative then (2, [], 0, next)
    else (0, bytes, err, recordByte {next with error := 0} bytes)
  else
    let (feed, bytes, err, negative) := readerRequestOnce s.feed s.buffer.length
    let next := {s with
      feed := feed
      r := 0
      w := bytes.length
      buffer := bytes ++ s.buffer.drop bytes.length
      error := err}
    if negative then (2, [], 0, next)
    else if bytes.isEmpty then (0, [], err, {next with error := 0})
    else
      let (bytes, final) := copyBuffered next request
      (0, bytes, 0, final)

theorem readerRead_emptyRequest_pending (s : BufferedReader) (empty : s.r = s.w) :
    readerRead s 0 = (0, [], s.error, {s with error := 0}) := by
  simp [readerRead, empty, readerReadErr]

private def readByteBuffered (s : BufferedReader) : Nat × Nat × Nat × BufferedReader :=
  let value := s.buffer[s.r]?.getD 0
  (0, value, 0, {s with r := s.r + 1, lastByte := value})

/-- Go 1.27.0 src/bufio/bufio.go:267–279. Disables UnreadRune
and consumes one available byte. A valid fill yields bytes or a pending error. -/
def readerReadByte (s : BufferedReader) : Nat × Nat × Nat × BufferedReader :=
  let s := {s with lastRune := -1}
  if s.r < s.w then readByteBuffered s
  else
    let (panic, next) := if s.error = 0 then readerFill s else (0, s)
    if panic ≠ 0 then (panic, 0, 0, next)
    else if next.r < next.w then readByteBuffered next
    else
      let (err, cleared) := readerReadErr next
      (0, 0, err, cleared)

theorem readerReadByte_buffered (s : BufferedReader) (available : s.r < s.w) :
    (readerReadByte s).2.2.2.r = s.r + 1 := by
  simp [readerReadByte, available, readByteBuffered]

/-- Go 1.27.0 src/bufio/bufio.go:286–301. A successful unread
restores the saved byte and invalidates both unread markers. -/
def readerUnreadByte (s : BufferedReader) : Nat × BufferedReader :=
  if s.lastByte < 0 || (s.r = 0 && s.w > 0) then (6, s)
  else
    let read := s.r - 1
    let write := if s.r = 0 then 1 else s.w
    (0, {s with
      r := read
      w := write
      buffer := s.buffer.take read ++ [s.lastByte.toNat % 256] ++ s.buffer.drop (read+1)
      lastByte := -1
      lastRune := -1})

theorem readerUnreadByte_noPriorByte (s : BufferedReader) (invalid : s.lastByte < 0) :
    readerUnreadByte s = (6, s) := by
  simp [readerUnreadByte, invalid]

end GoLean.Bufio
