import GoDiff.Math.Bits.Tuple
import GoLean.Image.Gif.FrameLayout

open GoLean.Image.Gif

def main : IO Unit := runTuple fun row => do
  let sw :: sh :: width :: height :: seed :: raw := row | throw (IO.userError "expected dimensions")
  let (result, fields, next) := newImageFromDescriptor sw.toNat sh.toNat (raw.map Int.toNat)
  let frame := match result with
    | .error msg => msg
    | .ok b => s!"ok:{b.left}:{b.top}:{b.width}:{b.height}:{b.width * b.height}"
  let data := (List.range (width.toNat * height.toNat)).map (fun i => (i + seed.toNat) % 256)
  let pixels := uninterlace width.toNat height.toNat data.toArray
  return s!"{frame}|{fields.getD 117}|{next.length}|{String.intercalate "," (pixels.toList.map toString)}"
