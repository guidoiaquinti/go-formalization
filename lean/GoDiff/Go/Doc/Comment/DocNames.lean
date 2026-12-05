import GoDiff.Math.Bits.Tuple
import GoLean.Go.Doc.Comment.DocNames

open GoLean.Go.Doc.Comment

private def field (row : List Int) : IO (DocNameBytes × List Int) := do
  let len :: tail := row | throw (IO.userError "missing field length")
  if len < 0 || tail.length < len.toNat then throw (IO.userError "invalid field length")
  let bytes ← (tail.take len.toNat).mapM (wordInput 8)
  return (bytes, tail.drop len.toNat)

private def wire (bytes : DocNameBytes) : String :=
  String.intercalate "," (bytes.map fun b => toString b.toNat)

def main : IO Unit := runTuple fun row => do
  let mode :: valid :: row := row |
    throw (IO.userError "expected callback mode and validator result")
  let (name, row) ← field row
  let (path, row) ← field row
  if !row.isEmpty then throw (IO.userError "unexpected extra field")
  let callback : LookupPkgCallback := fun query =>
    if query != name || mode == 4 then .error ()
    else if mode == 3 then .ok (some path)
    else .ok none
  let parser : LookupPkgParser :=
    if mode == 0 then none else if mode == 1 then some none else some (some callback)
  let (before, suffix, found) := splitDocName name
  let (result, called) := lookupPkg (fun candidate => candidate == name && valid != 0) parser name
  let rendered := match result with
    | .error () => "panic"
    | .ok none => "false:"
    | .ok (some path) => "true:" ++ wire path
  return s!"{found}:{wire before}:{wire suffix} | {called}:{rendered}"
