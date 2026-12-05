import GoDiff.Math.Bits.Tuple
import GoLean.Image.Gray16Mutate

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
  if row == [0] then return toString (gray16Opaque none)
  let width :: x0 :: y0 :: x1 :: y1 :: stride :: len :: x :: y :: u :: v ::
      mode :: r :: g :: b :: a :: bytes := row
    | throw (IO.userError "expected Gray16 profile")
  let h : RGBAHeader := ⟨⟨pt x0 y0, pt x1 y1⟩, stride⟩
  let p := pt x y
  let clip : Rectangle := ⟨p, pt u v⟩
  let backing := bytes.map Int.toNat
  let raw := a.toNat
  let input : Color.GrayInput :=
    if mode == 0 then .gray raw
    else .other (if mode == 2 then none else some (r.toNat, g.toNat, b.toNat))
  let set := gray16Set width.toNat h p len backing input
  let set8 := gray16SetGray16 width.toNat h p len backing raw
  let set16 := gray16SetRGBA64 width.toNat h p len backing r.toNat g.toNat b.toNat
  let sub := match gray16SubImage width.toNat h len clip with
    | none => "bounds"
    | some view => match view.offset with
      | none => "empty"
      | some i =>
        let q := view.bounds
        s!"{q.lower.x} {q.lower.y} {q.upper.x} {q.upper.y} {view.stride} {len - i} {Int.ofNat backing.length - i}:{byteOutput (backing.drop i.toNat)}"
  let opacity := gray16Opaque (some h)
  return s!"{set.1}:{writeOutput set.2} | {writeOutput set8} | {writeOutput set16} | {sub} | {opacity}"
