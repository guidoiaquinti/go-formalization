import GoDiff.Math.Bits.Tuple
import GoLean.Debug.Dwarf.TypeBasics

open GoLean.Debug.Dwarf

private def bytes (data : List Nat) : String :=
  "[" ++ String.intercalate "," (data.map toString) ++ "]"

def main : IO Unit := runTuple fun row => do
  let size :: bitSize :: bitOffset :: dataBitOffset :: count :: ref :: rawName := row
    | throw (IO.userError "expected DWARF type fixture")
  let common : Common := ⟨BitVec.ofInt 64 size, rawName.map Int.toNat⟩
  let basic : Basic := ⟨common, BitVec.ofInt 64 bitSize, BitVec.ofInt 64 bitOffset, BitVec.ofInt 64 dataBitOffset⟩
  let count := BitVec.ofInt 64 count
  let ref := if ref = 0 then none else some ref.toNat
  let name := basicTypeString basic
  return s!"{(commonTypeCommon ref).getD 0} {(commonTypeSize common).toInt} {(basicTypeBasic ref).getD 0} {bytes name} {bytes (arrayTypeString count name)} {(arrayTypeSize count (fun _ => common.size)).toInt}"
