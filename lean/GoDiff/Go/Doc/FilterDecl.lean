import GoDiff.Math.Bits.Tuple
import GoLean.Go.Doc.FilterDecl

open GoLean.Go.Doc

private def spec (kind : Int) (id : Nat) : ListSpec :=
  if kind == 2 || kind == 3 then .other id
  else
    let name := if kind == 1 then [69] else [104]
    .value id ⟨[some name], some 1, true, some .other, false⟩

def main : IO Unit := runTuple fun row => do
  let kind :: rest := row | throw (IO.userError "incomplete declaration row")
  let entries := (rest.drop 2).zipIdx.map fun (cell, idx) => spec cell (idx + 1)
  let delegate : ListSpec → Option Bool := fun
    | .value _ payload => (hasExportedName payload.names).toOption
    | .other id =>
      if (rest.drop 2)[id - 1]? == some 3 then none else some true
  let decl : ExportDecl :=
    match kind with
    | 0 => .other
    | 1 => .gen none
    | 2 => .func none
    | 3 => .func (some none)
    | 4 => .func (some (some (rest.map Int.toNat)))
    | _ => .gen (some ⟨kind == 6, if rest.head? == some 1 then some entries else none,
      (rest[1]?.getD 0).toNat⟩)
  let result := filterDecl decl delegate
  let outcome := match result.keep with
    | .error () => "panic"
    | .ok true => "keep"
    | .ok false => "drop"
  let slots := (result.delegated.map fun data =>
    let backing := (data.backing.map fun ids => String.intercalate "," (ids.map toString)).getD "nil"
    s!"{data.length}:{backing}").getD "-"
  return s!"{outcome}:{slots}"
