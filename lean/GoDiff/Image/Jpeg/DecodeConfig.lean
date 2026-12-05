import GoDiff.Math.Bits.Tuple
import GoLean.Image.Jpeg.DecodeConfig

def main : IO Unit := runTuple fun row => do
  let _ :: data := row | throw (IO.userError "expected JPEG configuration input")
  return match GoLean.Image.Jpeg.decodeConfig (data.map Int.toNat) with
  | .error code => s!"error:{code}"
  | .ok (model,w,h) => s!"{model}:{w}:{h}"
