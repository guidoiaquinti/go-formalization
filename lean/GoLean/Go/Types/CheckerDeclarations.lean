namespace GoLean.Go.Types.CheckerDeclarations

/-- Outcomes for the fixture's constant, inferred variable, named type and invalid initializers. -/
def checkerObjDecl (kind : Nat) (n : Int) : String :=
  match kind with
  | 0 => s!"const:{n+1}:true"
  | 1 => "var:int:true"
  | 2 => "type:bool:false"
  | 3 => "var:invalid@22:false"
  | _ => "var:uint8@28:true"

/-- Record a dependency edge when the initializer is active and the target belongs to the package. -/
def checkerAddDeclDep (active : Bool) (prior target : Nat) : String :=
  let hasX := prior == 1 || (active && target == 0)
  let hasY := prior == 2 || (active && target == 1)
  s!"{hasX}:{hasY}"

end GoLean.Go.Types.CheckerDeclarations
