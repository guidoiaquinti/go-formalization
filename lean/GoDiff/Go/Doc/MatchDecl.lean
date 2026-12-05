import GoDiff.Math.Bits.Tuple
import GoLean.Go.Doc.MatchDecl

open GoLean.Go.Doc

private def names : List Int → IO (List (Option MatchFieldName))
  | [] => pure []
  | -1 :: rest => (none :: ·) <$> names rest
  | reply :: size :: rest => do
    if reply < 0 || reply > 2 || size < 0 || rest.length < size.toNat then
      throw (IO.userError "invalid filter name")
    let bytes ← (rest.take size.toNat).mapM (wordInput 8)
    let rest ← names (rest.drop size.toNat)
    return some ⟨bytes.map BitVec.toNat, if reply == 2 then none else some (reply == 1)⟩ :: rest
  | _ => throw (IO.userError "truncated filter name")
  termination_by row => row.length
  decreasing_by all_goals (simp_wf <;> (try simp) <;> omega)

private def spec (row : List Int) : IO MatchDeclSpec := do
  let kind :: data := row | throw (IO.userError "missing declaration specification tag")
  if kind == 0 then return .other
  if kind == 1 then return .value none
  if kind == 2 then return .value (some (← names data))
  if kind == 3 then return .typeSpec none
  let named :: rawFields := data.splitOn (-3) | throw (IO.userError "missing type name")
  let [name] ← names named | throw (IO.userError "wrong number of type names")
  let fields ← rawFields.mapM fun field =>
    if field == [-2] then pure none else some <$> names field
  let typ : MatchDeclType :=
    if kind == 5 then .structureType none
    else if kind == 6 then .interfaceType none
    else if kind == 7 then .structureType (some (some fields))
    else if kind == 8 then .interfaceType (some (some fields))
    else if kind == 9 then .structureType (some none)
    else if kind == 10 then .interfaceType (some none)
    else .other
  return .typeSpec (some (name, typ))

def main : IO Unit := runTuple fun row => do
  let present :: callback :: raw := row | throw (IO.userError "missing declaration profile")
  let specs ← ((raw.splitOn (-5)).drop 1).mapM spec
  let (result, calls) := matchDecl (if present == 0 then none else some specs) (callback == 1)
  let result := match result with
    | .error () => "panic"
    | .ok value => toString value
  let calls := calls.map fun name =>
    toString name.length ++ ":" ++ String.intercalate "," (name.map toString)
  return s!"{result}@{String.intercalate "|" calls}"
