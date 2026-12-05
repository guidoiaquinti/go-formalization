import GoDiff.Math.Bits.Tuple
import GoLean.Image.Jpeg.InverseDCT

open GoLean.Image.Jpeg

def main : IO Unit := runTuple fun row => do
  let seed :: mode :: values := row | throw (IO.userError "expected JPEG DCT block")
  let block := (values.map (BitVec.ofInt 32)).toArray
  let buffer := if mode == 0 then idctCols block else if mode == 1 then idctRows block else idct block
  return String.intercalate " " (toString seed :: buffer.toList.map (fun v => toString v.toInt))
