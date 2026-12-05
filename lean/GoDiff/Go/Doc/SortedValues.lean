import GoDiff.Math.Bits.Tuple
import GoLean.Go.Doc.SortedValues

open GoLean.Go.Doc

private def cell (row : List Int) : IO (Option SortedValueCell) := do
  if row == [0] then return none
  let id :: token :: order :: kind :: name := row | throw (IO.userError "incomplete value")
  let name ← name.mapM (wordInput 8)
  let name := name.map BitVec.toNat
  let decl := if kind == 0 then none
    else some ⟨token, if kind == 1 then [.value [some name, none]]
      else if kind == 2 then [.other, .nilValue]
      else if kind == 3 then [.other]
      else if kind == 4 then [.value []]
      else if kind == 5 then [.value [none]]
      else [.nilValue]⟩
  return some ⟨id.toNat, decl, order⟩

def main : IO Unit := runTuple fun row => do
  let [width, token] :: raw := row.splitOn (-9) | throw (IO.userError "missing sorting profile")
  let cells ← raw.mapM cell
  return match sortedValues width.toNat cells token with
    | .error () => "panic"
    | .ok sorted => s!"{sorted.capacity}:" ++
      String.intercalate "," (sorted.values.map (toString ∘ SortedValueCell.identity))
