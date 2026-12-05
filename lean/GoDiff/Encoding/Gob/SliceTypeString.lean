import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Gob.SliceTypeString

open GoLean.Encoding.Gob

private def leaves : Array String :=
  #["bool", "int", "uint", "float", "complex", "string", "bytes", "[2]string"]

private def self : SliceDescriptor := ⟨10, "gobSliceDisplayCycle"⟩
private def first : SliceDescriptor := ⟨11, "gobSliceDisplayFirst"⟩
private def second : SliceDescriptor := ⟨12, ""⟩
private def outer : SliceDescriptor := ⟨13, ""⟩

def main : IO Unit := runTuple fun row => do
  match row with
  | [0, leaf, depth] =>
    let some text := leaves[leaf.toNat]? | throw (IO.userError "unknown slice element")
    let tail := (List.range (depth.toNat - 1)).map fun index => (⟨index + 1, ""⟩ : SliceDescriptor)
    return sliceTypeString ⟨0, ""⟩ tail text
  | [1] => return sliceTypeString self [self] ""
  | [2] => return sliceTypeString outer [self, self] ""
  | [3] => return sliceTypeString first [second, first] ""
  | [4] => return sliceTypeString outer [first, second, first] ""
  | _ => throw (IO.userError "expected slice descriptor profile")
