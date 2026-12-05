import GoDiff.Math.Bits.Tuple
import GoLean.Reflect.FNV1

def main : IO Unit := runTuple fun row => do
  let seed :: raw := row |
    throw (IO.userError "expected initial hash and optional bytes")
  let hash ← wordInput 32 seed
  let bytes ← raw.mapM (wordInput 8)
  return toString (GoLean.Reflect.FNV1.fnv1 hash bytes).toNat
