import GoLean.Bufio.ReaderBuffer
import GoLean.Unicode.Utf8.FullRune
import GoLean.Unicode.Utf8.DecodeRune

namespace GoLean.Bufio

private def runeFill (s : BufferedReader) : Nat → Nat × BufferedReader
  | 0 => (0, s)
  | fuel + 1 =>
    let bytes := readerLive s
    if bytes.length < 4 && !GoLean.Unicode.Utf8.fullRune bytes &&
        s.error = 0 && bytes.length < s.buffer.length then
      let (panic, next) := readerFill s
      if panic = 0 then runeFill next fuel else (panic, next)
    else (0, s)

/-- Go 1.27.0 src/bufio/bufio.go:306–319. Fill only while UTF-8 needs
more bytes and there is available space. Invalid UTF-8 consumes one byte. -/
def readerReadRune (s : BufferedReader) : Nat × Nat × Nat × Nat × BufferedReader :=
  let (panic, filled) := runeFill s 5
  if panic ≠ 0 then (panic, 0, 0, 0, filled)
  else
    let next := {filled with lastRune := -1}
    if next.r = next.w then
      let (err, cleared) := readerReadErr next
      (0, 0, 0, err, cleared)
    else
      let (rune, size) := GoLean.Unicode.Utf8.decodeRune (readerLive next)
      let lastByte := (next.buffer[next.r + size - 1]?).getD 0
      (0, rune, size, 0, {next with r := next.r + size, lastByte := lastByte, lastRune := size})

theorem readerReadRune_emptyPending (s : BufferedReader) (empty : s.r = s.w)
    (pending : s.error ≠ 0) :
    readerReadRune s = (0, 0, 0, s.error, {s with lastRune := -1, error := 0}) := by
  simp [readerReadRune, runeFill, pending, empty, readerReadErr]

/-- Go 1.27.0 src/bufio/bufio.go:325–333. A valid unread rewinds by
the recorded rune width and clears both unread markers. -/
def readerUnreadRune (s : BufferedReader) : Nat × BufferedReader :=
  if s.lastRune < 0 || s.r < s.lastRune.toNat then (7, s)
  else (0, {s with r := s.r - s.lastRune.toNat, lastByte := -1, lastRune := -1})

theorem readerUnreadRune_invalid (s : BufferedReader) (invalid : s.lastRune < 0) :
    readerUnreadRune s = (7, s) := by simp [readerUnreadRune, invalid]

private def recordSlice (s : BufferedReader) (line : List Nat) : BufferedReader :=
  if line.isEmpty then s else {s with lastByte := line.getLastD 0, lastRune := -1}

private def sliceLoop (s : BufferedReader) (delim scanned : Nat) :
    Nat → Nat × Option (List Nat) × Nat × BufferedReader
  | 0 => (0, none, 3, s)
  | fuel + 1 =>
    let live := readerLive s
    match (live.drop scanned).findIdx? (· == delim) with
    | some index =>
      let n := scanned + index + 1
      let line := live.take n
      (0, some line, 0, recordSlice {s with r := s.r + n} line)
    | none =>
      if s.error ≠ 0 then
        let (err, cleared) := readerReadErr {s with r := s.w}
        (0, some live, err, recordSlice cleared live)
      else if s.buffer.length ≤ live.length then
        (0, some s.buffer, 5, recordSlice {s with r := s.w} s.buffer)
      else
        let (panic, next) := readerFill s
        if panic ≠ 0 then (panic, none, 0, next)
        else sliceLoop next delim live.length fuel

/-- Go 1.27.0 src/bufio/bufio.go:348–387. Resume scans after the
previously checked prefix and report pending errors before buffer fullness. -/
def readerReadSlice (s : BufferedReader) (delim : Nat) :
    Nat × Option (List Nat) × Nat × BufferedReader :=
  sliceLoop s delim 0 (s.buffer.length + 2)

theorem readerReadSlice_first (s : BufferedReader) (delim : Nat) (rest : List Nat)
    (head : readerLive s = delim :: rest) :
    readerReadSlice s delim = (0, some [delim], 0,
      {s with r := s.r + 1, lastByte := delim, lastRune := -1}) := by
  simp [readerReadSlice, sliceLoop, head, List.findIdx?, List.findIdx?.go, recordSlice]

end GoLean.Bufio
