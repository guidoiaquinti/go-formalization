import GoLean.Archive.Tar.GNUSparsePAX
import GoLean.Archive.Tar.NumericFields
import GoLean.Archive.Tar.SparseInvert

namespace GoLean.Archive.Tar

private def parseSlots (slots : Nat) (bytes : List Nat) : Except String (List SparseEntry) :=
  match slots with
  | 0 => .ok []
  | slots + 1 => do
    if bytes.headD 0 == 0 then return []
    let some offset := parseNumeric (bytes.take 12) | throw "header"
    let some length := parseNumeric ((bytes.drop 12).take 12) | throw "header"
    return ⟨offset, length⟩ :: (← parseSlots slots (bytes.drop 24))

private def walkOld (sparse input : List Nat) (slots total consumed : Nat) :
    Nat → Except String (List SparseEntry) × Nat
  | 0 => (.error "too long", consumed)
  | fuel + 1 =>
    if total ≥ 1048576 then (.error "too long", consumed)
    else match parseSlots slots sparse with
    | .error err => (.error err, consumed)
    | .ok entries =>
      if (sparse.drop (24 * slots)).headD 0 == 0 then (.ok entries, consumed)
      else if input.length < 512 then (.error "unexpected EOF", consumed + input.length)
      else
        let (tail, offset) := walkOld (input.take 512) (input.drop 512) 21 (total + 512)
          (consumed + 512) fuel
        (tail.map (entries ++ ·), offset)

/-- Go 1.27.0, src/archive/tar/reader.go:478–524.
The caller supplies the detected format and raw GNU numeric fields. -/
def readOldGNUSparseMap (gnu : Bool) (size sparse input : List Nat) (header : SparseHeader) :
    Except String (List SparseEntry) × Nat × SparseHeader :=
  if !gnu then (.error "header", 0, header)
  else
    let size := parseNumeric size
    let header := {header with format := header.format &&& 8, size := size.getD 0}
    match size with
    | none => (.error "header", 0, header)
    | some _ =>
      let (entries, offset) := walkOld sparse input 4 97 0 2049
      (entries, offset, header)

/-- Go 1.27.0, src/archive/tar/reader.go:195–215.
The successful optional result is the normalized hole list installed by the reader. -/
def handleSparseFile (headerOnly : Bool) (size : Int)
    (data : Except String (Option (List SparseEntry))) :
    Except String (Option (List SparseEntry)) := do
  let entries ← data
  match entries with
  | none => return none
  | some entries =>
    if headerOnly || !validateSparseEntries entries size then throw "header"
    return some (invertSparseEntries entries size)

theorem readOldGNUSparseMap_nonGNU (size sparse input : List Nat) (header : SparseHeader) :
    readOldGNUSparseMap false size sparse input header = (.error "header", 0, header) := rfl

theorem handleSparseFile_missing (headerOnly : Bool) (size : Int) :
    handleSparseFile headerOnly size (.ok none) = .ok none := rfl

end GoLean.Archive.Tar
