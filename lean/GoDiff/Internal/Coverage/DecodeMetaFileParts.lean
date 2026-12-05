import GoDiff.Math.Bits.Tuple
import GoLean.Internal.Coverage.DecodeMetaFileParts

open GoLean.Internal.Coverage.DecodeMeta

def main : IO Unit := runTuple fun row => do
  let entries :: mode :: gran :: plan :: bytes := row
    | throw (IO.userError "expected header fields and a read")
  let header : FileHeader := ⟨entries.toNat, mode.toNat, gran.toNat,
    (bytes.take 16).map Int.toNat⟩
  let read := if plan = 0 then .ok ((bytes.drop 16).map (BitVec.ofInt 8))
    else .error plan.toNat
  let result := match rdUint64 read with
    | .ok n => s!"ok:{n}"
    | .error e => s!"error:{e}"
  let hash := String.intercalate "," ((fileHash header).map toString)
  return s!"{numPackages header},{counterMode header},{counterGranularity header} :{hash} {result}"
