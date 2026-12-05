import GoDiff.Math.Bits.Tuple
import GoLean.Image.Draw.Convert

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
  let [op,w,h,dx,dy,sx,sy,dp,sp,seed,uniform,r,g,b,a] :=
    row.map Int.toNat | throw (IO.userError "expected conversion profile")
  let bpp := if op = 2 then 1 else 4
  let ds := 20+dp
  let ss := 5*bpp+sp
  let start := ds*4+7
  let length := start+ss*4
  let initial := (List.range length).toArray.map fun i =>
    (seed + i*73 + i*i*19 + (seed/(i%7+1))) % 256
  let dst : Region := ⟨dy*ds + dx*4,ds,dx,dy⟩
  let src : Region := ⟨start + sy*ss + sx*bpp,ss,sx,sy⟩
  let initial := if uniform = 0 then initial else
    (List.range h).foldl (fun acc y =>
      (List.range w).foldl (fun state x =>
        put state (atPixel src bpp x y) ([r,g,b,a].take bpp)) acc) initial
  let result := if op = 0 then drawNRGBAOver initial dst src w h
    else if op = 1 then drawNRGBASrc initial dst src w h
    else if op = 2 then drawGray initial dst src w h
    else drawCMYK initial dst src w h
  return report result dst (w*4) h
