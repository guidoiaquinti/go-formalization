import GoLean.Archive.Zip.FileOpen
import GoDiff.Math.Bits.Tuple

open GoLean.Archive.Zip

def main : IO Unit := runTuple fun row => do
  let offset :: compressed :: uncompressed :: failed :: flagBits :: profile :: raw := row |
    throw (IO.userError "expected offset, sizes, failure, flags, profile, header and name")
  let bytes ← raw.mapM (wordInput 8)
  let flags ← wordInput 16 flagBits
  let method : BitVec 16 := if profile == 0 then 65002 else if profile == 1 then 65000 else 65001
  let localLookup := fun key => if key == 65000 && profile == 1 then some (some 1) else none
  let globalLookup := fun key => if key == 65000 || key == 65001 then some 2 else none
  let result := fileOpen offset.toNat compressed.toNat uncompressed.toNat
    (bytes.take 30) (bytes.drop 30) (failed == 1) flags method localLookup globalLookup
  return match result with
  | .headerError .read => "read"
  | .headerError .format => "format"
  | .directory false => "directory eof"
  | .directory true => "directory format"
  | .algorithmError => "algorithm"
  | .checksumReader callback start size none => s!"checksum {callback} {start} {size} none"
  | .checksumReader callback start size (some (descStart, descSize)) =>
    s!"checksum {callback} {start} {size} {descStart} {descSize}"
