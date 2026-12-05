import GoDiff.Math.Bits.Tuple
import GoLean.Go.Doc.ReadFile

open GoLean.Go.Doc

private def bytes (s : String) : ReadFileBytes :=
  s.toUTF8.data.toList.map (BitVec.ofNat 8 ∘ UInt8.toNat)

private def pathChoices : Array (Option ReadFileBytes) :=
  #[some (bytes "os"), some (bytes "one.test/pkg"), some (bytes "two.test/pkg"),
    some (bytes "example.test/go-tools/v2"), some (bytes "example.test/Ωmega"),
    some (bytes "odd-name"), some [], none]

private def aliases : Array ReadFileBytes :=
  #[[], bytes "shared", bytes ".", bytes "_", bytes "pkg"]

private def declaration (id : Nat) (code : Nat) : FileDecl :=
  match code with
  | 0 => .ignored
  | 1 | 2 => .value id
  | 3 => .types id false [some (id * 100 + 10)]
  | 4 => .types id true [some (id * 100 + 10)]
  | 5 => .types id true [some (id * 100 + 10), none, some (id * 100 + 12)]
  | 6 => .types id false [none]
  | 7 => .imports []
  | _ =>
    let offset := code - 10
    .imports [⟨(pathChoices[offset / 5]?).getD none, (aliases[offset % 5]?).getD []⟩]

private def numbers (raw : List Nat) : String := String.intercalate "," (raw.map toString)

private def wire (raw : ReadFileBytes) : String := numbers (raw.map BitVec.toNat)

private def sorted (entries : List String) : String := String.intercalate ";" (entries.mergeSort (· ≤ ·))

def main : IO Unit := runTuple fun row => do
  let preserve :: hasDoc :: hasComments :: old :: width :: codes := row |
    throw (IO.userError "expected file profile")
  let initial : ReadFileState :=
    if old == 0 then ⟨[], [], [], false, []⟩
    else ⟨[111, 108, 100], [(bytes "os", 7)], [(bytes "pkg", bytes "prior.test/pkg")], true, []⟩
  let decls := codes.zipIdx.map fun (code, index) => declaration (index + 1) code.toNat
  let result := readFile width.toNat initial (if hasDoc == 0 then none else some [110, 101, 119, 10])
    (hasComments != 0) (preserve != 0) decls
  let values := result.reader.calls.filterMap fun call =>
    match call with
    | .values id => some id
    | _ => none
  let types := result.reader.calls.filterMap fun call =>
    match call with
    | .originalType id spec => some s!"{id},{spec},false"
    | .syntheticType id spec => some s!"{id},{spec},true"
    | _ => none
  let imports := sorted (result.reader.imports.map fun (path, count) => s!"{wire path}={count}")
  let aliases := sorted (result.reader.importByName.map fun (name, path) => s!"{wire name}={wire path}")
  return s!"{numbers result.reader.doc}|{result.docPresent}|{result.commentsPresent}|{result.reader.hasDotImp}|{imports}|{aliases}|{numbers values}|{sorted types}"
