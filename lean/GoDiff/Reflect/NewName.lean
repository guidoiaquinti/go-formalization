import GoDiff.Math.Bits.Tuple
import GoLean.Reflect.NewName

open GoLean.Reflect.NewName

def main : IO Unit := runTuple fun row => do
  let exported :: embedded :: size :: raw := row |
    throw (IO.userError "expected flags and name length")
  if size < 0 || raw.length < size.toNat then throw (IO.userError "invalid name length")
  let bytes ← raw.mapM (wordInput 8)
  return match newName (bytes.take size.toNat) (bytes.drop size.toNat) (exported == 1) (embedded == 1) with
  | .error .nameTooLong => "name too long"
  | .error .tagTooLong => "tag too long"
  | .ok encoded => String.intercalate "," (encoded.map (toString ∘ BitVec.toNat))
