import GoDiff.Math.Bits.Tuple
import GoLean.Go.Doc.FilterFieldList

open GoLean.Go.Doc

private structure FieldWorld where
  marked : List Nat
  edges : List (Nat × Bool)
  remembered : Nat
  filtered : List Nat

private def field (id : Nat) (args : List Int) : IO (Option FilterField × Int) := do
  let kind :: length :: raw := args | throw (IO.userError "incomplete field profile")
  if kind < 0 then return (none, kind)
  let names := raw.zipIdx.map fun (name, index) =>
    if name < 0 then none else
    some (IdentCell.source (index+1) (if name == 0 then [104]
      else if name == 1 then [77] else if name == 2 then [206,169] else [255]))
  return (some ⟨id, ⟨length.toNat, if raw.isEmpty then none else some names⟩⟩, kind)

private def delegate (kinds : List Int) : FieldFilterDelegates FieldWorld :=
  let kind := fun id : Nat => kinds[id - 1]?.getD (-1)
  {
    recordAnonymous := fun receiver parent id state =>
      let k := kind id
      if k == 8 || k == 9 then (none, state) else
      let code := if k == 2 || k == 5 || k == 10 then 1
        else if k == 3 then 2 else if k == 4 || k == 6 || k == 11 then 3 else 0
      let name := if code == 1 then [65] else if code == 2 then [97] else if code == 3 then [105,110,116] else []
      if code == 0 || k == 5 || k == 6 || parent.isNone then (some name, state)
      else if !receiver then (none, state)
      else
        let marked := {state with marked := code :: state.marked}
        if parent == some 2 then (none, marked)
        else (some name, {marked with edges := (code, k == 10 || k == 11) :: marked.edges})
    remember := fun receiver _ _ state =>
      if receiver then (false, {state with remembered := state.remembered + 1}) else (true, state)
    filterType := fun _ id state =>
      if kind id == 9 then (true, state)
      else if kind id == 1 then (false, {state with filtered := state.filtered ++ [id]})
      else (false, state)
  }

private def showIdent : Option IdentCell → Nat
  | none => 0
  | some (.source id _) => id
  | some .underscore => 999

private def wire (ids : List Nat) : String := String.intercalate "," (ids.map toString)

def main : IO Unit := runTuple fun row => do
  let receiver :: parent :: owner :: view :: nonnil :: length :: raw := row |
    throw (IO.userError "invalid filterFieldList row")
  let entries ← ((raw.splitOn (-9)).drop 1).zipIdx.mapM fun (fields, id) => field (id+1) fields
  let input := if view == 0 then none else some ⟨
    if nonnil == 0 then none else some (entries.map Prod.fst), length.toNat⟩
  let initial : FieldWorld := ⟨[], [], 0, []⟩
  let result := filterFieldList (receiver == 1)
    (if parent == 0 then none else some parent.toNat) (if owner == 1 then some 1 else none)
    input initial (delegate (entries.map Prod.snd))
  let names := String.intercalate "|" (result.fields.map fun
    | none => "-"
    | some field => s!"{field.names.length}," ++
      ((field.names.backing.map (wire ∘ List.map showIdent)).getD "nil"))
  let marked := wire ([1, 2, 3].filter result.state.marked.contains)
  let edges := String.intercalate "," ([1, 2, 3].map fun k =>
    match result.state.edges.lookup k with | none => "-" | some false => "0" | some true => "1")
  return String.intercalate ":" [
    if result.panicked then "panic" else "ok",
    (result.removed.map (fun x => if x then "1" else "0")).getD "-",
    (result.length.map toString).getD "-",
    (result.backing.map (wire ∘ List.map (·.getD 0))).getD "nil",
    names, marked, edges, toString result.state.remembered, wire result.state.filtered]
