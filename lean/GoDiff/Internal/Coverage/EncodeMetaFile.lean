import GoDiff.Math.Bits.Tuple
import GoLean.Internal.Coverage.EncodeMetaFile

open GoLean.Internal.Coverage.EncodeMeta

private def readBlobs : Nat → List Int → List (List Nat)
  | n+1, size :: rest =>
    (rest.take size.toNat).map Int.toNat :: readBlobs n (rest.drop size.toNat)
  | _, _ => []

def main : IO Unit := runTuple fun row => do
  let file :: mode :: gran :: plan :: cap :: count :: rest := row
    | throw (IO.userError "expected metadata file profile")
  let writer := newFileWriter s!"meta{file}"
  let hash := (rest.take 16).map Int.toNat
  let blobs := readBlobs count.toNat (rest.drop 16)
  let sink := match plan with
    | 1 => Sink.fails cap.toNat "scripted error"
    | 2 => Sink.short cap.toNat
    | _ => Sink.accepts
  let (bytes, err) := writeFile writer hash blobs mode.toNat gran.toNat sink
  return s!"{writer.scratch.length},{writer.table.entries.length} :{String.intercalate "," (bytes.map toString)} {err.getD "-"}"
