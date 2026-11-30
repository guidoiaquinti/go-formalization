import GoLean.Archive.Zip.DirectoryRecords
import GoLean.Archive.Zip.DetectUTF8
import GoLean.Archive.Zip.DOSTime
import GoLean.Archive.Zip.TimeZone

namespace GoLean.Archive.Zip

structure CentralHeader where
  creator : Nat := 0
  reader : Nat := 0
  flags : Nat := 0
  method : Nat := 0
  dosTime : Nat := 0
  dosDate : Nat := 0
  crc : Nat := 0
  compressed : Nat := 0
  uncompressed : Nat := 0
  compressed64 : Nat := 0
  uncompressed64 : Nat := 0
  attributes : Nat := 0
  offset : Int := 0
  name : List Nat := []
  extra : List Nat := []
  comment : List Nat := []
  nonUTF8 : Bool := false
  modifiedSeconds : Int := -62135596800
  modifiedNanos : Int := 0
  zoneOffset : Int := 0
  utc : Bool := true

private def replaceZip64 (h : CentralHeader) (buf : Array Nat) : Nat × CentralHeader := Id.run do
  let max := 0xffffffff
  let mut h := h
  let mut i := 0
  if h.uncompressed == max then
    if buf.size < i + 8 then return (3, h)
    h := {h with uncompressed64 := directoryRecordWord buf i 8}
    i := i + 8
  if h.compressed == max then
    if buf.size < i + 8 then return (3, h)
    h := {h with compressed64 := directoryRecordWord buf i 8}
    i := i + 8
  if h.offset == max then
    if buf.size < i + 8 then return (3, h)
    h := {h with offset := (BitVec.ofNat 64 (directoryRecordWord buf i 8)).toInt}
  return (0, h)

private def ntfsAttributes (buf : Array Nat) (old : Option Int) : Nat → Nat → Option Int
  | 0, _ => old
  | fuel + 1, i =>
    if i + 4 > buf.size then old else
      let tag := directoryRecordWord buf i 2
      let size := directoryRecordWord buf (i + 2) 2
      let j := i + 4
      if j + size > buf.size then old else
        let modified := if tag == 1 && size == 24 then
          let ticks := (BitVec.ofNat 64 (directoryRecordWord buf j 8)).toInt
          some (-11644473600 * 1000000000 + ticks * 100)
        else old
        ntfsAttributes buf modified fuel (j + size)

private def parseCentralExtras (data : Array Nat) :
    Nat → Nat → CentralHeader → Option Int → Nat × CentralHeader × Option Int
  | 0, _, h, modified => (0, h, modified)
  | fuel + 1, i, h, modified =>
    if i + 4 > data.size then (0, h, modified) else
      let tag := directoryRecordWord data i 2
      let size := directoryRecordWord data (i + 2) 2
      let j := i + 4
      if j + size > data.size then (0, h, modified) else
        let field := data.extract j (j + size)
        if tag == 1 then
          let (err, h) := replaceZip64 h field
          if err != 0 then (err, h, modified)
          else parseCentralExtras data fuel (j + size) h modified
        else
          let modified :=
            if tag == 10 && size ≥ 4 then ntfsAttributes field modified field.size 4
            else if (tag == 13 || tag == 0x5855) && size ≥ 8 then
              some (Int.ofNat (directoryRecordWord field 4 4) * 1000000000)
            else if tag == 0x5455 && size ≥ 5 && field[0]! % 2 == 1 then
              some (Int.ofNat (directoryRecordWord field 1 4) * 1000000000)
            else modified
          parseCentralExtras data fuel (j + size) h modified

private def finishTimestamp (h : CentralHeader) (extended : Option Int) : CentralHeader :=
  let dos := msDosTimeToTime (BitVec.ofNat 16 h.dosDate) (BitVec.ofNat 16 h.dosTime)
  match extended with
  | none => {h with modifiedSeconds := dos}
  | some ns =>
    if ns == -62135596800 * 1000000000 then {h with modifiedSeconds := dos}
    else
      let utc := h.dosTime == 0 && h.dosDate == 0
      let delta := max (-9223372036854775808) (min 9223372036854775807 (dos * 1000000000 - ns))
      {h with
        modifiedSeconds := ns / 1000000000
        modifiedNanos := ns % 1000000000
        utc
        zoneOffset := if utc then 0 else (timeZone delta).seconds}

/-- Go 1.27.0 archive/zip/reader.go:356–503 for a fresh File and
    a byte-slice reader. Length errors expose the partial receiver. -/
def readDirectoryHeader (data : Array Nat) : Nat × CentralHeader :=
  if data.isEmpty then (1, {})
  else if data.size < 46 then (2, {})
  else
    let field := directoryRecordWord data
    if field 0 4 != 0x02014b50 then (3, {}) else
      let h : CentralHeader := {
        creator := field 4 2
        reader := field 6 2
        flags := field 8 2
        method := field 10 2
        dosTime := field 12 2
        dosDate := field 14 2
        crc := field 16 4
        compressed := field 20 4
        uncompressed := field 24 4
        compressed64 := field 20 4
        uncompressed64 := field 24 4
        attributes := field 38 4
        offset := field 42 4 }
      let start := 46 + field 28 2
      let stop := start + field 30 2
      let last := stop + field 32 2
      if last > data.size then (if data.size == 46 then 1 else 2, h)
      else
        let name := (data.extract 46 start).toList
        let extra := data.extract start stop
        let comment := (data.extract stop last).toList
        let (nameOK, nameNeeds) := detectUTF8 name
        let (commentOK, commentNeeds) := detectUTF8 comment
        let nonUTF8 := !nameOK || !commentOK || ((nameNeeds || commentNeeds) && h.flags / 0x800 % 2 == 0)
        let h := {h with name, extra := extra.toList, comment, nonUTF8}
        let (err, h, modified) := parseCentralExtras extra extra.size 0 h none
        (err, if err == 0 then finishTimestamp h modified else h)

theorem readDirectoryHeader_empty : (readDirectoryHeader #[]).1 = 1 := rfl

end GoLean.Archive.Zip
