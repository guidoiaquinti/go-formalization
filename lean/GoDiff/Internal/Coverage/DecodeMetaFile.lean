import GoDiff.Math.Bits.Tuple
import GoLean.Internal.Coverage.DecodeMetaFile

open GoLean.Internal.Coverage.DecodeMeta

private def wire (data : List Nat) : String := ":" ++ String.intercalate "," (data.map toString)

def main : IO Unit := runTuple fun row => do
  let index :: data := row | throw (IO.userError "expected package index and file bytes")
  match newFileReader (data.map Int.toNat) with
  | .error e => return e
  | .ok file =>
    let header := file.header
    let body := match getPackageDecoder file index.toNat with
      | .error e => e
      | .ok (d,payload) => wire ((packagePath d).getD []) ++ wire payload
    return s!"{header.entries},{header.mode},{header.granularity}{wire header.hash} {body}"
