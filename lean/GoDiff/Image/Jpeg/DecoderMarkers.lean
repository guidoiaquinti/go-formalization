import GoDiff.Math.Bits.Tuple
import GoLean.Image.Jpeg.DecoderMarkers

open GoLean.Image.Jpeg

def main : IO Unit := runTuple fun row => do
  let mode :: request :: flags :: bytes := row
    | throw (IO.userError "expected JPEG decoder marker")
  let input : ByteInput := ⟨#[], 0, 0, bytes.map Int.toNat⟩
  let state : DecoderMarkers := ⟨⟨input, 0, 0, 0⟩, Array.replicate 12 165, 42,
                                  flags % 2 == 1, flags / 2 == 1, 7⟩
  let (invalid, err, next) := match mode with
    | 0 => processDRI state request.toNat
    | 1 => let (err, next) := processApp0Marker state request.toNat; (false, err, next)
    | _ => let (err, next) := processApp14Marker state request.toNat; (false, err, next)
  let code := if invalid then 2 else if err.isSome then 1 else 0
  let input := next.bits.input
  return String.intercalate " " <|
    [code, next.restartInterval, next.jfif.toNat, next.adobeValid.toNat, next.adobeTransform,
     input.cursor, input.buffer.size, input.remaining.length].map toString ++
    next.scratch.toList.map toString
