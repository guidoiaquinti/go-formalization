import GoLean.Archive.Zip.DetectUTF8
import GoLean.Archive.Zip.FileIndex
import Init.Data.List.SplitOn.Basic

namespace GoLean.Archive.Zip

def validReaderPath (query : EntryName) : Bool :=
  if query == [46] then true
  else (detectUTF8 (query.map BitVec.toNat)).1 &&
    (query.splitOn 47).all (fun part => !part.isEmpty && part != [46] && part != [46, 46])

inductive ReaderOpenResult where
  | invalid | missing | directory (children : List EntryName) | file
  | fileError (code : Nat)

/-- Go 1.27.0 src/archive/zip/reader.go:873–893. The regular-file
    delegate result is projected to an error code indexed by file. -/
def readerOpen (names : List EntryName) (query : EntryName) (fileOpen : Nat → Nat) : ReaderOpenResult :=
  let entries := initFileList names
  if !validReaderPath query then .invalid
  else
    let indexed := entries.map IndexEntry.name
    let directory :=
      let (first, last) := openReadDir indexed query
      ReaderOpenResult.directory (((indexed.drop first).take (last - first)).map
        (fun name => (splitEntryName name).element))
    match openLookup indexed query with
    | .root => directory
    | .missing => .missing
    | .position position =>
      match entries[position]? with
      | none => .missing
      | some entry =>
        if entry.isDir then directory else
          let err := entry.file.map fileOpen |>.getD 0
          if err == 0 then .file else .fileError err

theorem readerOpen_invalid (names : List EntryName) (query : EntryName)
    (fileOpen : Nat → Nat) (h : validReaderPath query = false) :
    readerOpen names query fileOpen = .invalid := by simp [readerOpen, h]

end GoLean.Archive.Zip
