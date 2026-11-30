import GoDiff.Math.Bits.Tuple
import GoLean.Archive.Zip.DirectoryHeader

open GoLean.Archive.Zip

private def render (bytes : List Nat) := String.intercalate "," (bytes.map toString)

def main : IO Unit := runTuple fun row => do
  let (_, data) := (row.head?, row.drop 1)
  let (err, h) := readDirectoryHeader (data.map Int.toNat).toArray
  return s!"{err}:{h.creator}:{h.reader}:{h.flags}:{h.method}:{h.dosTime}:{h.dosDate}:{h.crc}:{h.compressed}:{h.uncompressed}:{h.compressed64}:{h.uncompressed64}:{h.attributes}:{h.offset}:{h.nonUTF8}:{h.modifiedSeconds}:{h.modifiedNanos}:{h.zoneOffset}:{h.utc}|{render h.name}|{render h.extra}|{render h.comment}"
