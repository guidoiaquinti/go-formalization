import GoDiff.Math.Bits.Tuple
import GoLean.Compress.Lzw.WriterState

open GoLean.Compress.Lzw

def main : IO Unit := runTuple fun row => do
  let [op, a, b, c, d, e] := row | throw (IO.userError "expected six integers")
  if op < 3 then
    let dirty : WriterState := ⟨3, 1, 2, 7, 9, 123, 6, 28, 512, 18, "old", 41⟩
    let s := if op = 0 then newWriter a.toNat b c
      else if op = 1 then writerInit (if d == 1 then dirty else {}) a.toNat b c
      else writerReset a.toNat b c
    let fields := s!"{s.sink} {s.order} {s.implementation} {s.literalWidth} {s.width} {s.bits}"
    return s!"{fields} {s.buffered} {s.hi} {s.overflow} {s.saved} {s.dictionaryMarker} {s.error}"
  let pack := if op = 3 then writerWriteLSB else writerWriteMSB
  let s := pack a.toNat b.toNat c.toNat d.toNat e.toNat
  let bytes := String.intercalate "," (s.attempted.map toString)
  return s!"{s.bits} {s.buffered} [{bytes}] {if s.failed then "error" else "ok"}"
