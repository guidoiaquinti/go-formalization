import GoDiff.Math.Bits.Tuple
import GoLean.Archive.Zip.ReaderOpen

open GoLean.Archive.Zip

private def name (bytes : List Int) : EntryName := bytes.map (BitVec.ofInt 8)

def main : IO Unit := runTuple fun row => do
  let query :: entries := (row.takeWhile (· != 257)).splitOn 256 | throw (IO.userError "expected query and archive entries")
  let files ← entries.mapM fun entry => do
    let method :: bytes := entry | throw (IO.userError "expected method and entry name")
    pure (method.toNat, name bytes)
  match readerOpen (files.map Prod.snd) (name query)
      (fun i => (files[i]?.map Prod.fst).getD 0) with
  | .invalid => return "invalid"
  | .missing => return "missing"
  | .file => return "file"
  | .fileError code => return s!"error:{code}"
  | .directory children =>
    return "dir:" ++ String.intercalate ";" (children.map (fun bytes =>
      String.intercalate "," (bytes.map (fun b => toString b.toNat))))
