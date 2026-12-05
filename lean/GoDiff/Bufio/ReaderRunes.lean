import GoDiff.Math.Bits.Tuple
import GoLean.Bufio.ReaderRunes

open GoLean.Bufio

private def showList (data : List Nat) : String :=
  "[" ++ String.intercalate "," (data.map toString) ++ "]"

private def render (s : BufferedReader) : String :=
  s!"{s.r} {s.w} {s.error} {s.lastByte} {s.lastRune} {showList s.buffer} {showList s.feed.calls}"

private def fixtureBytes (length offset : Nat) : List Nat :=
  let pattern : Array Nat := #[65, 194, 162, 226, 130, 172, 240, 159, 146, 169, 255, 224, 128, 237, 160, 128]
  (List.range length).map fun i => pattern[(i + offset) % pattern.size]!

def main : IO Unit := runTuple fun row => do
  let [size, r, w, sticky, lastByte, lastRune, delimiter, length, chunk, idle, terminal, bufferStart, sourceStart] := row
    | throw (IO.userError "expected rune and slice fixture")
  let feed : ReaderFeed := ⟨fixtureBytes length.toNat sourceStart.toNat, chunk.toNat, idle.toNat, terminal.toNat, []⟩
  let s : BufferedReader := ⟨fixtureBytes size.toNat bufferStart.toNat, r.toNat, w.toNat,
    sticky.toNat, lastByte, lastRune, feed⟩
  let (runePanic, rune, width, runeError, afterRune) := readerReadRune s
  let (unreadError, afterUnread) := readerUnreadRune s
  let (slicePanic, line, sliceError, afterSlice) := readerReadSlice s delimiter.toNat
  return String.intercalate " | " [
    s!"{runePanic} {rune} {width} {runeError} {render afterRune}",
    s!"{unreadError} {render afterUnread}",
    s!"{slicePanic} {(line.map showList).getD "nil"} {sliceError} {render afterSlice}"]
