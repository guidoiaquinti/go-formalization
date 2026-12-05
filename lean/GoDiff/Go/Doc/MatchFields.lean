import GoDiff.Math.Bits.Tuple
import GoLean.Go.Doc.MatchFields

open GoLean.Go.Doc

private def parseNames : List Int → IO (List (Option MatchFieldName))
  | [] => pure []
  | -1 :: rest => (none :: ·) <$> parseNames rest
  | reply :: size :: rest => do
    if reply < 0 || reply > 2 || size < 0 || rest.length < size.toNat then
      throw (IO.userError "invalid filter name profile")
    let bytes ← (rest.take size.toNat).mapM (wordInput 8)
    let names ← parseNames (rest.drop size.toNat)
    return some ⟨bytes.map BitVec.toNat, if reply == 2 then none else some (reply == 1)⟩ :: names
  | _ => throw (IO.userError "truncated filter name profile")
  termination_by row => row.length
  decreasing_by all_goals (simp_wf <;> (try simp) <;> omega)

def main : IO Unit := runTuple fun row => do
  let kind :: callback :: raw := row | throw (IO.userError "missing field-list tags")
  let entries ← ((raw.splitOn (-3)).drop 1).mapM fun field =>
    if field == [-2] then pure none else some <$> parseNames field
  let fields := if kind == 0 then none else some entries
  let (result, calls) := matchFields fields (callback == 1)
  let result := match result with
    | .error () => "panic"
    | .ok value => toString value
  let calls := calls.map fun name =>
    toString name.length ++ ":" ++ String.intercalate "," (name.map toString)
  return s!"{result}@{String.intercalate "|" calls}"
