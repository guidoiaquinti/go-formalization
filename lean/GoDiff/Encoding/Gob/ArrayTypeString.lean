import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Gob.ArrayTypeString

open GoLean.Encoding.Gob

private def names : Array String := #["bool", "int", "uint", "float", "complex", "string", "bytes"]
private def recursive : ArrayDescriptor := ⟨1, "gobArrayDisplayCycle", 2⟩

def main : IO Unit := runTuple fun row => do
  match row with
  | 0 :: leaf :: length :: rest =>
    let some text := names[leaf.toNat]? | throw (IO.userError "unknown scalar leaf")
    let tail := rest.zipIdx.map fun (n, index) => (⟨index + 1, "", n.toNat⟩ : ArrayDescriptor)
    return arrayTypeString ⟨0, "", length.toNat⟩ tail text
  | [1] => return arrayTypeString recursive [recursive] ""
  | [2, length] => return arrayTypeString ⟨0, "", length.toNat⟩ [recursive, recursive] ""
  | [3] =>
    let outer : ArrayDescriptor := ⟨0, "reviewGobArrayOuter", 2⟩
    let inner : ArrayDescriptor := ⟨1, "reviewGobArrayInner", 3⟩
    return arrayTypeString outer [inner, outer] ""
  | _ => throw (IO.userError "expected array descriptor path")
