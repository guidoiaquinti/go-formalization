import GoDiff.Math.Bits.Tuple
import GoLean.Image.PalettedAccess

open GoLean.Image

private def rectangleOutput (r : Rectangle) : String :=
  s!"{r.lower.x} {r.lower.y} {r.upper.x} {r.upper.y}"

private def channelOutput (c : RGBAChannels) : String := s!"{c.r} {c.g} {c.b} {c.a}"

private def entryOutput : PaletteEntry → String
  | .nilColor => "nil"
  | .gray16 y => s!"gray {y}"
  | .rgba64 c => s!"rgba {channelOutput c}"

private def paletteInput (nil : Int) (tokens : List Int) : PaletteView :=
  ⟨tokens.map fun token =>
    if token < 0 then .nilColor
    else
      let x := token.toNat
      if x % 2 == 0 then .gray16 x else .rgba64 ⟨x, 65535 - x, x / 2, 65535⟩, nil == 1⟩

private def paletteOutput (palette : PaletteView) : String :=
  s!"{palette.isNil}:{String.intercalate "," (palette.entries.map entryOutput)}"

def main : IO Unit := runTuple fun row => do
  match row with
  | 0 :: width :: x0 :: y0 :: x1 :: y1 :: nil :: tokens =>
    let r : Rectangle := ⟨pt x0 y0, pt x1 y1⟩
    return match newPaletted width.toNat r (paletteInput nil tokens) with
    | none => "size"
    | some (a, palette) =>
      s!"{rectangleOutput a.header.bounds} | {a.header.stride} {a.length} {a.length} {a.fill} | {paletteOutput palette}"
  | 1 :: width :: x0 :: y0 :: x1 :: y1 :: stride :: x :: y :: nil :: count :: payload =>
    let h : RGBAHeader := ⟨⟨pt x0 y0, pt x1 y1⟩, stride⟩
    let p := pt x y
    let palette := paletteInput nil (payload.take count.toNat)
    let bytes := (payload.drop count.toNat).map Int.toNat
    let index := ((palettedColorIndexAt width.toNat h bytes p).map toString).getD "index"
    let selected := ((palettedAt width.toNat h bytes p palette).map entryOutput).getD "index"
    let rgba := match palettedRGBA64At width.toNat h bytes p palette with
      | .channels c => channelOutput c
      | .indexPanic => "index"
      | .nilPanic => "nil-panic"
    return s!"{rectangleOutput (palettedBounds h)} | {paletteOutput (palettedColorModel palette)} | {palettedPixOffset width.toNat h p} | {index} | {selected} | {rgba}"
  | _ => throw (IO.userError "expected paletted constructor or access profile")
