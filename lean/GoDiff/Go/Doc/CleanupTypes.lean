import GoDiff.Math.Bits.Tuple
import GoLean.Go.Doc.CleanupTypes

open GoLean.Go.Doc

private def memberTag (mask id offset key : Nat) : Option Nat :=
  if (mask / 2 ^ key) % 2 == 1 then
    some (if key == 2 then 0 else id * 10 + offset + key)
  else none

private def entry (allDecls : Bool) (row : List Int) : IO CleanupType := do
  let [id, declared, embedded, factories, methods] := row.map Int.toNat
    | throw (IO.userError "invalid cleanupTypes entry")
  return ⟨id, allDecls || id == 4 || id == 5, id == 1 || id == 2,
    declared == 1, embedded == 1, [id * 10 + 1, id * 10 + 2],
    memberTag factories id 3, memberTag methods id 6⟩

def main : IO Unit := runTuple fun row => do
  let allDecls :: dotImport :: initial :: tail := row
    | throw (IO.userError "invalid cleanupTypes header")
  let entries ← ((tail.splitOn (-9)).drop 1).mapM (entry (allDecls == 1))
  let state : CleanupState := ⟨[1, 2], memberTag initial.toNat 0 3,
    fun key => entries.any (fun e => e.key == key)⟩
  let result := cleanupTypes (dotImport == 1) state entries
  let values := String.intercalate "," (result.values.map toString)
  let funcs := String.intercalate "," ((List.range 3).map fun key =>
    (result.functions key).map toString |>.getD "-")
  let types := String.intercalate "," (((List.range 6).map (· + 1)).filter result.types |>.map toString)
  return s!"{values}:{funcs}:{types}"
