import GoDiff.Math.Bits.Tuple
import GoLean.Image.Draw.FillCopy

open GoLean.Image.Draw

private def report (pixels : Pixels) (dst : Region) (rowBytes height : Nat) : String := Id.run do
  let mut digest : UInt64 := 14695981039346656037
  for value in pixels do
    digest := (digest ^^^ value.toUInt64) * 1099511628211
  let rows := (List.range height).map fun row =>
    let start := dst.offset + row*dst.stride
    String.intercalate "," ((pixels.extract start (start+rowBytes)).toList.map toString)
  return s!"{digest.toNat} [{String.intercalate ";" rows}]"

def main : IO Unit := runTuple fun row => do
  let [op, w, h, dx, dy, sx, sy, separate, bpp, dp, sp, seed, r, g, b, a] :=
    row.map Int.toNat | throw (IO.userError "expected fill/copy profile")
  let ds := 5*bpp+dp
  let ss := if separate = 1 then 5*bpp+sp else ds
  let start := if separate = 1 then ds*4+7 else 0
  let length := if separate = 1 then start+ss*4 else ds*4
  let initial := (List.range length).toArray.map fun i =>
    (seed + i*73 + i*i*19 + (seed/(i%7+1))) % 256
  let dst : Region := ⟨dy*ds + dx*bpp,ds,dx,dy⟩
  let src : Region := ⟨start + sy*ss + sx*bpp,ss,sx,sy⟩
  let pixels := if op = 0 then drawFillOver initial dst w h r g b a
    else if op = 1 then drawFillSrc initial dst w h r g b a
    else if op = 2 then drawCopySrc initial dst src (bpp*w) h
    else drawCopyOver initial dst src w h
  return report pixels dst (bpp*w) h
