import GoDiff.Math.Bits.Tuple
import GoLean.Image.Jpeg.Registration

def main : IO Unit := runTuple fun row => do
  let codecs := GoLean.Image.Jpeg.registeredJPEG []
  let input := if row == [-1] then [] else row.map Int.toNat
  let (_, codec) := GoLean.Image.sniff codecs input none
  return match codec with
  | none => "unknown"
  | some c => s!"{c.name}:{c.decode}:{c.config}"
