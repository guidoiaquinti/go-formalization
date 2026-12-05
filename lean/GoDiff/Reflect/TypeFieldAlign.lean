import GoDiff.Math.Bits.Tuple
import GoLean.Reflect.TypeFieldAlign

open GoLean.Reflect.TypeFieldAlign

def main : IO Unit := runTuple fun row => do
  let [variableAlignment, fieldAlignment] := row |
    throw (IO.userError "expected variable and field alignment bytes")
  let variableByte ← wordInput 8 variableAlignment
  let field ← wordInput 8 fieldAlignment
  return toString (typeFieldAlign ⟨variableByte, field⟩)
