import GoDiff.Math.Bits.Tuple
import GoLean.Go.Doc.Comment.DocLink

open GoLean.Go.Doc.Comment

private def field (row : List Int) : IO (DocNameBytes × List Int) := do
  let len :: tail := row | throw (IO.userError "missing field length")
  if len < 0 || tail.length < len.toNat then throw (IO.userError "invalid field length")
  let bytes ← (tail.take len.toNat).mapM (wordInput 8)
  return (bytes, tail.drop len.toNat)

private def wire (bytes : DocNameBytes) : String :=
  String.intercalate "." (bytes.map (fun b => toString b.toNat))

def main : IO Unit := runTuple fun row => do
  let width :: packageMode :: symbolMode :: row := row |
    throw (IO.userError "missing lookup modes")
  let (text, row) ← field row
  let (before, row) ← field row
  let (after, row) ← field row
  if !row.isEmpty then throw (IO.userError "unexpected extra field")
  let packageCallback : LookupPkgCallback := fun _ =>
    if packageMode == 6 then .error ()
    else if packageMode == 5 then .ok (some [])
    else if packageMode == 4 then .ok (some ([101, 120, 97, 109, 112, 108, 101, 46, 111, 114, 103, 47, 100, 111, 99].map (BitVec.ofNat 8)))
    else .ok none
  let lookups : DocLinkLookups := ⟨
    if packageMode ≤ 1 then none
    else if packageMode == 2 then some none else some (some packageCallback),
    if packageMode == 0 || symbolMode == 0 then none
    else some (fun _ _ => if symbolMode == 3 then .error () else .ok (symbolMode == 2))⟩
  let (result, trace) := docLink width.toNat lookups text before after
  let call := match trace with
    | none => "skip"
    | some (.package pkg) => "pkg:" ++ wire pkg
    | some (.symbol recv name) => "sym:" ++ wire recv ++ ":" ++ wire name
  let resolution := match result with
    | .error () => "panic"
    | .ok none => "miss"
    | .ok (some result) => "ok:" ++ wire result.importPath ++ ":" ++ wire result.receiver ++ ":" ++ wire result.name
  return call ++ " " ++ resolution
