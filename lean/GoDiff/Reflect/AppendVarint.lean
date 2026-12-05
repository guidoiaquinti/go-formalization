import GoDiff.Math.Bits.Tuple
import GoLean.Reflect.AppendVarint

open GoLean.Reflect.AppendVarint

private def render (bytes : List (BitVec 8)) : String :=
  String.intercalate "," (bytes.map (toString ∘ BitVec.toNat))

def main : IO Unit := runTuple fun row => do
  let value :: offset :: length :: raw := row |
    throw (IO.userError "expected native word and slice view")
  if offset < 0 || length < 0 || offset.toNat + length.toNat > raw.length then
    throw (IO.userError "invalid slice view")
  let word ← wordInput 64 value
  let bytes ← raw.mapM (wordInput 8)
  let result := appendVarint word length.toNat (bytes.drop offset.toNat)
  return s!"{result.reused}:{render result.output}:{render (bytes.take offset.toNat ++ result.originalBacking)}"
