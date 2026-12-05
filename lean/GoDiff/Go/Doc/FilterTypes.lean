import GoDiff.Math.Bits.Tuple
import GoLean.Go.Doc.FilterTypes

open GoLean.Go.Doc

private def reply (encoded : Int) : Option Bool :=
  let effect := encoded.toNat % 3
  if effect == 2 then none else some (effect == 1)

private def name (encoded : Int) : List Nat := [encoded.toNat / 3]

private def values (group : List Int) : FilterValueView :=
  if group == [-2] then ⟨0, none⟩ else
    ⟨group.length, some (group.zipIdx.map fun (encoded, id) =>
      if encoded == -1 then none else some ⟨id + 1, [some ⟨name encoded, reply encoded⟩]⟩)⟩

private def funcs (group : List Int) : FilterFuncView :=
  if group == [-2] then ⟨0, none⟩ else
    ⟨group.length, some (group.zipIdx.map fun (encoded, id) =>
      if encoded == -1 then none else some ⟨id + 1, name encoded, reply encoded⟩)⟩

private def readCell (raw : List Int) (id : Nat) : IO (Option FilterTypeCell) := do
  if raw == [-1] then return none
  let [[decl], c, v, f, m] := raw.splitOn (-4)
    | throw (IO.userError "invalid filterTypes cell")
  let declaration := if decl < 0 then none else
    some [.value (some [some ⟨name decl, reply decl⟩])]
  return some ⟨id + 1, declaration, values c, values v, funcs f, funcs m⟩

private def groupWire (len : Nat) (ids : Option (List (Option Nat))) : String :=
  let backing := ids.map (fun entries =>
    String.intercalate "," (entries.map fun id => toString (id.getD 0))) |>.getD "nil"
  s!"{len}:{backing}"

private def cellWire (cell : FilterTypeCell) : String :=
  String.intercalate ";" [
    groupWire cell.consts.length (cell.consts.backing.map (·.map (Option.map FilterValueCell.identity))),
    groupWire cell.vars.length (cell.vars.backing.map (·.map (Option.map FilterValueCell.identity))),
    groupWire cell.funcs.length (cell.funcs.backing.map (·.map (Option.map FilterFuncCell.identity))),
    groupWire cell.methods.length (cell.methods.backing.map (·.map (Option.map FilterFuncCell.identity)))]

def main : IO Unit := runTuple fun row => do
  let kind :: length :: callback :: raw := row | throw (IO.userError "missing view fields")
  let cells ← ((raw.splitOn (-5)).drop 1).zipIdx.mapM fun (cell, id) => readCell cell id
  let result := filterTypes ⟨length.toNat, if kind == 0 then none else some cells⟩ (callback == 1)
  let len := result.length.map toString |>.getD "panic"
  let backing := result.backing.map (fun entries =>
    String.intercalate "," (entries.map fun id => toString (id.getD 0))) |>.getD "nil"
  let updated := String.intercalate "|" (result.updated.map fun cell => cell.map cellWire |>.getD "nil")
  let calls := String.intercalate "," (result.calls.map fun bytes => toString (bytes.headD 0))
  return s!"{len}:{backing}@{updated}@{calls}"
