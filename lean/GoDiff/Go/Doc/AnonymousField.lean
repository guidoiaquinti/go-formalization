import GoDiff.Math.Bits.Tuple
import GoLean.Go.Doc.AnonymousField

open GoLean.Go.Doc

def main : IO Unit := runTuple fun row => do
  let readerMode :: parentMode :: base :: rest := row | throw (IO.userError "missing field profile")
  let [wrappers, raw] := rest.splitOn (-1) | throw (IO.userError "invalid field profile")
  let name := String.ofList (raw.map (Char.ofNat ∘ Int.toNat))
  let expr : BaseTypeExpr :=
    if base == 0 then .ident name
    else if base == 1 then .selector (.ident "pkg") name
    else if base == 2 then .selector (.paren (.ident "pkg")) name
    else .other
  let field := wrappers.foldl (fun running kind =>
    (if kind == 0 then TypeWrapper.star
      else if kind == 1 then .paren else if kind == 2 then .index else .indexList).apply running) expr
  let types : ReaderTypeMap := fun key =>
    if key != raw.map Int.toNat then none else
    if readerMode == 3 then some none
    else if readerMode == 4 || readerMode == 5 then some (some 1)
    else none
  let receiver := if readerMode == 0 then none
    else if readerMode == 1 then some none else some (some types)
  let parent := if parentMode == 0 then none else some (parentMode == 2)
  let observed := recordAnonymousField receiver parent field 2
  let renderName := observed.name.map fun value =>
    String.intercalate "," (value.toList.map (toString ∘ Char.toNat))
  let inserted := observed.inserted.map (toString ∘ Prod.fst)
  let edge := observed.edge.map fun (id, ptr) => s!"{id},{if ptr then 1 else 0}"
  return String.intercalate ":" [
    renderName.getD "-", inserted.getD "-", (observed.marked.map toString).getD "-", edge.getD "-"]
