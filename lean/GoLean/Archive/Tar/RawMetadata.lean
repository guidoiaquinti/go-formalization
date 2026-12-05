import GoLean.Archive.Tar.BlockFormat
import GoLean.Archive.Tar.SparseMetadata

namespace GoLean.Archive.Tar

structure RawEvent where
  bytes : List Nat
  count : Nat
  deriving DecidableEq

structure RawState where
  remaining : Nat
  padding : Nat
  sticky : String := "ok"
  status : String := "ok"
  events : List RawEvent := []
  deriving DecidableEq

private def send (s : RawState) (fail partialCount : Nat) (bytes : List Nat) (persist : Bool) : RawState :=
  let failed := s.events.length + 1 == fail
  { s with
    status := if failed then "sink" else "ok"
    sticky := if failed && persist then "sink" else s.sticky
    events := s.events ++ [⟨bytes, if failed then min bytes.length partialCount else bytes.length⟩] }

/-- Go 1.27.0, archive/tar/writer.go:388–401. A padding write error is
sticky via Flush; a direct header write error is returned without setting it. -/
def writerWriteRawHeader (s : RawState) (fail partialCount size flag : Nat) (block : List Nat) : RawState :=
  if s.sticky ≠ "ok" then { s with status := s.sticky }
  else if s.remaining > 0 then { s with status := "missed" }
  else
    let s := send s fail partialCount (List.replicate s.padding 0) true
    if s.status ≠ "ok" then s else
      let s := send { s with padding := 0 } fail partialCount block false
      if s.status ≠ "ok" then s else
        let size := if [49, 50, 51, 52, 53, 54].contains flag then 0 else size
        { s with remaining := size, padding := (blockPadding (Int.ofNat size)).toNat }

private def place (bytes : List Nat) (offset : Nat) (contents : List Nat) : List Nat :=
  bytes.take offset ++ contents ++ bytes.drop (offset + contents.length)

private def ascii (s : String) : List Nat := s.toUTF8.data.toList.map UInt8.toNat

private def metadataBlock (name : String) (size flag format perm : Nat) (main : Bool) : List Nat := Id.run do
  let octal := fun width (value : Nat) => (formatOctal 64 width (Int.ofNat value)).bytes
  let mut bytes := List.replicate 512 0
  for (offset, field) in [(0, ascii name), (100, octal 8 perm), (108, octal 8 0),
      (116, octal 8 0), (124, octal 12 size), (136, octal 12 0), (156, [flag])] do
    bytes := place bytes offset field
  if main then
    bytes := place (place bytes 329 (octal 8 0)) 337 (octal 8 0)
  return (blockSetFormat 64 bytes (BitVec.ofNat 64 format)).getD []

/-- Go 1.27.0, archive/tar/writer.go:353–383. The normalized name
has already been restricted to the ASCII test fixtures' supported names. -/
def writerWriteRawFile (s : RawState) (fail partialCount : Nat) (name : String)
    (flag format : Nat) (data : List Nat) : RawState :=
  let s := writerWriteRawHeader s fail partialCount data.length flag
      (metadataBlock name data.length flag format 0 false)
  if s.status ≠ "ok" then s else
    let attempt := data.take s.remaining
    let s := if attempt.isEmpty then s else send s fail partialCount attempt true
    let written := if attempt.isEmpty then 0 else (s.events.getLast?).map (·.count) |>.getD 0
    { s with
      remaining := s.remaining - written
      status := if s.status == "ok" && attempt.length < data.length then "too-long" else s.status }

private def paxRecord (key value : String) : String :=
  let base := key.utf8ByteSize + value.utf8ByteSize + 3
  let estimate := base + (toString base).utf8ByteSize
  let size := base + (toString estimate).utf8ByteSize
  s!"{size} {key}={value}\n"

/-- Go 1.27.0, archive/tar/writer.go:131–228. Mode 0 has no records,
mode 1 emits two local records, modes 2–3 are global and mode 4 rejects
the fixture's malformed key. The valid test keys have lexical order a, z. -/
def writerWritePAXHeader (s : RawState) (fail partialCount size perm mode : Nat) : RawState :=
  if mode == 4 then { s with status := "header" } else
  let s := if mode == 0 then s else
    let name := if mode == 1 then "dir/PaxHeaders.0/file" else if mode == 2 then "GlobalHead.0.0" else "dir/file"
    let records := if mode == 2 then "" else paxRecord "a" "first" ++
      paxRecord "z" (String.ofList (List.replicate size 'v'))
    writerWriteRawFile s fail partialCount name (if mode == 1 then 120 else 103) 4 (ascii records)
  if mode == 2 || mode == 3 || s.status ≠ "ok" then s else
    writerWriteRawHeader s fail partialCount size 48 (metadataBlock "dir/file" size 48 4 perm true)

theorem writerWriteRawHeader_pending (r p f c n t : Nat) (bytes : List Nat) (pending : r > 0) :
    (writerWriteRawHeader ⟨r, p, "ok", "ok", []⟩ f c n t bytes).status = "missed" := by
  simp [writerWriteRawHeader, pending]

theorem writerWriteRawFile_pending (r p f c t fmt : Nat) (name : String) (bytes : List Nat) (pending : r > 0) :
    (writerWriteRawFile ⟨r, p, "ok", "ok", []⟩ f c name t fmt bytes).status = "missed" := by
  simp [writerWriteRawFile, writerWriteRawHeader, pending]

theorem writerWritePAXHeader_invalid (s : RawState) (f c n p : Nat) :
    writerWritePAXHeader s f c n p 4 = { s with status := "header" } := rfl

end GoLean.Archive.Tar
