import GoDiff.Math.Bits.Tuple
import GoLean.Image.YCbCrAccess

open GoLean.Image

private def rectText (r : Rectangle) : String :=
  s!"{r.lower.x} {r.lower.y} {r.upper.x} {r.upper.y}"

private def pixelText (rgb : YCbCrPixel) : String :=
  let (a, b, c) := rgb
  s!"{a} {b} {c}"

def main : IO Unit := runTuple fun row => do
  match row with
  | [0, width, ratio, x0, y0, x1, y1] =>
    let r : Rectangle := ⟨pt x0 y0, pt x1 y1⟩
    let (w, h, cw, ch) := yCbCrSize width.toNat r ratio
    return s!"{w} {h} {cw} {ch}"
  | [1, width, ratio, x0, y0, x1, y1] =>
    let r : Rectangle := ⟨pt x0 y0, pt x1 y1⟩
    return match newYCbCr width.toNat r ratio with
    | none => "size"
    | some a => s!"{rectText a.header.bounds} | {a.header.ratio} {a.header.yStride} {a.header.cStride} | {a.yLength} {a.yLength} {a.cLength} {a.cLength} {a.cLength} {a.cLength} 0"
  | 2 :: width :: ratio :: x0 :: y0 :: x1 :: y1 :: ys :: cs :: x :: y :: yl :: bl :: payload =>
    let p := pt x y
    let header : YCbCrHeader := ⟨⟨pt x0 y0, pt x1 y1⟩, ratio, ys, cs⟩
    let ys := (payload.take yl.toNat).map Int.toNat
    let rest := payload.drop yl.toNat
    let cb := (rest.take bl.toNat).map Int.toNat
    let cr := (rest.drop bl.toNat).map Int.toNat
    let raw := ((yCbCrYCbCrAt width.toNat header p ys cb cr).map pixelText).getD "index"
    let selected := ((yCbCrAt width.toNat header p ys cb cr).map fun (tag, value) =>
      s!"{tag} {pixelText value}").getD "index"
    let rgba := ((yCbCrRGBA64At width.toNat header p ys cb cr).map fun (r, g, b, a) =>
      s!"{r} {g} {b} {a}").getD "index"
    return s!"{yCbCrRatioString ratio} | {rectText (yCbCrBounds header)} | {yCbCrColorModel header} | {yCbCrYOffset width.toNat header p} {yCbCrCOffset width.toNat header p} | {raw} | {selected} | {rgba}"
  | _ => throw (IO.userError "expected YCbCr profile")
