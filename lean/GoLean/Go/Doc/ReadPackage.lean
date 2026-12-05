import GoLean.Go.Doc.ReadFile
import GoLean.Go.Doc.SortedKeys

namespace GoLean.Go.Doc

structure PackageFileBody where
  doc : Option (List Nat)
  commentsPresent : Bool
  declarations : List FileDecl
  functions : List Nat

structure PackageFile where
  filename : List UInt8
  all : PackageFileBody
  exported : PackageFileBody

structure PackageReadConfig where
  allDecls : Bool
  preserveAST : Bool

inductive PackageFileCall where
  | fileExports (filename : List UInt8)
  | readFile (filename : List UInt8)
  deriving DecidableEq

structure PackageReadResult where
  config : PackageReadConfig
  filenames : List (List UInt8)
  reader : ReadFileState
  firstPass : List PackageFileCall
  functionsByFile : List (List UInt8 × List Nat)

private def bodyFor (config : PackageReadConfig) (file : PackageFile) : PackageFileBody :=
  if config.allDecls then file.all else file.exported

private def fileNames (files : List PackageFile) : List (List UInt8) :=
  (sortedKeys (some (files.map PackageFile.filename))).getD []

private def fileOrder (files : List PackageFile) : List PackageFile :=
  (fileNames files).filterMap fun name => files.find? (fun f => f.filename == name)

private def freshFileState (prior : ReadFileState) : ReadFileState :=
  {prior with imports := [], importByName := [], calls := []}

private def applyFile (width : Nat) (config : PackageReadConfig)
    (state : ReadFileState) (file : PackageFile) : ReadFileState :=
  let body := bodyFor config file
  (readFile width state body.doc body.commentsPresent config.preserveAST body.declarations).reader

/-- Go 1.27.0, src/go/doc/reader.go:650–692. A file carries the body
before and after the projected fileExports delegate. readFile threads
package documentation and import state through the sorted first pass.
The function pass records ordered calls within each file without assigning
a cross-file order to Go map traversal. -/
def readPackage (width : Nat) (prior : ReadFileState) (files : List PackageFile)
    (config : PackageReadConfig) : PackageReadResult :=
  let ordered := fileOrder files
  let loaded := ordered.foldl (applyFile width config) (freshFileState prior)
  let reader := {loaded with importByName := loaded.importByName.filter (fun row => !row.2.isEmpty)}
  ⟨config, fileNames files, reader,
    ordered.flatMap (fun entry => (if config.allDecls then [] else [.fileExports entry.filename]) ++
      [.readFile entry.filename]),
    files.map fun file => (file.filename, (bodyFor config file).functions)⟩

theorem readPackage_filenames (width : Nat) (prior : ReadFileState) (files : List PackageFile)
    (config : PackageReadConfig) :
    let names := (readPackage width prior files config).filenames
    names.Perm (files.map PackageFile.filename) ∧ names.Pairwise (· ≤ ·) := by
  obtain ⟨keys, input, perm, sorted⟩ := sortedKeys_spec (some (files.map PackageFile.filename))
  simpa [readPackage, fileNames, input] using And.intro perm sorted

theorem readPackage_passes (width : Nat) (prior : ReadFileState) (files : List PackageFile)
    (config : PackageReadConfig) :
    (readPackage width prior files config).firstPass =
      (readPackage width prior files config).filenames.flatMap (fun name =>
        if config.allDecls then [.readFile name] else [.fileExports name, .readFile name]) := by
  have trace (names : List (List UInt8))
      (complete : ∀ name ∈ names, ∃ file, files.find? (fun entry => entry.filename == name) = some file) :
      (names.filterMap fun name => files.find? (fun entry => entry.filename == name)).flatMap
        (fun entry => (if config.allDecls then [] else [PackageFileCall.fileExports entry.filename]) ++
          [.readFile entry.filename]) =
      names.flatMap (fun name =>
        if config.allDecls then [.readFile name] else [.fileExports name, .readFile name]) := by
    induction names with
    | nil => rfl
    | cons name rest ih =>
      obtain ⟨file, found⟩ := complete name (by simp)
      have same : file.filename = name := by
        have := List.find?_some found
        simpa using this
      have tail := ih (fun n member => complete n (by simp [member]))
      cases mode : config.allDecls <;> simpa [mode, found, same] using congrArg (fun x => (if config.allDecls then [PackageFileCall.readFile name] else [.fileExports name, .readFile name]) ++ x) tail
  apply trace
  intro name member
  have allNames := (readPackage_filenames width prior files config).1
  obtain ⟨entry, present, key⟩ := List.mem_map.mp (allNames.mem_iff.mp member)
  cases found : files.find? (fun file => file.filename == name) with
  | none => exact False.elim ((List.find?_eq_none.mp found entry present) (by simp [key]))
  | some file => exact ⟨file, rfl⟩

theorem readPackage_functions (width : Nat) (prior : ReadFileState) (files : List PackageFile)
    (config : PackageReadConfig) :
    (readPackage width prior files config).functionsByFile =
      files.map (fun file => (file.filename, if config.allDecls then file.all.functions
        else file.exported.functions)) := by
  cases mode : config.allDecls <;> simp [readPackage, bodyFor, mode]

theorem readPackage_load (width : Nat) (prior : ReadFileState) (files : List PackageFile)
    (config : PackageReadConfig) :
    let initial := {prior with imports := [], importByName := [], calls := []}
    let loaded := (fileOrder files).foldl (applyFile width config) initial
    (readPackage width prior files config).reader =
      {loaded with importByName := loaded.importByName.filter (fun row => row.2 ≠ [])} := by
  have keep : (fun row : ReadFileBytes × ReadFileBytes => !row.2.isEmpty) =
      (fun row => decide (row.2 ≠ [])) := by
    funext row
    cases row.2 <;> rfl
  simp only [readPackage, freshFileState, keep]

theorem readPackage_resetEmpty (width : Nat) (prior : ReadFileState) (config : PackageReadConfig) :
    (readPackage width prior [] config).reader =
      {prior with imports := [], importByName := [], calls := []} := by
  simp [readPackage, fileOrder, fileNames, sortedKeys, freshFileState]

end GoLean.Go.Doc
