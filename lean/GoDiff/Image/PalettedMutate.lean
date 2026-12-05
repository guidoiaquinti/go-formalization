import GoDiff.Math.Bits.Tuple
import GoLean.Image.PalettedMutate

open GoLean.Image

private def byteOutput (bytes : List Nat) : String :=
  String.intercalate "," (bytes.map toString)

private def statusOutput : RGBAWriteStatus → String
  | .ok => "ok"
  | .bounds => "bounds"
  | .callback => "callback"

private def writeOutput (result : RGBAWriteStatus × List Nat) : String :=
  s!"{statusOutput result.1}:{byteOutput result.2}"

private def colorInput (token : Int) : Color.PaletteRGBA :=
  let v := token.toNat
  let a := if v % 2 == 0 then 65535 else 32768
  let c := BitVec.ofNat 32 (v / 2)
  (c, c, c, BitVec.ofNat 32 a)

def main : IO Unit := runTuple fun row => do
  let width :: x0 :: y0 :: x1 :: y1 :: stride :: len :: x :: y :: u :: v ::
      token :: count :: payload := row
    | throw (IO.userError "expected paletted mutation profile")
  let h : RGBAHeader := ⟨⟨pt x0 y0, pt x1 y1⟩, stride⟩
  let p := pt x y
  let r : Rectangle := ⟨p, pt u v⟩
  let palette := (payload.take count.toNat).map fun t =>
    if t < 0 then none else some (.ok (colorInput t))
  let backing := (payload.drop count.toNat).map Int.toNat
  let query := colorInput token
  let set := palettedSet width.toNat h p len backing
    (if token < 0 then none else some (.ok query)) palette
  let setIndex := palettedSetColorIndex width.toNat h p len backing (token.toNat % 256)
  let set16 := palettedSetRGBA64 width.toNat h p len backing query palette
  let sub := match palettedSubImage width.toNat h len r palette with
    | none => "bounds"
    | some (view, _) => match view.offset with
      | none => "empty"
      | some i =>
        let q := view.bounds
        s!"{q.lower.x} {q.lower.y} {q.upper.x} {q.upper.y} {view.stride} {len - i} {Int.ofNat backing.length - i}:{byteOutput (backing.drop i.toNat)}"
  let opacity := match palettedOpaque width.toNat h backing palette with
    | .ok value => toString value
    | .error status => statusOutput status
  return s!"{writeOutput set} | {writeOutput setIndex} | {writeOutput set16} | {sub} | {opacity}"
