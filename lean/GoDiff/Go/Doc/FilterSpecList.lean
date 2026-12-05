import GoDiff.Math.Bits.Tuple
import GoLean.Go.Doc.FilterSpecList

open GoLean.Go.Doc

private def projectedType (id : Nat) (kind : Int) : Option ConstTypeExpr :=
  let qual : ConstIdent := ⟨[112, 107, 103], 300 + id⟩
  let ident : ConstIdent := ⟨[84], 300 + id⟩
  let sel : ConstIdent := ⟨[84], 400 + id⟩
  match kind with
  | 0 => none
  | 1 => some (.ident (some ident))
  | 2 => some (.selector (some (some (some qual), some sel)))
  | 3 => some .other
  | 4 => some (.ident none)
  | 5 => some (.selector none)
  | 6 => some (.selector (some (none, some sel)))
  | _ => some (.selector (some (some (some qual), none)))

private def cell (id : Nat) (row : List Int) : IO (ListSpec × Nat) := do
  let kind :: typ :: rhs :: names := row | throw (IO.userError "incomplete ValueSpec record")
  if kind != 0 then return (.other (if kind == 2 then 0 else if kind == 3 then 100 else id),
    if kind == 1 then id else 0)
  let decoded := names.map fun n =>
    if n < 0 then none else
    some (if n == 0 then [104] else if n == 1 then [69] else if n == 2 then [206, 169] else [255])
  let start := if (names.head?.getD (-1)) < 0 then none else some (100 + (id : Int))
  return (.value id ⟨decoded, start, rhs == 1, projectedType id typ, false⟩, 0)

private def showType (typ : Option ConstTypeExpr) : String :=
  match typ with
  | none => "0"
  | some (.ident (some id)) => s!"1,{id.pos}"
  | some (.selector (some (some (some q), some s))) => s!"2,{q.pos},{s.pos}"
  | some .other => "3"
  | some (.ident none) => "4"
  | some (.selector none) => "5"
  | some (.selector (some (none, _))) => "6"
  | some (.selector (some (some _, none))) => "7"
  | _ => "invalid"

def main : IO Unit := runTuple fun row => do
  let tokenConst :: nonnil :: length :: rest := row | throw (IO.userError "invalid filterSpecList row")
  let entries ← ((rest.splitOn (-9)).drop 1).zipIdx.mapM fun (fields, id) => cell (id + 1) fields
  let imports := (entries.map Prod.snd).filter (· != 0)
  let delegate : ListSpec → Option Bool := fun
    | .other 100 => none
    | .other id => some (imports.contains id)
    | .value _ spec =>
      if spec.names.any Option.isNone then none else (hasExportedName spec.names).toOption
  let result := filterSpecList (tokenConst == 1)
    (if nonnil == 1 then some (entries.map Prod.fst) else none) length.toNat delegate
  let backing := (result.backing.map fun ids => String.intercalate "," (ids.map toString)).getD "nil"
  let prepared := String.intercalate "|" (result.prepared.map fun
    | .other _ => "-"
    | .value _ spec => showType spec.typ ++ (if spec.copied then ",copy" else ",old"))
  return s!"{if result.panicked then "panic" else "ok"}:{result.length}:{backing}@{prepared}"
