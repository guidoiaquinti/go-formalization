import GoLean.Internal.Coverage.Pods
import GoLean.Path.Normalize

namespace GoLean.Internal.Coverage.Pods

structure DirectoryEntry where
  name : String
  isDirectory : Bool

structure Directory where
  path : String
  entries : Option (List DirectoryEntry)

private def joinPath (directory name : String) : String :=
  let parts := [directory, name].map fun part =>
    part.toList.map (fun c => BitVec.ofNat 8 c.toNat)
  String.ofList ((GoLean.Path.join parts).map (fun b => Char.ofNat b.toNat))

private def filesIn (index : Nat) : List Directory → Except String (List File)
  | [] => .ok []
  | directory :: rest => do
    let some entries := directory.entries | throw directory.path
    let sorted := entries.mergeSort (fun a b => compare a.name b.name != .gt)
    let files := sorted.filterMap fun entry =>
      if entry.isDirectory then none else some ⟨joinPath directory.path entry.name, index⟩
    return files ++ (← filesIn (index + 1) rest)

/-- ReadDir responses are supplied by the environment. The first read error
takes precedence over every previously discovered file. -/
def collectPods (directories : List Directory) : Except String (List Pod) :=
  (filesIn 0 directories).map collectPodsImpl

theorem collectPods_empty : collectPods [] = .ok [] := by
  simp [collectPods, filesIn, Except.map, collectPodsImpl_empty]

theorem collectPods_firstError (path : String) (rest : List Directory) :
    collectPods (⟨path, none⟩ :: rest) = .error path := rfl

private def directoryFiles (entry : Directory × Nat) : List File :=
  let (directory, index) := entry
  ((directory.entries.getD []).mergeSort
    (fun a b => compare a.name b.name != .gt)).filterMap fun item =>
      if item.isDirectory then none else some ⟨joinPath directory.path item.name, index⟩

private theorem filesIn_spec (directories : List Directory) (index : Nat) :
    filesIn index directories =
      match directories.find? (fun directory => directory.entries.isNone) with
      | some failed => .error failed.path
      | none => .ok ((directories.zipIdx index).flatMap directoryFiles) := by
  induction directories generalizing index with
  | nil => rfl
  | cons directory rest ih =>
    cases h : directory.entries with
    | none => simp only [filesIn, List.find?_cons, h, Option.isNone_none]
              rfl
    | some entries =>
      simp only [filesIn, h, List.find?_cons, Option.isNone_some,
        List.zipIdx_cons, List.flatMap_cons, directoryFiles, Option.getD_some]
      rw [ih]
      cases rest.find? (fun directory => directory.entries.isNone) <;> rfl

theorem collectPods_spec (directories : List Directory) :
    collectPods directories =
      match directories.find? (fun directory => directory.entries.isNone) with
      | some failed => .error failed.path
      | none => .ok (collectPodsImpl ((directories.zipIdx).flatMap directoryFiles)) := by
  unfold collectPods
  rw [filesIn_spec]
  cases directories.find? (fun directory => directory.entries.isNone) <;> rfl

end GoLean.Internal.Coverage.Pods
