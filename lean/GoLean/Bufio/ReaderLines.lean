import GoLean.Bufio.ReaderRunes

namespace GoLean.Bufio

/-- Go 1.27.0 src/bufio/bufio.go:405–438. A full buffer reports a
prefix, and a trailing CR is returned to the buffer. Complete lines
strip LF and the optional preceding CR. -/
def readerReadLine (s : BufferedReader) :
    Nat × Option (List Nat) × Bool × Nat × BufferedReader :=
  let (panic, line, err, next) := readerReadSlice s 10
  let bytes := line.getD []
  if panic ≠ 0 then (panic, none, false, 0, next)
  else if err = 5 then
    if bytes.getLast? = some 13 then
      if next.r = 0 then (3, none, false, 0, next)
      else (0, some (bytes.take (bytes.length-1)), true, 0, {next with r := next.r - 1})
    else (0, line, true, 0, next)
  else if bytes.isEmpty then (0, if err = 0 then line else none, false, err, next)
  else if bytes.getLast? = some 10 then
    let drop := if bytes.length > 1 && bytes[bytes.length-2]? == some 13 then 2 else 1
    (0, some (bytes.take (bytes.length-drop)), false, 0, next)
  else (0, line, false, 0, next)

theorem readerReadLine_fullCR (s next : BufferedReader) (bytes : List Nat)
    (full : readerReadSlice s 10 = (0, some bytes, 5, next))
    (cr : bytes.getLast? = some 13) (positive : next.r ≠ 0) :
    readerReadLine s = (0, some (bytes.take (bytes.length-1)), true, 0,
      {next with r := next.r - 1}) := by
  simp [readerReadLine, full, cr, positive]

structure ReaderFragments where
  panic : Nat
  full : List (List Nat)
  final : Option (List Nat)
  total : Nat
  error : Nat
  state : BufferedReader

private def collectLoop (s : BufferedReader) (delim : Nat) (full : List (List Nat))
    (total : Nat) : Nat → ReaderFragments
  | 0 => ⟨0, full, none, total, 3, s⟩
  | fuel + 1 =>
    let (panic, frag, err, next) := readerReadSlice s delim
    let bytes := frag.getD []
    if panic ≠ 0 then ⟨panic, [], none, 0, 0, next⟩
    else if err = 5 then
      collectLoop next delim (full ++ [bytes]) (total + bytes.length) fuel
    else ⟨0, full, frag, total + bytes.length, err, next⟩

/-- Go 1.27.0 src/bufio/bufio.go:447–469. Keep copied full fragments
in order and the final borrowed fragment separate. Source fixtures are
finite and each full piece consumes bytes. -/
def readerCollectFragments (s : BufferedReader) (delim : Nat) : ReaderFragments :=
  collectLoop s delim [] 0 (s.buffer.length + s.feed.bytes.length + 2)

theorem readerCollectFragments_first (s next : BufferedReader)
    (delim : Nat) (fragment : List Nat) (first : readerReadSlice s delim = (0, some fragment, 0, next)) :
    readerCollectFragments s delim = ⟨0, [], some fragment, fragment.length, 0, next⟩ := by
  simp [readerCollectFragments, collectLoop, first]

private def joinFragments (result : ReaderFragments) : List Nat :=
  result.full.flatten ++ result.final.getD []

/-- Go 1.27.0 src/bufio/bufio.go:478–489. Materialize the collected
pieces in order as an owned byte slice. -/
def readerReadBytes (s : BufferedReader) (delim : Nat) : Nat × List Nat × Nat × BufferedReader :=
  let result := readerCollectFragments s delim
  (result.panic, joinFragments result, result.error, result.state)

theorem readerReadBytes_first (s next : BufferedReader) (delim : Nat) (bytes : List Nat)
    (first : readerReadSlice s delim = (0, some bytes, 0, next)) :
    readerReadBytes s delim = (0, bytes, 0, next) := by
  simp [readerReadBytes, readerCollectFragments_first s next delim bytes first, joinFragments]

/-- Go 1.27.0 src/bufio/bufio.go:498–509. Builder writes preserve all
bytes, including invalid UTF-8. Go strings are represented as byte lists. -/
def readerReadString (s : BufferedReader) (delim : Nat) : Nat × List Nat × Nat × BufferedReader :=
  let result := readerCollectFragments s delim
  (result.panic, joinFragments result, result.error, result.state)

theorem readerReadString_matchesBytes (s : BufferedReader) (delim : Nat) :
    readerReadString s delim = readerReadBytes s delim := rfl

end GoLean.Bufio
