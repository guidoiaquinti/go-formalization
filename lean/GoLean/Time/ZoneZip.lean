namespace GoLean.Time

-- Go 1.27.0 src/time/zoneinfo_read.go:403–511.
-- Model a regular file with byte-addressable positioned reads.
inductive ZoneZipResult where
  | missing | corrupt | compressed | data (bytes : List Nat)

private def readAt (file : Array Nat) (offset width : Nat) : Option (Array Nat) :=
  if width == 0 then some #[]
  else if offset ≤ file.size && width ≤ file.size - offset then
    some (file.extract offset (offset + width))
  else none

private def little (bytes : Array Nat) (offset width : Nat) : Nat :=
  if offset + width ≤ bytes.size then
    (List.range width).foldl (fun acc i => acc + bytes[offset + i]! * 256^i) 0
  else 0

private def localPayload (file : Array Nat) (name : List Nat) (method offset size : Nat) :
    ZoneZipResult :=
  match readAt file offset (30 + name.length) with
  | none => .corrupt
  | some header =>
    if little header 0 4 != 0x04034b50 || little header 8 2 != method ||
      little header 26 2 != name.length ||
      (header.extract 30 (30 + name.length)).toList != name then .corrupt
    else
      let start := offset + 30 + name.length + little header 28 2
      match readAt file start size with
      | some data => .data data.toList
      | none => .corrupt

private def scanDirectory (file : Array Nat) (name : List Nat) :
    Nat → Array Nat → ZoneZipResult
  | 0, _ => .missing
  | fuel + 1, buf =>
    if little buf 0 4 != 0x02014b50 then .missing
    else
      let length := little buf 28 2
      let next := 46 + length + little buf 30 2 + little buf 32 2
      if next > buf.size then .corrupt
      else if (buf.extract 46 (46 + length)).toList != name then
        scanDirectory file name fuel (buf.extract next buf.size)
      else
        let method := little buf 10 2
        if method != 0 then .compressed
        else localPayload file name method (little buf 42 4) (little buf 24 4)

def loadTzinfoFromZip (file : Option (Array Nat)) (name : List Nat) : ZoneZipResult :=
  match file with
  | none => .missing
  | some file =>
    if file.size < 22 then .corrupt
    else
      let endRecord := file.extract (file.size - 22) file.size
      if little endRecord 0 4 != 0x06054b50 then .corrupt
      else
        match readAt file (little endRecord 16 4) (little endRecord 12 4) with
        | none => .corrupt
        | some directory => scanDirectory file name (little endRecord 10 2) directory

theorem loadTzinfoFromZip_missing (name : List Nat) :
    loadTzinfoFromZip none name = .missing := rfl

theorem loadTzinfoFromZip_short (file : Array Nat) (name : List Nat) (short : file.size < 22) :
    loadTzinfoFromZip (some file) name = .corrupt := by
  simp [loadTzinfoFromZip, short]

end GoLean.Time
