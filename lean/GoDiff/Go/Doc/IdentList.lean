import GoDiff.Math.Bits.Tuple
import GoLean.Go.Doc.IdentList

open GoLean.Go.Doc

private def parseCells : List Int → IO (List (Option IdentCell))
  | [] => pure []
  | -1 :: rest => (none :: ·) <$> parseCells rest
  | id :: len :: rest => do
    if id < 1 || len < 0 || rest.length < len.toNat then throw (IO.userError "invalid cell")
    let bytes ← (rest.take len.toNat).mapM (wordInput 8)
    let cells ← parseCells (rest.drop len.toNat)
    return some (.source id.toNat (bytes.map BitVec.toNat)) :: cells
  | _ => throw (IO.userError "missing name length")
  termination_by row => row.length
  decreasing_by all_goals (simp_wf <;> (try simp) <;> omega)

private def wire (view : IdentView) : String :=
  match view.backing with
  | none => "nil"
  | some cells => String.intercalate "," (cells.map fun
    | none => "-1"
    | some .underscore => "0"
    | some (.source id _) => toString id)

def main : IO Unit := runTuple fun row => do
  let kind :: length :: cells := row | throw (IO.userError "missing slice fields")
  let backing ← parseCells cells
  let view : IdentView := ⟨length.toNat, if kind == 0 then none else some backing⟩
  let (retained, filtered) := filterIdentList view
  let (found, updated) := updateIdentList view
  let filterResult := retained.map toString |>.getD "panic"
  let updateResult := found.map toString |>.getD "panic"
  return s!"{filterResult}:{wire filtered} | {updateResult}:{wire updated}"
