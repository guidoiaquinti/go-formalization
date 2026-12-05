import GoDiff.Math.Bits.Tuple
import GoLean.Image.Png.IDATReader

open GoLean.Image.Png

def main : IO Unit := runTuple fun row => do
  let width :: remaining :: length :: raw := row | throw (IO.userError "expected IDAT reader case")
  let initial : IDATReader := ⟨(raw.take length.toNat).map Int.toNat, remaining.toNat, chunkCRC [73,68,65,84]⟩
  let (rows, _) := (raw.drop length.toNat).foldl (fun (rows, state) count =>
    let (data, err, next) := decoderRead width.toNat count.toNat state
    let rendered := String.intercalate "," (data.map toString)
    (s!"{rendered}:{err}:{next.input.length}:{next.remaining}:{next.crc}" :: rows, next)) (([] : List String), initial)
  return String.intercalate "|" rows.reverse
