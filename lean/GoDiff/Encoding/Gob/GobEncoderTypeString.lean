import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Gob.GobEncoderTypeString

open GoLean.Encoding.Gob

def main : IO Unit := runTuple fun row => do
  let id :: input := row | throw (IO.userError "expected encoder descriptor ID and name")
  let descriptor : GobEncoderDisplayDescriptor := ⟨input.map (fun b => b.toNat.toUInt8), id⟩
  let result := gobEncoderTypeString descriptor
  return "bytes" ++ String.join (result.map fun b => " " ++ toString b.toNat)
