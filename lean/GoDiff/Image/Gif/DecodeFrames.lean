import GoDiff.Math.Bits.Tuple
import GoLean.Image.Gif.DecodeFrames

open GoLean.Image.Gif

private def render (bytes : List Nat) : String := String.intercalate "," (bytes.map toString)

private def frame (f : GIFFrame) : String :=
  s!"{f.bounds.left}:{f.bounds.top}:{f.bounds.width}:{f.bounds.height}:{render f.pixels}:{render f.palette.flatten}"

def main : IO Unit := runTuple fun row => do
  let _ :: raw := row | throw (IO.userError "expected GIF bytes")
  let input := raw.map Int.toNat
  let (status, first) := decode input
  let (allStatus, all) := decodeAll input
  let result := all.map (fun d =>
    let frames := d.frames.map (fun f => s!"{frame f}:{f.delay}:{f.disposal}")
    s!"{d.screen.width}:{d.screen.height}:{d.screen.background}:{d.ext.loopCount}:{render d.screen.colors}|" ++
      String.intercalate "/" frames) |>.getD "-"
  return s!"{status}|{(first.map frame).getD "-"}|{allStatus}|{result}"
