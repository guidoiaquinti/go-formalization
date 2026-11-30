import GoLean.Archive.Zip.FileListEntry
import GoLean.Path.Filepath.Clean

namespace GoLean.Archive.Zip

private def stripParentPrefixes : EntryName → EntryName
  | 46 :: 46 :: 47 :: tail => stripParentPrefixes tail
  | rest => rest

/-- Go 1.27.0 src/archive/zip/reader.go:769–779. -/
def toValidName (name : EntryName) : EntryName :=
  let slashes := name.map fun b => if b == 92 then 47 else b
  let clean := GoLean.Path.Filepath.cleanPath false slashes
  stripParentPrefixes (if clean.head? == some 47 then clean.drop 1 else clean)

structure IndexEntry where
  name : EntryName
  file : Option Nat
  isDir : Bool
  duplicate : Bool

private def parentDirectories (name : EntryName) : List EntryName :=
  (List.range name.length).filterMap fun i =>
    if name[i]? == some 47 then some (name.take i) else none

private def addIndexEntry (state : List IndexEntry × List EntryName)
    (item : Nat × EntryName) : List IndexEntry × List EntryName :=
  let (entries, dirs) := state
  let (i, original) := item
  let name := toValidName original
  if name.isEmpty then state
  else if entries.any (fun entry => entry.name == name) then
    (entries.map (fun entry => if entry.name == name then { entry with duplicate := true } else entry), dirs)
  else
    (⟨name, some i, original.getLast? == some 47, false⟩ :: entries, parentDirectories name ++ dirs)

private def completeIndexDirectories (entries : List IndexEntry) (dir : EntryName) : List IndexEntry :=
  if entries.any (fun entry => entry.name == dir) then
    entries.map (fun entry =>
      if entry.name == dir && !entry.isDir then { entry with duplicate := true } else entry)
  else
    ⟨dir, none, true, false⟩ :: entries

/-- Go 1.27.0 src/archive/zip/reader.go:782–858, first call on a populated reader. -/
def initFileList (names : List EntryName) : List IndexEntry :=
  let (entries, dirs) := names.zipIdx.map Prod.swap |>.foldl addIndexEntry ([], [])
  let entries := dirs.foldl completeIndexDirectories entries
  entries.mergeSort (fun a b => fileEntryCompare a.name b.name ≤ 0)

inductive IndexLookup where
  | root | missing | position (index : Nat)

-- Go 1.27.0 src/archive/zip/reader.go:904–925. Go binary-searches
-- the prebuilt sorted index. This returns the first equivalent entry.
def openLookup (names : List EntryName) (query : EntryName) : IndexLookup :=
  if query == [46] then .root else
  let earlier := names.takeWhile (fun name => fileEntryCompare name query < 0)
  match names[earlier.length]? with
  | some found =>
    if found == query || found == query ++ [47] then .position earlier.length else .missing
  | none => .missing

/-- Go 1.27.0 src/archive/zip/reader.go:927–946. Return the two slice bounds. -/
def openReadDir (names : List EntryName) (query : EntryName) : Nat × Nat :=
  let dirs := names.map fun name => (splitEntryName name).directory
  let first := (dirs.takeWhile (fun dir => GoLean.Strings.compare dir query < 0)).length
  let count := ((dirs.drop first).takeWhile (· == query)).length
  (first, first + count)

theorem toValidName_bareParent : toValidName [46, 46] = [46, 46] := by decide
theorem toValidName_root : toValidName [47] = [] := by decide

theorem initFileList_empty : initFileList [] = [] := by
  simp [initFileList]

theorem initFileList_firstDuplicate :
    (initFileList [[97], [97, 47]]).map (fun e => (e.file, e.isDir, e.duplicate)) =
      [(some 0, false, true)] := by
  have before :
      (([[97], [97, 47]] : List EntryName).zipIdx.map Prod.swap).foldl addIndexEntry ([], []) =
        ([⟨[97], some 0, false, true⟩], []) := rfl
  unfold initFileList
  rw [before]
  simp

theorem openLookup_root (names : List EntryName) : openLookup names [46] = .root := by
  simp [openLookup]

theorem openReadDir_empty (query : EntryName) : openReadDir [] query = (0, 0) := rfl

theorem openLookup_directory_withoutTrailingSlash :
    openLookup [[97, 47]] [97] = .position 0 := rfl

theorem openReadDir_directChildren :
    openReadDir [[97], [97, 47, 98], [97, 47, 98, 47, 99]] [97] = (1, 2) := rfl

end GoLean.Archive.Zip
