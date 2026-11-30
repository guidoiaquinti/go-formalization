import GoLean.Archive.Zip.DirectoryRecords
import GoDiff.Math.Bits.Tuple

open GoLean.Archive.Zip

def main : IO Unit := runTuple fun row => do
  let mode :: offset :: error :: present :: input := row |
    throw (IO.userError "expected operation, offset, error, receiver and bytes")
  let bytes := input.map Int.toNat
  if mode == 0 then
    return toString (findSignatureInBlock bytes.toArray)
  if mode == 1 then
    let (read, result, err) := findDirectory64End (BitVec.ofInt 64 offset) bytes error.toNat
    return s!"{(read.map (fun i => s!"20:{i}")).getD "skip"}|{result}|{err}"
  let result := match readDirectory64End (present != 0) bytes error.toNat with
    | .readError code => s!"error:{code}"
    | .format => "format"
    | .nilReceiver => "nil"
    | .fields values => String.intercalate ":" (values.map toString) ++ ":19:original"
  return s!"56:{offset}|{result}"
