import GoDiff.Math.Bits.Tuple
import GoLean.Archive.Zip.CreateHeader

open GoLean.Archive.Zip

private def render (xs : List Nat) := String.intercalate "," (xs.map toString)

def main : IO Unit := runTuple fun row => do
  let [params, rawName, rawComment] := row.splitOn (-2) |
    throw (IO.userError "expected header state, name and comment")
  let [previous, duplicate, compressor, failAt, nonUTF8, longName, extraLength,
       creator, version, flags, method, oldDate, oldTime, c32, u32, c64, u64,
       hasTime, seconds, year, month, day, hour, minute, second] := params |
    throw (IO.userError "expected creation and timestamp state")
  let name := if longName != 0 then List.replicate 65536 120 else rawName.map Int.toNat
  let comment := rawComment.map Int.toNat
  let h : LocalHeader := ⟨name.length, extraLength.toNat, version.toNat, flags.toNat, method.toNat,
    oldTime.toNat, oldDate.toNat, 0x1234, c64.toNat, u64.toNat⟩
  let fields : CreateFields := ⟨h, creator.toNat, c32.toNat, u32.toNat⟩
  let modified := if hasTime == 0 then none else some (seconds, ⟨year, month, day, hour, minute, second⟩)
  let result := createHeader fields name comment (nonUTF8 != 0) modified previous.toNat
    (duplicate != 0) compressor.toNat failAt.toNat
  let f := result.fields
  let h := f.localHeader
  let writes := String.intercalate ";" (result.writes.map fun write =>
    s!"{write.stage}:{write.length}:{render write.bytes}")
  return s!"{result.status}:{result.appended}:{result.writer}:{result.last}:{result.compressorCalls}|{f.creator}:{h.version}:{h.flags}:{h.method}:{h.modifiedDate}:{h.modifiedTime}:{h.extraLength}:{f.compressed32}:{f.uncompressed32}:{h.compressed}:{h.uncompressed}|{render result.extraTail}|{writes}"
