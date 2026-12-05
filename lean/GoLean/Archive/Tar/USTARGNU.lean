import GoLean.Archive.Tar.RawMetadata

namespace GoLean.Archive.Tar

structure FormatHeader where
  name : String
  link : String
  size : Nat
  flag : Nat
  uid : Int
  mode : Nat
  atime : Option Int
  ctime : Option Int

private def ascii (s : String) : List Nat := s.toUTF8.data.toList.map UInt8.toNat

private def place (bytes : List Nat) (offset : Nat) (data : List Nat) : List Nat :=
  bytes.take offset ++ data ++ bytes.drop (offset + data.length)

/-- ASCII domain of Go 1.27.0 archive/tar/writer.go:452–470. -/
private def splitPath (name : String) : Option (List Nat × List Nat) := do
  let bytes := ascii name
  let len := bytes.length
  if len ≤ 100 then none else
    let limit := if len > 156 then 156 else if bytes.getLast? == some 47 then len - 1 else len
    let leading := bytes.take limit
    let last := leading.reverse.dropWhile (· != 47)
    if last.isEmpty then none else
      let i := last.length - 1
      if i == 0 || i > 155 || len - i - 1 > 100 || len - i - 1 == 0 then none
      else some (bytes.take i, bytes.drop (i+1))

private def mainBlock (h : FormatHeader) (name leading : List Nat) (gnu : Bool) : List Nat × Bool := Id.run do
  let mut bytes := List.replicate 512 0
  let mut failed := false
  let amount := (if gnu then formatNumeric else formatOctal) 64
  for (offset, width, field) in [(0, 100, name), (157, 100, ascii h.link),
      (265, 32, ascii "owner"), (297, 32, ascii "group"), (345, if gnu then 0 else 155, leading)] do
    if width > 0 then
      let formatted := formatStringField (List.replicate width 0) field 0
      bytes := place bytes offset formatted.bytes
      failed := failed || formatted.errorState != 0
  let base : List (Nat × Nat × Int) :=
    [(100, 8, Int.ofNat h.mode), (108, 8, h.uid), (116, 8, 17), (124, 12, Int.ofNat h.size),
     (136, 12, 42), (329, 8, 0), (337, 8, 0)]
  let fields := if gnu then base ++ (h.atime.toList.map (fun x => (345, 12, x))) ++
    (h.ctime.toList.map (fun x => (357, 12, x))) else base
  for (offset, width, value) in fields do
    let formatted := amount width value
    bytes := place bytes offset formatted.bytes
    failed := failed || formatted.tooLong
  bytes := place bytes 156 [h.flag]
  return ((blockSetFormat 64 bytes (BitVec.ofNat 64 (if gnu then 8 else 2))).getD [], failed)

/-- Direct USTAR writer, Go 1.27.0 archive/tar/writer.go:113–129.
Reports the name left in the mutable Header as well as writer state. -/
def writerWriteUSTARHeader (s : RawState) (fail partialCount : Nat) (h : FormatHeader) :
    List Nat × RawState :=
  let (leading, name) := (splitPath h.name).getD ([], ascii h.name)
  let (block, bad) := mainBlock h name leading false
  (name, if bad then { s with status := "field" }
    else writerWriteRawHeader s fail partialCount h.size h.flag block)

/-- Direct GNU writer, Go 1.27.0 archive/tar/writer.go:232–314.
Long name and link records precede the canonical main header. -/
def writerWriteGNUHeader (s : RawState) (fail partialCount : Nat) (h : FormatHeader) : RawState := Id.run do
  let name := ascii h.name
  let link := ascii h.link
  let mut result := s
  for (value, flag) in [(name, 76), (link, 75)] do
    if value.length > 100 then
      result := writerWriteRawFile result fail partialCount "././@LongLink" flag 8 (value ++ [0])
      if result.status ≠ "ok" then return result
  let (block, _) := mainBlock h name [] true
  return writerWriteRawHeader result fail partialCount h.size h.flag block

theorem writerWriteUSTARHeader_short_name (s : RawState) (f c : Nat) :
    (writerWriteUSTARHeader s f c ⟨"", "", 0, 48, 0, 0, none, none⟩).1 = [] := rfl

theorem writerWriteGNUHeader_pending (r p f c : Nat) (pending : r > 0) :
    (writerWriteGNUHeader ⟨r, p, "ok", "ok", []⟩ f c ⟨"", "", 0, 48, 0, 0, none, none⟩).status =
      "missed" := by
    simp [writerWriteGNUHeader, writerWriteRawHeader, ascii, pending]

end GoLean.Archive.Tar
