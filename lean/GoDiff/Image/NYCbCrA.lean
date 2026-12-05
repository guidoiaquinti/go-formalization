import GoDiff.Math.Bits.Tuple
import GoLean.Image.NYCbCrA

open GoLean.Image

private def rectText (r : Rectangle) : String :=
  s!"{r.lower.x} {r.lower.y} {r.upper.x} {r.upper.y}"

private def pixelText (rgb : NYCbCrAPixel) : String :=
  let (a, b, c, d) := rgb
  s!"{a} {b} {c} {d}"

private def subText (lengths capacities : List Int) (alpha : Bool) :
    Option PlaneSubview → String
  | none => "bounds"
  | some view =>
    if view.offsets.isEmpty then s!"empty {view.ratio}"
    else
      let spans := (view.offsets.zip (lengths.zip capacities)).map fun (i, l, c) =>
        s!"{l - i} {c - i}"
      let strides := s!"{view.yStride} {view.cStride}" ++ (if alpha then s!" {view.aStride}" else "")
      s!"{rectText view.bounds} {view.ratio} {strides} {String.intercalate " " spans}"

def main : IO Unit := runTuple fun row => do
  match row with
  | [0] => return toString (yCbCrOpaque none)
  | [1, width, ratio, x0, y0, x1, y1] =>
    let r : Rectangle := ⟨pt x0 y0, pt x1 y1⟩
    return match newNYCbCrA width.toNat r ratio with
    | none => "size"
    | some a =>
      s!"{rectText a.header.yCbCr.bounds} {a.header.yCbCr.ratio} {a.header.yCbCr.yStride} {a.header.yCbCr.cStride} {a.header.aStride} | {a.yLength} {a.yLength} {a.cLength} {a.cLength} {a.cLength} {a.cLength} {a.yLength} {a.yLength} 0"
  | 2 :: width :: ratio :: x0 :: y0 :: x1 :: y1 :: ys :: cs :: astr :: x :: y :: u :: v ::
      yl :: bl :: rl :: al :: ac :: payload =>
    let p := pt x y
    let clip : Rectangle := ⟨p, pt u v⟩
    let h : NYCbCrAHeader := ⟨⟨⟨pt x0 y0, pt x1 y1⟩, ratio, ys, cs⟩, astr⟩
    let yPlane := (payload.take yl.toNat).map Int.toNat
    let first := payload.drop yl.toNat
    let cb := (first.take bl.toNat).map Int.toNat
    let second := first.drop bl.toNat
    let cr := (second.take rl.toNat).map Int.toNat
    let aBacking := (second.drop rl.toNat).map Int.toNat
    let a := aBacking.take al.toNat
    let raw := ((nYCbCrANYCbCrAAt width.toNat h p yPlane cb cr a).map pixelText).getD "bounds"
    let selected := ((nYCbCrAAt width.toNat h p yPlane cb cr a).map fun (tag, value) =>
      s!"{tag} {pixelText value}").getD "bounds"
    let rgba := ((nYCbCrARGBA64At width.toNat h p yPlane cb cr a).map fun (r, g, b, a) =>
      s!"{r} {g} {b} {a}").getD "bounds"
    let subY := subText [yl, bl, rl] [yl, bl, rl] false (yCbCrSubImage width.toNat h.yCbCr clip yl bl rl)
    let subA := subText [yl, bl, rl, al] [yl, bl, rl, ac] true (nYCbCrASubImage width.toNat h clip yl bl rl al)
    let opaqueA := ((nYCbCrAOpaque width.toNat h aBacking).map toString).getD "bounds"
    return s!"{nYCbCrAColorModel h} | {nYCbCrAAOffset width.toNat h p} | {raw} | {selected} | {rgba} | {subY} | {subA} | {yCbCrOpaque (some h.yCbCr)} | {opaqueA}"
  | _ => throw (IO.userError "expected NYCbCrA profile")
