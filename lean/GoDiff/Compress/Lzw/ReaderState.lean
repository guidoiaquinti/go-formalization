import GoDiff.Math.Bits.Tuple
import GoLean.Compress.Lzw.ReaderState

open GoLean.Compress.Lzw

def main : IO Unit := runTuple fun row => do
  let op :: args := row | throw (IO.userError "expected operation")
  if op < 4 then
    let [a,b,c,d] := args | throw (IO.userError "expected source, order, width, dirty flag")
    let dirty : ReaderState := ⟨3, 2, 7, 9, 123, 6, 8, 9, 28, 512, 18, "old", 41, 42, 43, 3, 2⟩
    let initial := if d == 1 then dirty else {}
    let s := if op = 0 then newReader a.toNat b c
      else if op = 1 then readerInit initial a.toNat b c
      else if op = 2 then readerReset a.toNat b c else readerClose initial
    let header := s!"{s.source} {s.implementation} {s.literalWidth} {s.width} {s.bits} {s.buffered}"
    let codes := s!"{s.clear} {s.eof} {s.hi} {s.overflow} {s.last}"
    return s!"{header} {codes} {s.prefixMarker} {s.suffixMarker} {s.outputMarker} {s.outputIndex} {s.unread} {s.error}"
  let a :: b :: c :: bytes := args | throw (IO.userError "expected word, count, width, and bytes")
  let read := if op = 4 then readerReadLSB else readerReadMSB
  let s := read a.toNat b.toNat c.toNat (bytes.map Int.toNat)
  return s!"{s.code} {s.bits} {s.buffered} {s.attempts} {if s.failed then "error" else "ok"}"
