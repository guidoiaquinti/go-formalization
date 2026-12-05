import GoDiff.Math.Bits.Tuple
import GoLean.Go.Doc.CollectTypeMembers

open GoLean.Go.Doc

private def field (row : List Int) : IO (List Nat × List Int) := do
  let size :: rest := row | throw (IO.userError "missing name size")
  if size < 0 || size.toNat > rest.length then throw (IO.userError "incomplete name")
  return ((rest.take size.toNat).map Int.toNat, rest.drop size.toNat)

private def inputs : Nat → List Int → IO (List (List Nat × Int) × List Int)
  | 0, tail => pure ([], tail)
  | n + 1, code :: row => do
    let (name, row) ← field row
    let (keys, tail) ← inputs n row
    return ((name, code) :: keys, tail)
  | _, _ => throw (IO.userError "incomplete map projection")

private def memberFields (table : List (List Nat × Int))
    : Nat → List Int → IO (MemberFields × List Int)
  | 0, row => pure ([], row)
  | n + 1, -1 :: rest => do
    let (fields, tail) ← memberFields table n rest
    return (none :: fields, tail)
  | n + 1, count :: rest => do
    if count < 0 || count.toNat > rest.length then throw (IO.userError "invalid member names")
    let names ← (rest.take count.toNat).mapM fun id => do
      if id == -1 then return none
      let some (name, _) := table[id.toNat]? | throw (IO.userError "invalid name identity")
      return some name
    let (fields, tail) ← memberFields table n (rest.drop count.toNat)
    return (some names :: fields, tail)
  | _, _ => throw (IO.userError "incomplete fields")

private def specs (table : List (List Nat × Int)) : Nat → List Int → IO (List MemberSpec)
  | 0, [] => pure []
  | n + 1, tag :: row => do
    if tag == 7 || tag == 8 then
      let count :: row := row | throw (IO.userError "missing field count")
      let (members, row) ← memberFields table count.toNat row
      let spec := if tag == 7 then MemberSpec.structureType (some (some members))
        else MemberSpec.interfaceType (some (some members))
      return spec :: (← specs table n row)
    let spec := match tag with
      | 0 => MemberSpec.ignored
      | 1 => MemberSpec.nilTypeSpec
      | 3 => MemberSpec.structureType none
      | 4 => MemberSpec.interfaceType none
      | 5 => MemberSpec.structureType (some none)
      | 6 => MemberSpec.interfaceType (some none)
      | _ => MemberSpec.otherType
    return spec :: (← specs table n row)
  | _, _ => throw (IO.userError "incomplete type declaration")

private def wire (table : List (List Nat × Int)) (result : CollectValuesResult) : String :=
  let symbols := match result.receiver with
    | none => "nilpkg"
    | some none => "nilmap"
    | some (some syms) => String.intercalate "," (table.map fun (name, _) =>
      match syms name with | none => "0" | some false => "1" | some true => "2")
  (if result.panicked then "panic:" else "ok:") ++ symbols

def main : IO Unit := runTuple fun row => do
  let mode :: decl :: keyCount :: count :: row := row | throw (IO.userError "missing type profile")
  let (name, row) ← field row
  let (table, row) ← inputs keyCount.toNat row
  let entries ← specs table count.toNat row
  let t := if decl == 0 then none else
    some ⟨name, if decl == 1 then none else some entries⟩
  let starting : PackageSymbols := fun key => do
    let (_, code) ← table.find? (fun row => row.1 == key)
    if code == 0 then none else some (code == 2)
  let receiver := if mode == 0 then none else some (if mode == 1 then none else some starting)
  return wire table (collectInterfaceMethods receiver t) ++ "|" ++
    wire table (collectStructFields receiver t)
