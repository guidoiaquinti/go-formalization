import GoDiff.Math.Bits.Tuple
import GoLean.Go.Doc.ReadPackage

open GoLean.Go.Doc

private def raw (s : String) : List UInt8 := s.toUTF8.data.toList
private def bytes (s : String) : ReadFileBytes := (raw s).map UInt8.toBitVec
private def name (index : Nat) : String := (#["z.go", "a.go", "middle.go", "α.go"][index]?).getD ""

private def importSpec (code : Nat) : FileImport :=
  match code with
  | 0 => ⟨some (bytes "one.test/pkg"), []⟩
  | 1 => ⟨some (bytes "two.test/pkg"), []⟩
  | 2 => ⟨some (bytes "local/test"), [46]⟩
  | 3 => ⟨some (bytes "local/test"), bytes "stable"⟩
  | 4 => ⟨some [], bytes "empty"⟩
  | _ => ⟨none, []⟩

private def file (idx code : Nat) : PackageFile :=
  let decls := [.imports [importSpec code], .value idx, .types idx false [some idx]]
  let doc := some ((raw s!"file {idx}\n").map UInt8.toNat)
  ⟨raw (name idx), ⟨doc, true, decls, [2 * idx, 2 * idx + 1]⟩,
    ⟨doc, true, decls, [2 * idx]⟩⟩

private def files : List Int → IO (List PackageFile)
  | [] => pure []
  | idx :: code :: tail => return file idx.toNat code.toNat :: (← files tail)
  | _ => throw (IO.userError "incomplete file profile")

private def numbers (raw : List Nat) : String := String.intercalate "," (raw.map toString)
private def wire (raw : ReadFileBytes) : String := numbers (raw.map BitVec.toNat)
private def sorted (entries : List String) : String := String.intercalate ";" (entries.mergeSort (· ≤ ·))

def main : IO Unit := runTuple fun row => do
  let all :: preserve :: old :: width :: args := row | throw (IO.userError "missing package profile")
  let prior : ReadFileState :=
    if old == 0 then ⟨[], [], [], false, []⟩
    else ⟨[111, 108, 100], [(bytes "old", 9)], [(bytes "stale", bytes "old")], true, []⟩
  let result := readPackage width.toNat prior (← files args) ⟨all != 0, preserve != 0⟩
  let names := String.intercalate ";" (result.filenames.map fun raw => numbers (raw.map UInt8.toNat))
  let imports := sorted (result.reader.imports.map fun (path, count) => s!"{wire path}={count}")
  let aliases := sorted (result.reader.importByName.map fun (name, path) => s!"{wire name}={wire path}")
  let values := result.reader.calls.filterMap fun call => match call with
    | .values id => some id
    | _ => none
  let types := result.reader.calls.filterMap fun call => match call with
    | .originalType id _ => some (toString id)
    | _ => none
  let functions := result.functionsByFile.flatMap Prod.snd
  return s!"{names}|{numbers result.reader.doc}|{result.reader.hasDotImp}|{imports}|{aliases}|{numbers values}|{sorted types}|{sorted (functions.map toString)}"
