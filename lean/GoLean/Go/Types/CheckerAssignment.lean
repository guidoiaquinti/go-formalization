namespace GoLean.Go.Types.CheckerAssignment

/-- Conversion of ordinary untyped constants to uint8. -/
def checkerConvertUntyped (kind : Nat) (n : Int) : String :=
  match kind with
  | 0 => if n < 0 || n > 255 then "overflow@0" else s!"uint8:{n}"
  | 1 => "truncated@0"
  | _ => "conversion@0"

/-- Assignment to a uint8 variable with the precomputed right-hand operand. -/
def checkerAssignVar (kind : Nat) (n : Int) : String :=
  if kind ≥ 2 then "assignment@0" else checkerConvertUntyped kind n

/-- Count diagnostic at the first right-hand expression, with the callee shown for a sole call. -/
def checkerAssignError (soleCall : Bool) (lhs rhs offset : Nat) : String :=
  let vars := if lhs == 1 then "variable" else "variables"
  let vals := if rhs == 1 then "value" else "values"
  let callee := if soleCall then "f returns " else ""
  s!"assignment mismatch: {lhs} {vars} but {callee}{rhs} {vals}@{offset}"

end GoLean.Go.Types.CheckerAssignment
