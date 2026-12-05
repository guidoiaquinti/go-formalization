import GoDiff.Math.Bits.Tuple
import GoLean.Image.CMYKMutate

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
  if row == [0] then return toString (cmykOpaque none)
  let width :: x0 :: y0 :: x1 :: y1 :: stride :: len :: x :: y :: u :: v ::
      mode :: c0 :: c1 :: c2 :: c3 :: bytes := row
    | throw (IO.userError "expected RGBA profile")
  let h : RGBAHeader := ⟨⟨pt x0 y0, pt x1 y1⟩, stride⟩
  let p := pt x y
  let r : Rectangle := ⟨p, pt u v⟩
  let backing := bytes.map Int.toNat
  let (r16, g16, b16, a16) := (c0.toNat, c1.toNat, c2.toNat, c3.toNat)
  let (r8, g8, b8, a8) := (r16 % 256, g16 % 256, b16 % 256, a16 % 256)
  let input : Color.CMYKInput :=
    if mode == 0 then .cmyk (BitVec.ofNat 8 r8, BitVec.ofNat 8 g8, BitVec.ofNat 8 b8, BitVec.ofNat 8 a8)
    else .other (if mode == 2 then none else
      some (BitVec.ofNat 32 r16, BitVec.ofNat 32 g16, BitVec.ofNat 32 b16, BitVec.ofNat 32 a16))
  let set := cmykSet width.toNat h p backing input
  let set8 := cmykSetCMYK width.toNat h p backing [r8, g8, b8, a8]
  let set16 := cmykSetRGBA64 width.toNat h p backing r16 g16 b16
  let sub := match cmykSubImage width.toNat h len r with
    | none => "bounds"
    | some view => match view.offset with
      | none => "empty"
      | some i =>
        let q := view.bounds
        s!"{q.lower.x} {q.lower.y} {q.upper.x} {q.upper.y} {view.stride} {len - i} {Int.ofNat backing.length - i}:{byteOutput (backing.drop i.toNat)}"
  let opacity := cmykOpaque (some h)
  return s!"{set.1}:{writeOutput set.2} | {writeOutput set8} | {writeOutput set16} | {sub} | {opacity}"
