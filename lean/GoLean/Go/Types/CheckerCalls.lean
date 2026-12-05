namespace GoLean.Go.Types.CheckerCalls

private def callDiagnostic (form : Nat) : String :=
  match form with
  | 1 => ":arity@5"
  | 2 => ":arity@13"
  | 3 => ":assignment@7"
  | 4 => ":overflow@4"
  | 6 => ":dots@5"
  | 10 => ":arity@4"
  | 11 => ":dots@7"
  | _ => ""

/-- Ordinary function calls retain the result shape of the callee signature. -/
def checkerCallExpr (form : Nat) : String :=
  let result := if form == 12 then "uint8,bool" else if form ≥ 7 then "no-value" else "int"
  result ++ callDiagnostic form

/-- Argument assignment uses scalar, variadic elements or a variadic slice according to form. -/
def checkerArguments (form : Nat) : String :=
  let result := match form with
    | 0 | 5 => "uint8,bool"
    | 7 => "uint8"
    | 8 => "uint8,bool,bool"
    | 9 => "uint8,[]bool"
    | _ => "ok"
  result ++ callDiagnostic form

/-- A sole tuple-producing expression expands to one operand per result. -/
def checkerExprList (form : Nat) (n : Int) : String :=
  match form with
  | 0 => ""
  | 1 => toString n
  | 2 => "tuple:uint8,bool"
  | 3 => s!"{n},true"
  | _ => "invalid,invalid@2,2"

end GoLean.Go.Types.CheckerCalls
