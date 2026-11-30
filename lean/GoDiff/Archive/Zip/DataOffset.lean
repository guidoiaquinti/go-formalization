import GoLean.Archive.Zip.DataOffset
import GoDiff.Math.Bits.Tuple

open GoLean.Archive.Zip

def main : IO Unit := runTuple fun row => do
  let offset :: failure :: raw := row |
    throw (IO.userError "expected header offset, failure flag and header bytes")
  let header ← raw.mapM (wordInput 8)
  let body := match fileFindBodyOffset header (failure == 1) with
    | .ok offset => s!"ok {offset}"
    | .error .read => "read 0"
    | .error .format => "format 0"
  let absolute := match fileDataOffset (BitVec.ofInt 64 offset) header (failure == 1) with
    | .ok offset => s!"ok {offset.toInt}"
    | .error .read => "read 0"
    | .error .format => "format 0"
  return absolute ++ " | " ++ body
