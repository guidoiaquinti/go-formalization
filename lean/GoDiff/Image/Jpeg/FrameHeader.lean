import GoDiff.Math.Bits.Tuple
import GoLean.Image.Jpeg.FrameHeader

open GoLean.Image.Jpeg

def main : IO Unit := runTuple fun row => do
  let length :: previous :: bytes := row.map Int.toNat
    | throw (IO.userError "expected JPEG frame header")
  let input : ByteInput := ⟨#[],0,0,bytes⟩
  let source : FrameHeader := ⟨⟨input,0,0,0⟩,Array.replicate 18 165,previous,11,13,0,0,Array.replicate 4 {}⟩
  let (code,next) := processSOF source length
  let input := next.bits.input
  let comps := next.components.toList.flatMap fun c => [c.id,c.quant,c.h,c.v,c.expandH,c.expandV]
  return String.intercalate " " <|
    ([code,next.count,next.width,next.height,next.maxH,next.maxV,input.cursor,input.buffer.size,
      input.remaining.length] ++ next.scratch.toList ++ comps).map toString
