import GoDiff.Math.Bits.Tuple
import GoLean.Image.Draw.MaskOver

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
  let [op,w,h,dx,dy,sx,sy,mx,my,dp,sp,mp,seed,same,maskValue,r,g,b,a] :=
    row.map Int.toNat | throw (IO.userError "expected mask profile")
  let bpp := if op = 1 then 1 else if op = 3 && same = 0 then 8 else 4
  let ds := 20+dp
  let ss := if same = 1 then ds else 5*bpp+sp
  let ms := 5+mp
  let sourceStart := if same = 1 then 0 else ds*4+7
  let maskStart := if same = 1 then ds*4+7 else sourceStart+ss*4+7
  let length := maskStart+ms*4
  let initial := (List.range length).toArray.map fun i =>
    (seed + i*73 + i*i*19 + (seed/(i%7+1))) % 256
  let dst : Region := ⟨dy*ds + dx*4,ds,dx,dy⟩
  let src : Region := ⟨sourceStart + sy*ss + sx*bpp,ss,sx,sy⟩
  let mask : Region := ⟨maskStart + my*ms + mx,ms,mx,my⟩
  let initial := if maskValue = 256 then initial else
    (List.range h).foldl (fun row y =>
      (List.range w).foldl (fun state x =>
        state.set! (atPixel mask 1 x y) maskValue) row) initial
  let result := if op = 0 then drawGlyphOver initial dst mask w h r g b a
    else if op = 1 then drawGrayMaskOver initial dst src mask w h
    else if op = 2 then drawRGBAMaskOver initial dst src mask w h (same == 1)
    else drawRGBA64ImageMaskOver initial dst src mask w h (same == 1) fun state x y =>
      let sample (i : Nat) :=
        let offset := atPixel src bpp x y
        if same = 1 then state[offset+i]! * 257
        else state[offset+2*i]! * 256 + state[offset+2*i+1]!
      ((List.range 4).map sample, sample 3)
  return report result dst (w*4) h
