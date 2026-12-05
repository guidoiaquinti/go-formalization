import GoDiff.Math.Bits.Tuple
import GoLean.Internal.Coverage.DecodeMetaBlob

open GoLean.Internal.Coverage.DecodeMeta

private def wire (data : List Nat) : String := ":" ++ String.intercalate "," (data.map toString)

def main : IO Unit := runTuple fun row => do
  let index :: bytes := row | throw (IO.userError "expected index and metadata")
  match newDecoder (bytes.map Int.toNat) with
  | .error reason => return reason
  | .ok d =>
    let summary := s!"{numFuncs d}{wire ((packagePath d).getD [])}{wire ((packageName d).getD [])}{wire ((modulePath d).getD [])}"
    let body := match readFunc d index.toNat with
      | .error reason => reason
      | .ok f => s!"{f.literal}{wire f.name}{wire f.file}{wire f.units}"
    return s!"{summary} {body}"
