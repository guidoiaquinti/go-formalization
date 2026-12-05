import GoDiff.Math.Bits.Tuple
import GoLean.Go.Doc.FilterFuncs

open GoLean.Go.Doc

private def readCells : List Int → IO (List (Option FilterFuncCell))
  | [] => pure []
  | -1 :: rest => (none :: ·) <$> readCells rest
  | id :: response :: size :: rest => do
    if id < 1 || size < 0 || rest.length < size.toNat then
      throw (IO.userError "invalid filter function cell")
    let name ← (rest.take size.toNat).mapM (wordInput 8)
    let cells ← readCells (rest.drop size.toNat)
    return some ⟨id.toNat, name.map BitVec.toNat, if response < 0 then none else some (response == 1)⟩ :: cells
  | _ => throw (IO.userError "truncated filter function cell")
  termination_by row => row.length
  decreasing_by all_goals (simp_wf <;> (try simp) <;> omega)

def main : IO Unit := runTuple fun row => do
  let kind :: length :: callback :: raw := row | throw (IO.userError "missing view fields")
  let cells ← readCells raw
  let result := filterFuncs ⟨length.toNat, if kind == 0 then none else some cells⟩ (callback == 1)
  let length := result.length.map toString |>.getD "panic"
  let backing := result.backing.map (fun cells => String.intercalate "," (cells.map fun cell =>
    toString (cell.map FilterFuncCell.identity |>.getD 0))) |>.getD "nil"
  let calls := result.calls.map fun name =>
    toString name.length ++ ":" ++ String.intercalate "," (name.map toString)
  return s!"{length}:{backing}@{String.intercalate "|" calls}"
