import GoDiff.Math.Bits.Tuple
import GoLean.Image.Jpeg.RGBConversion

open GoLean.Image.Jpeg

def main : IO Unit := runTuple fun row => do
  let [h0,h1,h2,v0,v1,v2,w,h,y,vertical,seed] := row.map Int.toNat
    | throw (IO.userError "expected JPEG RGB conversion inputs")
  let stride := w + 2
  let plane := fun bias => ((List.range (stride*h)).map fun i => (seed + i * 17 + bias) % 256).toArray
  let p : RGBPlanes := ⟨w,h,y,vertical,stride,stride,plane 0,plane 51,plane 103⟩
  match convertToRGB ⟨h0,h1,h2,v0,v1,v2⟩ p with
  | none => return "unsupported"
  | some pixels =>
    let digits := "0123456789abcdef".toList.toArray
    return "rgba:" ++ String.ofList (pixels.flatMap fun byte => [digits[byte/16]!, digits[byte%16]!])
