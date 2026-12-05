import GoDiff.Math.Bits.Tuple
import GoLean.Image.RGBAMutate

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
  let channels := [c0.toNat, c1.toNat, c2.toNat, c3.toNat]
  let low := channels.map (· % 256)
  let set := rgbaSet width.toNat h p backing (mode == 0)
    (if mode == 2 then none else some (if mode == 0 then low else channels))
  let set8 := rgbaSetRGBA width.toNat h p backing low
  let set16 := rgbaSetRGBA64 width.toNat h p backing channels
  let sub := match rgbaSubImage width.toNat h len r with
    | none => "bounds"
    | some view => match view.offset with
      | none => "empty"
      | some i =>
        let q := view.bounds
        s!"{q.lower.x} {q.lower.y} {q.upper.x} {q.upper.y} {view.stride} {len - i} {Int.ofNat backing.length - i}:{byteOutput (backing.drop i.toNat)}"
  let opacity := ((rgbaOpaque width.toNat h (backing.take len.toNat)).map toString).getD "bounds"
  return s!"{set.1}:{writeOutput set.2} | {writeOutput set8} | {writeOutput set16} | {sub} | {opacity}"
