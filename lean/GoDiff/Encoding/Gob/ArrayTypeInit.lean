import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Gob.ArrayTypeInit

open GoLean.Encoding.Gob

def main : IO Unit := runTuple fun row => do
  let [name, oldId, next, oldElement, oldLength, self, elementId, length] := row
    | throw (IO.userError "expected array initialization profile")
  let names := #["", "array", "Ω"]
  let some descriptorName := names[name.toNat]? | throw (IO.userError "unknown array name")
  let before : ArrayInitDescriptor := ⟨descriptorName, oldId.toNat, oldElement.toNat, oldLength.toNat⟩
  let element := if self = 1 then ArrayInitElement.self else .registered elementId.toNat
  let (result, installed) := arrayTypeInit before next.toNat length.toNat element
  return s!"{result.typeId} {result.elementId} {result.length} {if installed then 1 else 0};{result.name};"
