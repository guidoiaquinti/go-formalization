import GoDiff.Math.Bits.Tuple
import GoLean.Go.Doc.CollectFuncs

open GoLean.Go.Doc

private def field (row : List Int) : IO (List Nat × List Int) := do
  let size :: rest := row | throw (IO.userError "missing key size")
  if size < 0 || size.toNat > rest.length then throw (IO.userError "incomplete name")
  return ((rest.take size.toNat).map Int.toNat, rest.drop size.toNat)

private def keys : Nat → List Int → IO (List (List Nat × Int) × List Int)
  | 0, tail => pure ([], tail)
  | n + 1, code :: row => do
    let (name, row) ← field row
    let (keys, tail) ← keys n row
    return ((name, code) :: keys, tail)
  | _, _ => throw (IO.userError "incomplete key table")

private def funcs : Nat → List Int → IO (List (Option CollectFuncInput))
  | 0, [] => pure []
  | n + 1, 0 :: rest => (none :: ·) <$> funcs n rest
  | n + 1, 1 :: rest => do
    let (name, rest) ← field rest
    let (recv, rest) ← field rest
    return some ⟨name, recv⟩ :: (← funcs n rest)
  | _, _ => throw (IO.userError "incomplete collectFuncs fixture")

def main : IO Unit := runTuple fun row => do
  let mode :: keyCount :: count :: row := row | throw (IO.userError "missing package mode")
  let (table, rest) ← keys keyCount.toNat row
  let entries ← funcs count.toNat rest
  let starting : PackageSymbols := fun key => do
    let (_, code) ← table.find? (fun row => row.1 == key)
    if code == 0 then none else some (code == 2)
  let result := collectFuncs (if mode == 0 then none else some (if mode == 1 then none else some starting)) entries
  let symbols := match result.receiver with
    | none => "nilpkg"
    | some none => "nilmap"
    | some (some syms) => String.intercalate "," (table.map fun (name, _) =>
      match syms name with | none => "0" | some false => "1" | some true => "2")
  return (if result.panicked then "panic:" else "ok:") ++ symbols
