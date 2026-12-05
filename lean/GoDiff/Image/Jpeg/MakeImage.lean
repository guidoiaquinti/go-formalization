import GoDiff.Math.Bits.Tuple
import GoLean.Image.Jpeg.MakeImage

open GoLean.Image.Jpeg

def main : IO Unit := runTuple fun row => do
  let [n,w,h,x,y,mh,mv,h0,v0,h1,v1,h2,v2,h3,v3] := row.map Int.toNat
    | throw (IO.userError "expected JPEG allocation inputs")
  let components := (#[(h0,v0),(h1,v1),(h2,v2),(h3,v3)]).extract 0 n
  let p := makeImg ⟨w,h,x,y,mh,mv,components⟩
  return String.intercalate " " <| [p.width,p.height,p.yStride,p.cStride,p.yLength,
    p.cLength,p.blackStride,p.blackLength,p.ratio,p.flex.toNat].map toString
