import GoLean.Archive.Zip.EntryStat
import GoLean.Archive.Zip.FileListEntry
import GoLean.Archive.Zip.HeaderInfo
import GoLean.Unicode.Utf8.ValidString

namespace GoLean.Archive.Zip

inductive DirectoryIOError where
  | eof
  | stored (identity : Nat)
  | plain (message : List UInt8)
  | path (op path message : List UInt8)
  | nilAccess
  | callbackPanic
  deriving DecidableEq

private def bytes (s : String) : List UInt8 := s.toUTF8.data.toList

/-- Go 1.27.0 src/archive/zip/reader.go:273–279. -/
def dirReaderRead (receiver : Option (Option Nat)) : Nat × Option DirectoryIOError :=
  (0, match receiver with
      | none => some .nilAccess
      | some err => err.map .stored)

def dirReaderClose (_receiverPresent : Bool) : Option DirectoryIOError := none

/-- Go 1.27.0 src/archive/zip/writer.go:614–619. -/
def dirWriterWrite (length : Nat) : Nat × Option DirectoryIOError :=
  (0, if length == 0 then none else some (.plain (bytes "zip: write to directory")))

/-- Go 1.27.0 src/archive/zip/reader.go:334.  A missing callback indicates
    a nil io.ReadCloser interface. The returned count tracks callback entry. -/
def checksumReaderClose (close : Option (Except Unit (Option Nat))) :
    Option DirectoryIOError × Nat :=
  match close with
  | none => (some .nilAccess, 0)
  | some (.error _) => (some .callbackPanic, 1)
  | some (.ok result) => (result.map .stored, 1)

/-- Go 1.27.0 src/archive/zip/reader.go:954–959. -/
def openDirClose (_receiverPresent : Bool) : Option DirectoryIOError := none

def openDirRead (name : Option (List UInt8)) : Nat × Option DirectoryIOError :=
  (0, match name with
      | none => some .nilAccess
      | some name => some (.path (bytes "read") name (bytes "is a directory")))

structure DirectoryEntry where
  entry : StatEntry
  headerName : List UInt8

private def entryNameValid (name : List Nat) : Bool :=
  -- Both name projections return at most one path component, or "/" for an all-slash header.
  !name.isEmpty && name != [46] && name != [46, 46] &&
    !name.contains 47 && GoLean.Unicode.Utf8.validString 64 name

private def collectEntries (path : List UInt8) :
    List DirectoryEntry → Except DirectoryIOError (List (Bool × Nat))
  | [] => .ok []
  | row :: rest => do
    let (directory, identity, name) ← match listEntryStat row.entry with
      | .nilAccess => .error .nilAccess
      | .duplicate msg => .error (.plain msg)
      | .directory id => .ok (true, id,
          (splitEntryName (row.entry.name.map fun b => BitVec.ofNat 8 b.toNat)).element.map BitVec.toNat)
      | .header id => .ok (false, id, headerInfoName (row.headerName.map UInt8.toNat))
    if !entryNameValid name then
      throw (.path (bytes "readdir") path (bytes "invalid file name: " ++ row.entry.name))
    return (directory, identity) :: (← collectEntries path rest)

/-- Go 1.27.0 src/archive/zip/reader.go:961–987. A valid starting offset
    is at most the stored length. The offset advances only after the full list succeeds. -/
def openDirReadDir (path : List UInt8) (files : List DirectoryEntry) (offset : Nat) (count : Int) :
    (Option (List (Bool × Nat)) × Option DirectoryIOError) × Nat :=
  let available := files.length - offset
  let n := if count > 0 then min available count.toNat else available
  if n == 0 then ((none, if count > 0 then some .eof else none), offset)
  else match collectEntries path ((files.drop offset).take n) with
    | .error err => ((none, some err), offset)
    | .ok rows => ((some rows, none), offset + n)

theorem dirReaderRead_retains (identity : Nat) :
    dirReaderRead (some (some identity)) = (0, some (.stored identity)) := rfl

theorem dirReaderClose_nil : dirReaderClose false = none := rfl

theorem dirWriterWrite_empty : dirWriterWrite 0 = (0, none) := rfl

theorem checksumReaderClose_forwards (result : Option Nat) :
    checksumReaderClose (some (.ok result)) = (result.map .stored, 1) := rfl

theorem openDirClose_nil : openDirClose false = none := rfl

theorem openDirRead_nil : openDirRead none = (0, some .nilAccess) := rfl

theorem openDirReadDir_eof (path : List UInt8) :
    openDirReadDir path [] 0 1 = ((none, some .eof), 0) := rfl

end GoLean.Archive.Zip
