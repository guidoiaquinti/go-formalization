import GoDiff.Math.Bits.Tuple
import GoLean.Reflect.TypeAlign

open GoLean.Reflect.TypeAlign

def main : IO Unit := runTuple fun row => do
  let [variableAlignment, fieldAlignment] := row |
    throw (IO.userError "expected variable and field alignment bytes")
  let variableByte ← wordInput 8 variableAlignment
  let field ← wordInput 8 fieldAlignment
  return toString (typeAlign ⟨variableByte, field⟩)
