import GoDiff.Math.Bits.Tuple
import GoLean.Image.Png.Config

open GoLean.Image.Png

private def rgbaText (palette : List Color) : String :=
  String.intercalate "," ((palette.flatMap (fun (r,g,b,a) => [r,g,b,a])).map toString)

def main : IO Unit := runTuple fun row => do
  let width :: stage :: cb :: depth :: signature :: data := row | throw (IO.userError "expected PNG chunk case")
  let input := data.map Int.toNat
  let initial : PNGMetadata := {
    stage := stage.toNat
    header := {cb := cb.toNat, depth := depth.toNat}
    palette := {palette := [(1,2,3,255),(4,5,6,255)]} }
  let (err, used, state) := parseChunk width.toNat initial input true
  let stream := (if signature == 1 then pngSignature else [0,80,78,71,13,10,26,10]) ++ input
  let (config, read, metadata) := decodeConfig width.toNat stream
  let description := metadata.map (fun d => s!"{d.header.width}:{d.header.height}:{rgbaText d.palette.palette}") |>.getD "-"
  return s!"{err}:{used}:{state.stage}:{state.header.cb}:{rgbaText state.palette.palette}|{config}:{read}:{description}|{registeredPNG stream}"
