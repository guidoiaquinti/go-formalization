import GoDiff.Math.Bits.Tuple
import GoLean.Image.Jpeg.IsRGB

def main : IO Unit := runTuple fun row => do
  let [jfif, adobe, transform, r, g, b] := row
    | throw (IO.userError "expected JPEG RGB metadata")
  return toString <| GoLean.Image.Jpeg.isRGB (jfif == 1) (adobe == 1)
    transform.toNat.toUInt8 r.toNat.toUInt8 g.toNat.toUInt8 b.toNat.toUInt8
