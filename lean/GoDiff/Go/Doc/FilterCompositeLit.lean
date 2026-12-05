import GoDiff.Math.Bits.Tuple
import GoLean.Go.Doc.FilterCompositeLit

open GoLean.Go.Doc

private def reply (tag : Int) : Option Bool :=
  if tag == 2 then none else some (tag == 1)

private def readCell (id : Nat) (row : List Int) : IO (FilterExprCell × (Nat × Int × Int)) := do
  let kind :: keyReply :: nested :: nestedReply :: bytes := row |
    throw (IO.userError "incomplete expression profile")
  let name ← bytes.mapM (wordInput 8)
  let key := if kind == 3 then some (ExprFilterKey.ident ⟨name.map BitVec.toNat, reply keyReply⟩)
    else if kind == 5 || kind == 6 then some .invalid else none
  let composite := if nested == 0 then none else some id
  let identity := if kind == 1 then 0 else if kind == 5 then 100
    else if kind == 2 && nested == 2 then 101 else id
  return (⟨identity, key, composite⟩, id, nested, nestedReply)

private def wire (name : List Nat) : String :=
  s!"{name.length}:{String.intercalate "," (name.map toString)}"

def main : IO Unit := runTuple fun row => do
  let present :: incomplete :: kind :: length :: callback :: exported :: raw := row |
    throw (IO.userError "missing composite fields")
  let entries ← ((raw.splitOn (-1000)).drop 1).zipIdx.mapM fun (cell, id) => readCell (id+1) cell
  let delegate : FilterComposite := fun id callback exported =>
    let child := match entries.find? (fun entry => entry.2.1 == id) with
      | some (_, _, 1, outcome) =>
        let keyed := FilterExprCell.mk 1 (some (.ident ⟨[255, id], reply outcome⟩)) none
        some (CompositeFilterInput.mk (some [keyed, ⟨2, none, none⟩]) 2 (id % 2 == 0))
      | _ => none
    let filtered := filterCompositeLit child callback exported (fun _ _ _ => (false, []))
    (!filtered.panicked, filtered.calls)
  let input := if present == 0 then none else
    some ⟨if kind == 0 then none else some (entries.map Prod.fst), length.toNat, incomplete == 1⟩
  let result := filterCompositeLit input (callback == 1) (exported == 1) delegate
  let status := if result.panicked then "panic" else "ok"
  let size := (result.length.map toString).getD "nil"
  let incomplete := (result.incomplete.map (fun x => if x then "1" else "0")).getD "nil"
  let backing := (result.elements.map (fun ids => String.intercalate "," (ids.map toString))).getD "nil"
  return s!"{status}:{size}:{incomplete}:{backing}@{String.intercalate "|" (result.calls.map wire)}"
