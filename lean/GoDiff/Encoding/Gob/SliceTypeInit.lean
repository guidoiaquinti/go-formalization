import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Gob.SliceTypeInit

open GoLean.Encoding.Gob

def main : IO Unit := runTuple fun row => do
  let [name, oldId, next, oldElement, self, elementId] := row
    | throw (IO.userError "expected slice initialization profile")
  let names := #["", "slice", "Ω", "[]int", "same as element"]
  let some descriptorName := names[name.toNat]? | throw (IO.userError "unknown slice name")
  let before : SliceInitDescriptor := ⟨descriptorName, oldId.toNat, oldElement.toNat⟩
  let element := if self = 1 then SliceInitElement.self else .other elementId.toNat
  let (result, installed) := sliceTypeInit before next.toNat element
  return s!"{result.typeId} {result.elementId} {installed};{result.name};"
