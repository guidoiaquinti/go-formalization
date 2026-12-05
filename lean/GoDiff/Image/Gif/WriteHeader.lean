import GoDiff.Math.Bits.Tuple
import GoLean.Image.Gif.WriteHeader

open GoLean.Image.Gif

def main : IO Unit := runTuple fun row => do
  let [w, h, background, frames, loops, size, missing, failure, prefailed] := row
    | throw (IO.userError "expected screen and sink information")
  let palette := (List.range size.toNat).map fun idx =>
    if Int.ofNat idx == missing then PaletteColor.missing
    else .rgba (idx % 256) ((idx + 17) % 256) ((idx + 31) % 256)
  let result := writeHeader ⟨w, h, background.toNat, frames.toNat, loops, palette⟩
    {failure := failure.toNat, err := prefailed == 1}
  let status := if result.writer.err then "sink" else result.paletteError
  return s!"{status}|{result.globalCount}|{result.writer.calls}|{String.intercalate "," (result.writer.output.map toString)}"
