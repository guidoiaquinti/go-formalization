import GoDiff.Math.Bits.Tuple
import GoLean.Go.Doc.ASTHelpers

open GoLean.Go.Doc

private def csv [ToString α] (values : List α) : String :=
  String.intercalate "," (values.map toString)

def main : IO Unit := runTuple fun row => do
  let kind :: state :: cap :: copyKind :: pos :: oldPos :: oldSelPos :: name :: selected :: entries := row |
    throw (IO.userError "incomplete AST projection")
  let slice : FieldSlice := ⟨if state == 2 then none else
    some (entries.map fun i => if i < 0 then none else some i.toNat), cap.toNat⟩
  let list := if state == 0 then none else some (if state == 1 then none else some slice)
  let typ := if kind == 1 then FieldsExpr.structureType list else
    if kind == 2 then FieldsExpr.interfaceType list else FieldsExpr.other
  let fieldResult := match fields typ with
    | .error () => "panic"
    | .ok (list, isStruct) =>
      let entries := list.members.map (fun (xs : List (Option Nat)) => csv (xs.map (fun (i : Option Nat) => (i.map toString).getD "-1")))
      s!"{isStruct}:{list.capacity}:{entries.getD "nil"}"
  let id : ConstIdent := ⟨[name.toNat], oldPos⟩
  let sel : ConstIdent := ⟨[selected.toNat], oldSelPos⟩
  let copyInput := match copyKind with
    | 1 => ConstTypeExpr.ident (some id)
    | 2 => ConstTypeExpr.selector (some (some (some id), some sel))
    | 3 => ConstTypeExpr.selector (some (none, some sel))
    | 4 => ConstTypeExpr.ident none
    | 5 => ConstTypeExpr.selector none
    | 6 => ConstTypeExpr.selector (some (some none, some sel))
    | 7 => ConstTypeExpr.selector (some (some (some id), none))
    | 8 => ConstTypeExpr.selector (some (none, none))
    | _ => ConstTypeExpr.other
  let copyResult := match copyConstType copyInput pos with
    | .error () => "panic"
    | .ok none => "nil"
    | .ok (some (.ident id)) => s!"i:T{csv id.name}:{id.pos}"
    | .ok (some (.selector id sel)) => s!"s:T{csv id.name}:{id.pos}:T{csv sel.name}:{sel.pos}"
  return s!"{fieldResult} | {copyResult}"
