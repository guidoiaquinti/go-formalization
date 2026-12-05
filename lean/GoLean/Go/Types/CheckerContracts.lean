namespace GoLean.Go.Types.CheckerContracts

def checkerAllowVersion (effective required : Int) : Bool :=
  effective < 0 || effective ≥ required

inductive ArityDiagnostic
  | none
  | missingType
  | excessOwn (index : Nat)
  | excessInherited
  | missingInitializer (index : Nat)

def checkerArityMatch (lhs own : Nat) (initializer : Option Nat) (hasType : Bool) :
    ArityDiagnostic :=
  let rhs := initializer.getD own
  if initializer.isNone && rhs == 0 then
    if hasType then .none else .missingType
  else if lhs < rhs then
    if lhs < own then .excessOwn lhs else .excessInherited
  else if lhs > rhs && (initializer.isSome || rhs != 1) then .missingInitializer rhs
  else .none

inductive BoundSyntax
  | other | tilde | union

def checkerBound (form : BoundSyntax) (wasInterface : Bool) : String :=
  match form with
  | .tilde | .union => "implicit"
  | .other => if wasInterface then "interface" else "concrete"

theorem checkerAllowVersion_unconfigured (required : Int) :
    checkerAllowVersion (-1) required = true := rfl
theorem checkerArityMatch_singleRhs : checkerArityMatch 3 1 none false = .none := rfl
theorem checkerBound_union : checkerBound .union false = "implicit" := rfl

end GoLean.Go.Types.CheckerContracts
