import GoDiff.Math.Bits.Tuple
import GoLean.Bufio.ReaderBuffer

open GoLean.Bufio

private def showList (data : List Nat) : String :=
  "[" ++ String.intercalate "," (data.map toString) ++ "]"

private def render (s : BufferedReader) : String :=
  s!"{s.r} {s.w} {s.error} {s.lastByte} {s.lastRune} {showList s.buffer} {showList s.feed.calls}"

def main : IO Unit := runTuple fun row => do
  let [size, r, w, sticky, lastByte, lastRune, n, length, chunk, idle, terminal] := row
    | throw (IO.userError "expected reader buffer and source fixture")
  let feed : ReaderFeed := ⟨(List.range length.toNat).map (· + 128), chunk.toNat, idle.toNat, terminal.toNat, []⟩
  let s : BufferedReader := ⟨List.range size.toNat, r.toNat, w.toNat, sticky.toNat, lastByte, lastRune, feed⟩
  let (fillPanic, filled) := readerFill s
  let (readError, cleared) := readerReadErr s
  let (peekPanic, seen, peekError, peeked) := readerPeek s n
  let (discardPanic, discarded, discardError, afterDiscard) := readerDiscard s n
  return String.intercalate " | " [
    s!"{fillPanic} {render filled}", s!"{readError} {render cleared}",
    s!"{peekPanic} {(seen.map showList).getD "nil"} {peekError} {render peeked}",
    s!"{discardPanic} {discarded} {discardError} {render afterDiscard}"]
