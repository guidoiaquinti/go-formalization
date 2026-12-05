import GoDiff.Math.Bits.Tuple
import GoLean.Image.Jpeg.RawTransfer

open GoLean.Image.Jpeg

private def code (err : ByteError) : Nat :=
  match err with
  | .shortInput => 1
  | .missingStuffing => 2
  | .unreadBuffer => 3

def main : IO Unit := runTuple fun row => do
  let mode :: request :: a :: n :: m :: cursor :: unreadable :: size :: bytes := row
    | throw (IO.userError "expected JPEG raw transfer input")
  let data := bytes.map Int.toNat
  let input : ByteInput := ⟨(data.take size.toNat).toArray, cursor.toNat, unreadable.toNat, data.drop size.toNat⟩
  let state : HuffmanBits := ⟨input, a.toNat.toUInt32, n.toNat, m.toNat.toUInt32⟩
  let (err, output, next) :=
    if mode == 0 then readFull state (Array.replicate request.toNat 165)
    else let (err, next) := ignore state request.toNat
         (err, #[], next)
  return String.intercalate " " <|
    [err.map code |>.getD 0, next.accumulator.toNat, next.count, next.mask.toNat,
     next.input.cursor, next.input.unreadable, next.input.buffer.size,
     next.input.remaining.length].map toString ++
    (next.input.buffer.toList ++ output.toList).map toString
