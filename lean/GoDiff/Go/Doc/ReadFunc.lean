import GoDiff.Math.Bits.Tuple
import GoLean.Go.Doc.ReadFunc

open GoLean.Go.Doc

private def expr (code : Int) : BaseTypeExpr :=
  match code with
  | 0 | 7 => .ident "T"
  | 1 | 8 => .star (.ident "U")
  | 2 => .selector (.ident "pkg") "T"
  | 3 => .ident "int"
  | 4 => .ident "private"
  | 5 => .ident "T"
  | 6 => .ident "_"
  | 9 => .index (.ident "T")
  | 10 => .paren (.ident "U")
  | _ => .other

private def destWire : ReadFuncDestination → String
  | .ordinary => "ordinary"
  | .method name => "method:" ++ name
  | .factory name => "factory:" ++ name

def main : IO Unit := runTuple fun row => do
  let storage :: inputOK :: receiver :: preserve :: all :: typeOK :: param :: seedType :: prior :: results := row
    | throw (IO.userError "incomplete readFunc row")
  let types : ReaderTypeMap := fun key =>
    if key == [84] then
      if seedType == 1 then some (some 1) else if seedType == 2 then some none else none
    else if key == [105, 110, 116] && seedType == 3 then some (some 1) else none
  let reader := if storage == 0 then none else if storage == 1 then some none else some (some types)
  let state : ReadFuncState := {
    reader
    visible := fun name => all == 1 || name == "T" || name == "U"
    predeclared := (· == "int")
    register := fun target =>
      match target with
      | .ordinary => if prior == 1 then some false else if prior == 2 then none else some true
      | _ => some true
  }
  let recv := match receiver with
    | -3 => ReadFuncReceiver.ordinary
    | -2 => .empty
    | -1 => .invalid
    | code => .method (if code == 7 || code == 8 then .other else expr code)
  let params : List (Option TypeParamIdent) := match param with
    | 1 => [some ⟨[84], 1⟩]
    | 2 => [some ⟨[85], 1⟩]
    | 3 => [none]
    | _ => []
  let results := if typeOK == 0 || results.contains (-1) then none else some (results.map expr)
  let input := if inputOK == 0 then none else some (ReadFuncInput.mk recv results params)
  let result := readFunc state input (preserve == 1)
  let target := result.registered.map destWire |>.getD "-"
  let created := ["T", "U", "int", "private"].map fun name => toString (result.newTypes.contains name)
  return s!"{result.panicked}:{result.clearedBody}:{result.clearedDoc}:{target}@{String.intercalate "," created}"
