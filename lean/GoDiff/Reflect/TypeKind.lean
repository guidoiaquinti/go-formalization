import GoDiff.Math.Bits.Tuple
import GoLean.Reflect.TypeKind

open GoLean.Reflect.TypeKind

def main : IO Unit := runTuple fun row => do
  let [kind, flags] := row | throw (IO.userError "expected kind and flags bytes")
  let storedKind ← wordInput 8 kind
  let storedFlags ← wordInput 8 flags
  return toString (typeKind ⟨storedKind, storedFlags⟩)
