import GoDiff.Math.Bits.Tuple
import GoLean.Image.Png.Encode

open GoLean.Image.Png

private def wire (data : List Nat) : String := String.intercalate "," (data.map toString)

private def render (result : Except String EncodedPNG) : String :=
  match result with
  | .error e => e
  | .ok image => s!"{wire image.metadata}:{wire image.pixels}:{wire image.ending}"

def main : IO Unit := runTuple fun row => do
  let w :: h :: layout :: entries :: mode :: level :: raw := row | throw (IO.userError "expected PNG encode case")
  let palette := (List.range entries.toNat).map fun i =>
    (i, (i+1)%256, (i+2)%256, if mode == 1 && i%2 == 0 then 128 else 255)
  let image : EncodeImage := ⟨w.toNat,h.toNat,layout.toNat,raw.map Int.toNat,palette⟩
  return s!"{render (encode image)}|{render (encoderEncode image level)}"
