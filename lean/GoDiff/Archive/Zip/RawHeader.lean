import GoLean.Archive.Zip.RawHeader
import GoDiff.Math.Bits.Tuple

open GoLean.Archive.Zip

private def call (entry : LocalWrite) : String :=
  s!"{entry.stage}:{entry.length}:{String.intercalate "," (entry.bytes.map toString)}"

private def calls (entries : List LocalWrite) : String :=
  String.intercalate ";" (entries.map call)

private def prep (entry : RawPreparation) : String :=
  s!"{entry.status}:{entry.previous}:{entry.closes}"

def main : IO Unit := runTuple fun row => do
  let [mode, nameLen, extraLen, version, flags, method, mtime, mdate, crc, compressed,
    uncompressed, raw, previous, duplicate, failAt, directory, initial, limit] := row.map Int.toNat |
    throw (IO.userError "invalid ZIP local header fixture")
  let h := LocalHeader.mk nameLen extraLen version flags method mtime mdate crc compressed uncompressed
  if mode == 0 then
    let result := writeLocalHeader h (raw != 0) failAt
    return s!"{result.status}|{calls result.calls}"
  if mode == 1 then
    return prep (prepareRawHeader previous (duplicate != 0))
  let result := createRaw h (directory != 0) previous (duplicate != 0) failAt
  let legacy := (result.updatedSizes.map fun (c, u) => s!"{c}:{u}").getD "17:29"
  let entry := if result.appended then s!"{initial}" else "-"
  let final := result.writes.calls.foldl (fun acc w => acc + min limit w.length) initial
  return s!"{prep result.prepared}|{result.writes.status}|{legacy}|{entry}|{result.writer}|{final}|{calls result.writes.calls}"
