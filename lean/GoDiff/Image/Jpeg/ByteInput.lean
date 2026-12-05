import GoDiff.Math.Bits.Tuple
import GoLean.Image.Jpeg.ByteInput

open GoLean.Image.Jpeg

private def code (err : ByteError) : Nat :=
  match err with
  | .shortInput => 1
  | .missingStuffing => 2
  | .unreadBuffer => 3

def main : IO Unit := runTuple fun row => do
  let mode :: cursor :: unreadable :: size :: bytes := row
    | throw (IO.userError "expected JPEG byte input")
  let data := bytes.map Int.toNat
  let state : ByteInput := ⟨(data.take size.toNat).toArray, cursor.toNat, unreadable.toNat, data.drop size.toNat⟩
  let (result, next) := match mode with
    | 0 => let (err, after) := fill state
           ((err.map Except.error).getD (.ok 0), after)
    | 1 => readByte state
    | _ => readByteStuffedByte state
  let (error, value) := match result with
    | .ok byte => (0, byte)
    | .error err => (code err, 0)
  return String.intercalate " " <|
    [error, value, next.cursor, next.unreadable, next.buffer.size, next.remaining.length].map toString ++
    next.buffer.toList.map toString
