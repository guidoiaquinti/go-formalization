import GoDiff.Math.Bits.Tuple
import GoLean.Image.Jpeg.HuffmanBits

open GoLean.Image.Jpeg

private def code (err : ByteError) : Int :=
  match err with
  | .shortInput => 1
  | .missingStuffing => 2
  | .unreadBuffer => 3

def main : IO Unit := runTuple fun row => do
  let mode :: request :: a :: n :: m :: cursor :: unreadable :: size :: bytes := row
    | throw (IO.userError "expected JPEG Huffman bit input")
  let data := bytes.map Int.toNat
  let input : ByteInput := ⟨(data.take size.toNat).toArray, cursor.toNat, unreadable.toNat, data.drop size.toNat⟩
  let state : HuffmanBits := ⟨input, a.toNat.toUInt32, n.toNat, m.toNat.toUInt32⟩
  let (result, next) : Except ByteError Int × HuffmanBits := match mode with
    | 0 => let (err, after) := ensureNBits state request.toNat
           ((err.map Except.error).getD (.ok 0), after)
    | 1 => let (result, after) := decodeBit state
           (result.map (fun b => if b then 1 else 0), after)
    | 2 => let (result, after) := decodeBits state request.toNat
           (result.map (fun word => Int.ofNat word.toNat), after)
    | _ => receiveExtend state request.toNat
  let (error, value) := match result with
    | .ok value => (0, value)
    | .error err => (code err, 0)
  return String.intercalate " " <|
    [error, value, next.accumulator.toNat, next.count, next.mask.toNat,
     next.input.cursor, next.input.unreadable, next.input.buffer.size,
     next.input.remaining.length].map toString ++ next.input.buffer.toList.map toString
