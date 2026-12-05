import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Gob.MapTypeInit

open GoLean.Encoding.Gob

def main : IO Unit := runTuple fun row => do
  let [name, oldId, next, oldKey, oldElement, keySelf, keyId, elementSelf, elementId] := row
    | throw (IO.userError "expected map initialization profile")
  let names := #["", "map", "Ω", "map[int]string", "same as child"]
  let some descriptorName := names[name.toNat]? | throw (IO.userError "unknown map name")
  let before : MapInitDescriptor := ⟨descriptorName, oldId.toNat, oldKey.toNat, oldElement.toNat⟩
  let key := if keySelf = 1 then MapInitChild.self else .other keyId.toNat
  let element := if elementSelf = 1 then MapInitChild.self else .other elementId.toNat
  let (result, installed) := mapTypeInit before next.toNat key element
  return s!"{result.typeId} {result.keyId} {result.elementId} {if installed then 1 else 0};{result.name};"
