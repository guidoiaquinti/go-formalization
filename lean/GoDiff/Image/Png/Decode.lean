import GoDiff.Math.Bits.Tuple
import GoLean.Image.Png.Decode

open GoLean.Image.Png

def main : IO Unit := runTuple fun row => do
  let width :: data := row | throw (IO.userError "expected PNG stream")
  match decode width.toNat (data.map Int.toNat) with
  | .error e => return e
  | .ok none => return "none"
  | .ok (some image) => return s!"{image.layout}:{image.width}:{image.height}:{image.paletteSize}:" ++
      String.intercalate "," (image.pixels.toList.map toString)
