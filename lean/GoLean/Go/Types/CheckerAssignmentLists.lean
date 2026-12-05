namespace GoLean.Go.Types.CheckerAssignmentLists

/-- Assign an untyped integer to uint8 or default it to int for any and the blank identifier. -/
def checkerAssignment (target : Nat) (n : Int) : String :=
  if target != 0 then s!"int:{n}"
  else if n < 0 || 255 < n then "overflow@2"
  else s!"uint8:{n}"

/-- Assignment of the typed int variable and the predeclared nil operand. -/
def checkerAssignmentOther (target operand : Nat) : String :=
  if target == 0 then "assignment@2"
  else if operand == 0 then "int"
  else if target == 2 then "nil-use@2"
  else "nil"

/-- Assignment arity and pairing for the two-result call and lists of literals. -/
def checkerAssignVars (lhs rhs : Nat) : String :=
  let targets := if lhs == 0 then 1 else if lhs == 2 then 3 else 2
  let values := if rhs == 2 then 3 else 2
  if targets != values then "arity@2"
  else if rhs == 0 && lhs == 3 then "assignment@2"
  else "ok"

/-- Assertion to an interface is allowed. Concrete targets must supply all required methods. -/
def checkerAssertableTo (requiresM requiresN targetInterface hasM hasN : Bool) : Bool :=
  targetInterface || ((!requiresM || hasM) && (!requiresN || hasN))

end GoLean.Go.Types.CheckerAssignmentLists
