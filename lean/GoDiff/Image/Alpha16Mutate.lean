import GoDiff.Math.Bits.Tuple
import GoLean.Image.Alpha16Mutate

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
      mode :: alpha :: bytes := row
    | throw (IO.userError "expected Alpha16 profile")
  let h : RGBAHeader := ⟨⟨pt x0 y0, pt x1 y1⟩, stride⟩
  let p := pt x y
  let r : Rectangle := ⟨p, pt u v⟩
  let backing := bytes.map Int.toNat
  let a := alpha.toNat
  let input : Color.Alpha16Input :=
    if mode == 0 then .alpha16 a
    else .other (if mode == 2 then none else some a)
  let set := alpha16Set width.toNat h p len backing input
  let set8 := alpha16SetAlpha16 width.toNat h p len backing a
  let set16 := alpha16SetRGBA64 width.toNat h p len backing a
  let sub := match alpha16SubImage width.toNat h len r with
    | none => "bounds"
    | some view => match view.offset with
      | none => "empty"
      | some i =>
        let q := view.bounds
        s!"{q.lower.x} {q.lower.y} {q.upper.x} {q.upper.y} {view.stride} {len - i} {Int.ofNat backing.length - i}:{byteOutput (backing.drop i.toNat)}"
  let opacity := ((alpha16Opaque width.toNat h (backing.take len.toNat)).map toString).getD "bounds"
  return s!"{set.1}:{writeOutput set.2} | {writeOutput set8} | {writeOutput set16} | {sub} | {opacity}"
