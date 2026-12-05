import GoDiff.Math.Bits.Tuple
import GoLean.Go.Doc.FilterValues

open GoLean.Go.Doc

private def readNames (count : Nat) (row : List Int) : IO (List (Option ValueFilterCall) × List Int) :=
  match count, row with
  | 0, row => pure ([], row)
  | count + 1, -1 :: rest => do
    let (tail, row) ← readNames count rest
    return (none :: tail, row)
  | count + 1, size :: response :: rest => do
    if size < 0 || rest.length < size.toNat then throw (IO.userError "invalid filter value name")
    let name ← (rest.take size.toNat).mapM (wordInput 8)
    let (tail, row) ← readNames count (rest.drop size.toNat)
    return (some ⟨name.map BitVec.toNat, if response < 0 then none else some (response == 1)⟩ :: tail, row)
  | _, _ => throw (IO.userError "truncated filter value name")

private def readCells (count : Nat) (row : List Int) : IO (List (Option FilterValueCell)) :=
  match count, row with
  | 0, [] => pure []
  | count + 1, 0 :: rest => (none :: ·) <$> readCells count rest
  | count + 1, id :: names :: rest => do
    if id < 1 || names < 0 then throw (IO.userError "invalid filter value cell")
    let (names, rest) ← readNames names.toNat rest
    return some ⟨id.toNat, names⟩ :: (← readCells count rest)
  | _, _ => throw (IO.userError "truncated filter value cell")

def main : IO Unit := runTuple fun row => do
  let kind :: length :: callback :: capacity :: raw := row |
    throw (IO.userError "missing view fields")
  let cells ← readCells capacity.toNat raw
  let result := filterValues ⟨length.toNat, if kind == 0 then none else some cells⟩ (callback == 1)
  let length := result.length.map toString |>.getD "panic"
  let backing := result.backing.map (fun cells => String.intercalate "," (cells.map fun cell =>
    toString (cell.map FilterValueCell.identity |>.getD 0))) |>.getD "nil"
  let calls := result.calls.map fun name =>
    toString name.length ++ ":" ++ String.intercalate "," (name.map toString)
  return s!"{length}:{backing}@{String.intercalate "|" calls}"
