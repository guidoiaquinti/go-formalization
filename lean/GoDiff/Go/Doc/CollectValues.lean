import GoDiff.Math.Bits.Tuple
import GoLean.Go.Doc.CollectValues

open GoLean.Go.Doc

private def keys : Nat → List Int → IO (List (List Nat × Int) × List Int)
  | 0, tail => pure ([], tail)
  | n + 1, code :: length :: row => do
    if length < 0 || length.toNat > row.length then throw (IO.userError "incomplete key bytes")
    let (keys, tail) ← keys n (row.drop length.toNat)
    return (((row.take length.toNat).map Int.toNat, code) :: keys, tail)
  | _, _ => throw (IO.userError "incomplete key table")

def main : IO Unit := runTuple fun row => do
  let mode :: keyCount :: row := row | throw (IO.userError "incomplete collectValues fixture")
  let (table, rest) ← keys keyCount.toNat row
  let values ← ((rest.splitOn (-9)).drop 1).mapM fun cell => do
    if cell == [-1] then return none
    let names ← cell.mapM fun id => do
      let some (name, _) := table[id.toNat]? | throw (IO.userError "unknown key")
      return name
    return some names
  let initial : PackageSymbols := fun key => do
    let (_, code) ← table.find? (fun row => row.1 == key)
    if code == 0 then none else some (code == 2)
  let receiver := if mode == 0 then none else
    some (if mode == 1 then none else some initial)
  let result := collectValues receiver values
  let states := match result.receiver with
    | none => "nilpkg"
    | some none => "nilmap"
    | some (some syms) => String.intercalate "," (table.map fun (name, _) =>
      match syms name with | none => "0" | some false => "1" | some true => "2")
  return (if result.panicked then "panic:" else "ok:") ++ states
