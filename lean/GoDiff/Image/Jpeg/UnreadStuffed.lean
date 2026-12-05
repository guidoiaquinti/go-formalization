import GoDiff.Math.Bits.Tuple
import GoLean.Image.Jpeg.UnreadStuffed

open GoLean.Image.Jpeg

def main : IO Unit := runTuple fun row => do
  let [i, unreadable, a, n, m] := row | throw (IO.userError "expected JPEG unread state")
  let s := unreadByteStuffedByte ⟨i.toNat, unreadable.toNat, a.toNat.toUInt32, n.toNat, m.toNat.toUInt32⟩
  return s!"{s.cursor} {s.unreadable} {s.accumulator.toNat} {s.count} {s.mask.toNat}"
