import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Gob.NewGobEncoderType

open GoLean.Encoding.Gob

def main : IO Unit := runTuple fun row => do
  let size :: raw := row | throw (IO.userError "expected table length and name bytes")
  let name ← raw.mapM (fun byte => return (← wordInput 8 byte).toNat.toUInt8)
  let table : List LocalEncoderEntry := (List.range size.toNat).map fun i => ⟨i, ⟨[], i⟩⟩
  let (first, afterFirst) := gobNewEncoderType name table
  let (second, afterSecond) := gobNewEncoderType name afterFirst
  let plain := gobEncoderTypeString first.descriptor
  return s!"{first.descriptor.typeId} {second.descriptor.typeId} {afterSecond.length} {(first.identity != second.identity).toNat}" ++
    String.join (plain.map fun b => " " ++ toString b.toNat)
