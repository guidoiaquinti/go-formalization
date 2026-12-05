import GoDiff.Math.Bits.Tuple
import GoLean.Image.RGBA64Access

open GoLean.Image

private def rectangleOutput (r : Rectangle) : String :=
  s!"{r.lower.x} {r.lower.y} {r.upper.x} {r.upper.y}"

private def channelsOutput (c : RGBAChannels) : String := s!"{c.r} {c.g} {c.b} {c.a}"

def main : IO Unit := runTuple fun row => do
  match row with
  | [0, width, x0, y0, x1, y1] =>
    let r : Rectangle := ⟨pt x0 y0, pt x1 y1⟩
    return match newRGBA64 width.toNat r with
    | none => "panic"
    | some a => s!"{rectangleOutput a.header.bounds} | {a.header.stride} {a.length} {a.length} {a.fill}"
  | 1 :: width :: x0 :: y0 :: x1 :: y1 :: stride :: x :: y :: bytes =>
    let header : RGBAHeader := ⟨⟨pt x0 y0, pt x1 y1⟩, stride⟩
    let p := pt x y
    let backing := bytes.map Int.toNat
    let c16 := ((rgba64RGBA64At width.toNat header backing p).map channelsOutput).getD "panic"
    let c := ((rgba64At width.toNat header backing p).map fun (tag, c) =>
      s!"{tag} {channelsOutput c}").getD "panic"
    return s!"{rectangleOutput (rgba64Bounds header)} | {rgba64ColorModel header} | {rgba64PixOffset width.toNat header p} | {c16} | {c}"
  | _ => throw (IO.userError "expected RGBA constructor or access profile")
