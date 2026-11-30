import GoLean.Net.Url.ResolvePath
import GoDiff.Math.Bits.Tuple

def main : IO Unit := runTuple fun row => do
  let size :: fields := row | throw (IO.userError "expected base length and path bytes")
  let bytes ← fields.mapM (wordInput 8)
  let result := GoLean.Net.Url.resolvePath (bytes.take size.toNat) (bytes.drop size.toNat)
  return "path:" ++ String.intercalate "," (result.map (toString ∘ BitVec.toNat))
