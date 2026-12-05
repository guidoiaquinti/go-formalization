import GoDiff.Math.Bits.Tuple
import GoLean.Bufio.ReaderLines

open GoLean.Bufio

private def showList (data : List Nat) : String :=
  "[" ++ String.intercalate "," (data.map toString) ++ "]"

private def render (s : BufferedReader) : String :=
  s!"{s.r} {s.w} {s.error} {s.lastByte} {s.lastRune} {showList s.buffer} {showList s.feed.calls}"

private def fixtureBytes (length offset profile : Nat) : List Nat :=
  let pattern : Array Nat := #[65, 13, 10, 255, 66, 66, 10, 67, 13, 68, 0, 69, 13, 10, 70, 71]
  (List.range length).map fun i => if profile = 1 then 65 else pattern[(i + offset) % pattern.size]!

def main : IO Unit := runTuple fun row => do
  let [size, r, w, sticky, lastByte, lastRune, delimiter, length, chunk, idle, terminal, bufferStart, sourceStart, profile] := row
    | throw (IO.userError "expected line and fragment fixture")
  let feed : ReaderFeed := ⟨fixtureBytes length.toNat sourceStart.toNat profile.toNat,
    chunk.toNat, idle.toNat, terminal.toNat, []⟩
  let s : BufferedReader := ⟨fixtureBytes size.toNat bufferStart.toNat profile.toNat, r.toNat, w.toNat,
    sticky.toNat, lastByte, lastRune, feed⟩
  let (linePanic, line, isPrefix, lineError, afterLine) := readerReadLine s
  let frag := readerCollectFragments s delimiter.toNat
  let (bytesPanic, bytes, bytesError, afterBytes) := readerReadBytes s delimiter.toNat
  let (stringPanic, string, stringError, afterString) := readerReadString s delimiter.toNat
  return String.intercalate " | " [
    s!"{linePanic} {(line.map showList).getD "nil"} {if isPrefix then 1 else 0} {lineError} {render afterLine}",
    s!"{frag.panic} {String.intercalate "," (frag.full.map showList)} {(frag.final.map showList).getD "nil"} {frag.total} {frag.error} {render frag.state}",
    s!"{bytesPanic} {if bytesPanic = 0 then showList bytes else "nil"} {bytesError} {render afterBytes}",
    s!"{stringPanic} {showList string} {stringError} {render afterString}"]
