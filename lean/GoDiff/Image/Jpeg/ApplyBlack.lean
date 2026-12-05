import GoDiff.Math.Bits.Tuple
import GoLean.Image.Jpeg.ApplyBlack

open GoLean.Image.Jpeg

def main : IO Unit := runTuple fun row => do
  let [valid,t,w,h,ox,oy,hd,vd,flags,seed] := row.map Int.toNat
    | throw (IO.userError "expected JPEG black plane inputs")
  let plane := fun channel =>
    let stride := w + channel + 1
    let samples := ((List.range (stride*h)).map fun i => (seed + i * 17 + channel * 51) % 256).toArray
    ColorPlane.mk samples stride (channel > 0 && flags.testBit (channel-1))
  -- The source image has one shared stride for both chroma planes.
  let cr := { plane 2 with stride := (plane 1).stride }
  let p : BlackInput := ⟨valid == 1,t,w,h,ox,oy,hd,vd,plane 0,plane 1,cr,plane 3⟩
  match applyBlack p with
  | none => return "unsupported"
  | some pixels =>
    let digits := "0123456789abcdef".toList.toArray
    return "cmyk:" ++ String.ofList (pixels.flatMap fun byte => [digits[byte/16]!, digits[byte%16]!])
