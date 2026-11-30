import GoLean.Archive.Zip.RawHeader
import GoLean.Archive.Zip.DetectUTF8
import GoLean.Archive.Zip.DOSTime

namespace GoLean.Archive.Zip

structure CreateFields where
  localHeader : LocalHeader
  creator : Nat
  compressed32 : Nat
  uncompressed32 : Nat

structure CreateHeaderReceipt where
  fields : CreateFields
  prepared : RawPreparation
  extraTail : List Nat
  status : Nat
  appended : Bool
  writer : Nat
  last : Nat
  compressorCalls : Nat
  writes : List LocalWrite

private def timestampExtra (seconds : Int) : List Nat :=
  let n := (BitVec.ofInt 32 seconds).toNat
  [0x55, 0x54, 5, 0, 1] ++ (List.range 4).map (fun i => n / 256 ^ i % 256)

private def setFlag (bits : Nat) (mask : BitVec 16) (want : Bool) : Nat :=
  let bits := BitVec.ofNat 16 bits
  (if want then bits ||| mask else bits &&& ~~~mask).toNat

/-- Models CreateHeader through the local writes and ownership changes.
    A successful compressor is opaque and receives the native count writer. -/
def createHeader (fields : CreateFields) (name comment : List Nat) (nonUTF8 : Bool)
    (modified : Option (Int × CivilClock)) (previous : Nat) (duplicate : Bool)
    (compressor failAt : Nat) : CreateHeaderReceipt :=
  let prepared := prepareRawHeader previous duplicate
  if prepared.status != 0 then
    ⟨fields, prepared, [], prepared.status, false, 0, prepared.previous, 0, []⟩
  else
    let h := fields.localHeader
    let (nameOK, nameNeeds) := detectUTF8 name
    let (commentOK, commentNeeds) := detectUTF8 comment
    let flags := if nonUTF8 then setFlag h.flags 0x800 false
      else if nameOK && commentOK && (nameNeeds || commentNeeds) then setFlag h.flags 0x800 true
      else h.flags
    let directory := name.getLast? == some 47
    let h := {h with
      flags := setFlag flags 8 (!directory)
      version := 20
      method := if directory then 0 else h.method
      compressed := if directory then 0 else h.compressed
      uncompressed := if directory then 0 else h.uncompressed}
    let (h, tail) := match modified with
      | none => (h, [])
      | some (seconds, clock) =>
        let (date, time) := timeToMsDosTime clock
        ({h with modifiedDate := date.toNat, modifiedTime := time.toNat, extraLength := h.extraLength + 9},
          timestampExtra seconds)
    let fields := ⟨h, fields.creator / 256 * 256 + 20,
      if directory then 0 else fields.compressed32, if directory then 0 else fields.uncompressed32⟩
    let compCalls := if directory || compressor == 0 then 0 else 1
    let compErr := if directory then 0 else if compressor == 0 then 6 else if compressor == 2 then 7 else 0
    if compErr != 0 then ⟨fields, prepared, tail, compErr, false, 0, prepared.previous, compCalls, []⟩
    else
      let writes := writeLocalHeader h false failAt
      let writer := if writes.status != 0 then 0 else if directory then 1 else 2
      let last := if writes.status != 0 then prepared.previous else if directory then 0 else 4
      ⟨fields, prepared, tail, writes.status, true, writer, last, compCalls, writes.calls⟩

theorem createHeader_previousFailure (h : CreateFields) (name comment : List Nat)
    (nonUTF8 : Bool) (modified : Option (Int × CivilClock)) (duplicate : Bool)
    (comp stage : Nat) :
    (createHeader h name comment nonUTF8 modified 3 duplicate comp stage).appended = false := rfl

end GoLean.Archive.Zip
