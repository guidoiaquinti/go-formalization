import GoDiff.Math.Bits.Tuple
import GoLean.Go.Doc.CollectTypes

open GoLean.Go.Doc

private def names : List (List Nat) := [[], [95], [84], [85], [206, 178], [255]]
private def phases : List Nat := [67, 86, 70, 77, 73, 83]
private def allKeys : List (List Nat) :=
  names ++ names.flatMap (fun name => phases.map (fun suffix => name ++ [46, suffix]))

private def input (cell : List Int) : IO (Option CollectTypeInput) := do
  if cell == [-1] then return none
  let [index, constMode, varMode, funcMode, methodMode, ifaceMode, structMode, decl] := cell |
    throw (IO.userError "incomplete type symbol fields")
  let some name := names[index.toNat]? | throw (IO.userError "invalid type name index")
  let projectedStage : Int → Nat → List (Option (List (List Nat))) := fun mode suffix =>
    if mode == 0 then []
    else
      let emitted := if mode == 3 then names[(index.toNat + 1) % names.length]! else name ++ [46, suffix]
      if mode == 2 then [some [emitted], none] else [some [emitted]]
  return some ⟨name, projectedStage constMode 67, projectedStage varMode 86, projectedStage funcMode 70, projectedStage methodMode 77,
    if decl == 0 then [none] else projectedStage ifaceMode 73, projectedStage structMode 83⟩

def main : IO Unit := runTuple fun row => do
  let [initial, types] := row.splitOn (-8) | throw (IO.userError "incomplete type symbol row")
  let mode :: codes := initial | throw (IO.userError "missing package mode")
  let projected ← ((types.splitOn (-9)).drop 1).mapM input
  let starting : PackageSymbols := fun key => do
    let (_, code) ← (allKeys.zip codes).find? (fun row => row.1 == key)
    if code == 0 then none else some (code == 2)
  let result := collectTypes (if mode == 0 then none else some (if mode == 1 then none else some starting)) projected
  let symbols := match result.receiver with
    | none => "nilpkg"
    | some none => "nilmap"
    | some (some syms) => String.intercalate "," (allKeys.map fun key =>
      match syms key with | none => "0" | some false => "1" | some true => "2")
  return (if result.panicked then "panic:" else "ok:") ++ symbols
