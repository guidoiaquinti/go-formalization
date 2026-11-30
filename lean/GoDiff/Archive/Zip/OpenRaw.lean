import GoLean.Archive.Zip.OpenRaw
import GoDiff.Math.Bits.Tuple

open GoLean.Archive.Zip

def main : IO Unit := runTuple fun row => do
  let offset :: size :: failure :: raw := row |
    throw (IO.userError "expected header offset, compressed size, failure flag and header")
  let header ← raw.mapM (wordInput 8)
  return match fileOpenRaw offset.toNat size.toNat header (failure == 1) with
  | .ok (start, length) => s!"ok {start} {length}"
  | .error .read => "read 0 0"
  | .error .format => "format 0 0"
