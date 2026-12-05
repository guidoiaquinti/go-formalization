import GoDiff.Math.Bits.Tuple
import GoLean.Image.NRGBA64Mutate

open GoLean.Image

private def byteOutput (bytes : List Nat) : String :=
  String.intercalate "," (bytes.map toString)

private def writeOutput (result : RGBAWriteStatus × List Nat) : String :=
  let status := match result.1 with
    | .ok => "ok"
    | .bounds => "bounds"
    | .callback => "callback"
  s!"{status}:{byteOutput result.2}"

def main : IO Unit := runTuple fun row => do
  let width :: x0 :: y0 :: x1 :: y1 :: stride :: len :: x :: y :: u :: v ::
      mode :: c0 :: c1 :: c2 :: c3 :: bytes := row
    | throw (IO.userError "expected RGBA profile")
  let h : RGBAHeader := ⟨⟨pt x0 y0, pt x1 y1⟩, stride⟩
  let p := pt x y
  let r : Rectangle := ⟨p, pt u v⟩
  let backing := bytes.map Int.toNat
  let (r16, g16, b16, a16) := (c0.toNat, c1.toNat, c2.toNat, c3.toNat)
  let input : Color.RGBAInput :=
    if mode == 0 then .sameType (r16, g16, b16, a16)
    else .other (if mode == 2 then none else some (r16, g16, b16, a16))
  let set := nrgba64Set width.toNat h p backing input
  let setRaw := nrgba64SetNRGBA64 width.toNat h p backing [r16, g16, b16, a16]
  let set16 := nrgba64SetRGBA64 width.toNat h p backing r16 g16 b16 a16
  let sub := match nrgba64SubImage width.toNat h len r with
    | none => "bounds"
    | some view => match view.offset with
      | none => "empty"
      | some i =>
        let q := view.bounds
        s!"{q.lower.x} {q.lower.y} {q.upper.x} {q.upper.y} {view.stride} {len - i} {Int.ofNat backing.length - i}:{byteOutput (backing.drop i.toNat)}"
  let opacity := ((nrgba64Opaque width.toNat h (backing.take len.toNat)).map toString).getD "bounds"
  return s!"{set.1}:{writeOutput set.2} | {writeOutput setRaw} | {writeOutput set16} | {sub} | {opacity}"
