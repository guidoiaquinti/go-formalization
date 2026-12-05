import GoDiff.Math.Bits.Tuple
import GoLean.Image.Jpeg.BlockInput

open GoLean.Image.Jpeg

private def hex (data : List Nat) : String :=
  let digits := "0123456789abcdef".toList.toArray
  String.ofList (data.flatMap fun byte => [digits[byte/16]!, digits[byte%16]!])

private def render (pixels : List RGB) : String :=
  hex (pixels.flatMap fun (y,cb,cr) => [y,cb,cr])

def main : IO Unit := runTuple fun row => do
  let [w,h,x,y,seed,subsample,a,b] := row | throw (IO.userError "expected JPEG case")
  let width := w.toNat
  let height := h.toNat
  let geometry := ⟨width,height,x.toNat,y.toNat⟩
  let sample := fun i : Nat => (seed.toNat + 17*i) % 256
  let gray := ((List.range (width*height)).map sample).toArray
  let stride := 4*width+4
  let rgb := ((List.range (stride*height)).map sample).toArray
  let factor := if subsample == 1 then 2 else 1
  let cstride := (width+3+factor-1)/factor - 3/factor
  let cb := ((List.range (width*height+8)).map (fun i => sample (i+1))).toArray
  let cr := ((List.range (width*height+8)).map (fun i => sample (i+2))).toArray
  let blocks := ((List.range 4).map (fun i => ((List.range 64).map (fun j => sample (i*64+j))).toArray)).toArray
  let colors := rgbaToYCbCr geometry stride rgb
  return s!"{div a b}|{hex (grayToY geometry gray)}|{render colors}|{render (yCbCrToYCbCr geometry 3 5 factor factor cstride gray cb cr)}|{hex (scale blocks)}"
