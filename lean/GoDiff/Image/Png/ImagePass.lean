import GoDiff.Math.Bits.Tuple
import GoLean.Image.Png.ImagePass

open GoLean.Image.Png

private def render (result : Except String (Option ImagePass)) : String :=
  match result with
  | .error e => e
  | .ok none => "none"
  | .ok (some image) => s!"{image.layout}:{image.width}:{image.height}:{image.paletteSize}:" ++
    String.intercalate "," (image.pixels.toList.map toString)

def main : IO Unit := runTuple fun row => do
  let w :: h :: cb :: depth :: pass :: interlaced :: transparent :: raw := row
    | throw (IO.userError "expected PNG image pass")
  let transparent := if transparent == 1 then some [0,1,0,2,0,3] else none
  let input := raw.map Int.toNat
  let size := if cbPaletted cb then 2 else 0
  let (decoded, rest) := readImagePass w.toNat h.toNat cb.toNat depth.toNat pass.toNat
    (interlaced == 1) false transparent size input
  let (allocated, _) := readImagePass w.toNat h.toNat cb.toNat depth.toNat pass.toNat
    (interlaced == 1) true transparent size input
  let merged := match allocated, decoded with
    | .ok (some dst), .ok (some src) =>
      if interlaced == 1 then render (.ok (some (mergePassInto dst src pass.toNat))) else "-"
    | _, _ => "-"
  return s!"{render decoded}|{rest.length}|{render allocated}|{merged}"
