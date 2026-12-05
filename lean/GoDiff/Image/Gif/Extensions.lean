import GoDiff.Math.Bits.Tuple
import GoLean.Image.Gif.Extensions

open GoLean.Image.Gif

private def summary (status : String) (s : ExtensionState) : String :=
  s!"{status}:{s.input.length}:{s.loopCount}:{s.disposal}:{s.delay}:{s.transparent}:{s.hasTransparent}"

def main : IO Unit := runTuple fun row => do
  let transparent :: raw := row | throw (IO.userError "expected initial transparency")
  let input := raw.map Int.toNat
  let start : ExtensionState := {input, hasTransparent := transparent == 1}
  let (control, c) := readGraphicControl start
  let (extension, e) := readExtension start
  let (block, err, remaining) := decoderReadBlock input
  return s!"{summary control c}|{summary extension e}|{err}:{remaining.length}:{String.intercalate "," (block.map toString)}"
