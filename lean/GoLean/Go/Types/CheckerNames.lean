namespace GoLean.Go.Types.CheckerNames

/-- Declaration result for fresh, blank, duplicate, shadowed, and implicit names. -/
def checkerDeclare (form offset : Nat) : String :=
  match form with
  | 1 => "no-binding:def"
  | 2 => s!"duplicate@{offset}"
  | 4 => "binding:no-def"
  | _ => "binding:def"

/-- Operand classification after looking up an ordinary identifier in the fixture scopes. -/
def checkerIdent (localScope : Bool) (kind offset : Nat) (wantType : Bool) : String :=
  if wantType && kind ≤ 1 then s!"not-type@{offset}" else
  match kind with
  | 0 => if localScope then "var:bool" else "var:int"
  | 1 => "const:untyped int:7"
  | 2 => "type:probe/names.T"
  | 3 => s!"undefined@{offset}"
  | 4 => s!"blank@{offset}"
  | _ => "type:int"

/-- Use evaluates both supplied arguments and retains valid variable uses after a failure. -/
def checkerUse (first second offset : Nat) : String :=
  let isUse := fun kind => kind == 2 || kind == 5
  let uses := (if isUse first then 1 else 0) + (if isUse second then 1 else 0)
  let left := if first == 3 then s!":{offset}" else ""
  let right := if second == 3 then s!":{offset+1}" else ""
  s!"{first != 3 && second != 3}:{uses}{left}{right}"

end GoLean.Go.Types.CheckerNames
