import GoDiff.Math.Bits.Tuple
import GoLean.Bufio.ReaderBytes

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
  let (readPanic, data, readError, afterRead) := readerRead s n.toNat
  let destination := data ++ List.replicate (n.toNat - data.length) 255
  let (bytePanic, one, byteError, afterByte) := readerReadByte s
  let (unreadError, afterUnread) := readerUnreadByte s
  return String.intercalate " | " [
    s!"{readPanic} {data.length} {readError} {showList destination} {render afterRead}",
    s!"{bytePanic} {one} {byteError} {render afterByte}",
    s!"{unreadError} {render afterUnread}"]
