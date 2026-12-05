import GoDiff.Math.Bits.Tuple
import GoLean.Image.Gif.EncodeFrames

open GoLean.Image.Gif

private def render (result : String × List Nat) : String :=
  result.1 ++ ":" ++ String.intercalate "," (result.2.map toString)

def main : IO Unit := runTuple fun row => do
  let mode :: left :: top :: width :: height :: seed :: transparency :: delay :: disposal :: _ := row
    | throw (IO.userError "expected encode case")
  let palette : List (PaletteColor × Bool) :=
    [(.rgba 10 20 30, transparency == 0), (.rgba 40 50 60, transparency == 1)]
  let palette := if mode == 4 then [] else palette
  let w := width.toNat
  let h := height.toNat
  let stride := w + if mode == 5 then 2 else 0
  let pixels := (List.range (stride * h)).map fun i => (i + seed.toNat) % 2
  let frame : IndexedFrame := ⟨left, top, w, h, stride, pixels, palette⟩
  let header : HeaderInfo := ⟨8, 8, 0, 2, 2, []⟩
  let frames := if mode == 1 then [] else if mode == 6 then [frame, frame] else [frame]
  let delays := if mode == 2 then [] else frames.map fun _ => delay
  let disposals := if mode == 3 then some [] else some (frames.map fun _ => disposal.toNat)
  let config : GIFEncoding := ⟨header, frames, delays, disposals, false, false⟩
  let all := encodeAll config
  let single := encode frame
  let block := writeImageBlock 8 8 [] false frame delay disposal.toNat
  return s!"{render all}|{render single}|{render block}"
