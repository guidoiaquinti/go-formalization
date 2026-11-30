import GoLean.Archive.Zip.DirectoryRecords

namespace GoLean.Archive.Zip

structure DirectoryEnd where
  disk : Nat
  directoryDisk : Nat
  recordsOnDisk : Nat
  records : Nat
  size : Nat
  offset : Nat
  comment : List Nat

inductive DirectoryEndResult where
  | error (code : Nat)
  | value (entry : DirectoryEnd) (base : Int)

abbrev EndRead := Int → Nat → List Nat × Nat

private def scanEnd (read : EndRead) (size : Nat) : List Nat → Except Nat (Array Nat × Int)
  | [] => .error 3
  | window :: rest =>
    let len := min window size
    let offset := size - len
    let (bytes, err) := read offset len
    if err > 1 then .error err else
      let bytes := directoryRecordBuffer len bytes
      let found := findSignatureInBlock bytes
      if found ≥ 0 then .ok (bytes.extract found.toNat bytes.size, Int.ofNat offset + found)
      else if len == size then .error 3
      else scanEnd read size rest

private def read64 (read : EndRead) (position : Int) (record : DirectoryEnd) :
    Except Nat (DirectoryEnd × Int) := do
  if record.records != 0xffff && record.size != 0xffffffff && record.offset != 0xffffffff then
    return (record, position)
  let locatorOffset := directory64LocatorOffset (BitVec.ofInt 64 position)
  if locatorOffset < 0 then return (record, position)
  let (locator, err) := read locatorOffset 20
  let (_, found, err) := findDirectory64End (BitVec.ofInt 64 position) locator err
  if err != 0 then throw err
  if found < 0 then return (record, position)
  let (data, err) := read found 56
  match readDirectory64End true data err with
  | .fields [disk, directoryDisk, recordsOnDisk, records, size, offset] =>
    return ({record with disk, directoryDisk, recordsOnDisk, records, size, offset}, found)
  | .readError err => throw err
  | _ => throw 3

/-- The read callback supplies buffer bytes and an error code. Code one
    denotes EOF. The base compatibility probe delegates directory-header parsing. -/
def readDirectoryEnd (read : EndRead) (size : Nat) (headerAtZeroBase : Int → Bool) :
    DirectoryEndResult :=
  let result : Except Nat (DirectoryEnd × Int) := do
    let (bytes, position) ← scanEnd read size [1024, 65 * 1024]
    let field := directoryRecordWord bytes
    let commentLength := field 20 2
    if 22 + commentLength > bytes.size then throw 4
    let record : DirectoryEnd := ⟨field 4 2, field 6 2, field 8 2, field 10 2,
      field 12 4, field 16 4, (bytes.extract 22 (22 + commentLength)).toList⟩
    let (record, position) ← read64 read position record
    let max := 0x7fffffffffffffff
    if record.size > max || record.offset > max then throw 3
    let base := BitVec.ofInt 64 position - BitVec.ofNat 64 record.size - BitVec.ofNat 64 record.offset
    let directory := (base + BitVec.ofNat 64 record.offset).toInt
    if directory < 0 || directory ≥ Int.ofNat size then throw 3
    return (record, if base.toInt > 0 && headerAtZeroBase record.offset then 0 else base.toInt)
  match result with
  | .error code => .error code
  | .ok (record, base) => .value record base

theorem readDirectoryEnd_empty :
    (match readDirectoryEnd (fun _ _ => ([], 0)) 0 (fun _ => false) with
     | .error n => n | .value _ _ => 0) = 3 := rfl

end GoLean.Archive.Zip
