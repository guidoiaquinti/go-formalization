namespace GoLean.Go.Types.CheckerOperators

inductive OperatorResult
  | ok (kind : String) (value : Int)
  | error (category : String) (offset : Nat)
  | diagnosed (kind : String) (value : Int) (category : String) (offset : Nat)

def checkerUnary (op : Nat) (n : Int) : OperatorResult :=
  match op with
  | 0 => .ok "int" n
  | 1 => .ok "int" (-n)
  | 2 => .ok "int" (-n-1)
  | 3 => .ok "bool" (if n == 0 then 1 else 0)
  | 4 => .ok "uint8" (255-n)
  | 5 => .error "undefined" 1
  | 6 => .diagnosed "int" (-n-1) "undefined" 0
  | 7 => .error "address" 1
  | _ => .ok "*int" 0

def checkerShift (width kind : Nat) (left count : Int) (right : Bool) (rhsOffset : Nat) :
    OperatorResult :=
  if kind == 1 then .error "operand" 0
  else if count < 0 then .error "count" rhsOffset
  else if kind == 2 then .error "truncated" rhsOffset
  else if count >= (2 : Int)^width then .error "overflow" rhsOffset
  else if count > 1074 then .error "count" rhsOffset
  else .ok "int" (if right then left / (2 : Int)^count.toNat else left * (2 : Int)^count.toNat)

def checkerComparison (op kind : Nat) (a b : Int) (switchCase : Bool) (rhsOffset : Nat) :
    OperatorResult :=
  let actual := if switchCase then 0 else op
  if kind == 2 then .error "mismatch" (if switchCase then 0 else rhsOffset)
  else if kind == 1 && actual > 1 then .error "undefined" 0
  else
    let pass := match actual with
      | 0 => a == b | 1 => a != b | 2 => a < b | 3 => a ≤ b | 4 => a > b | _ => a ≥ b
    .ok "bool" (if pass then 1 else 0)

def checkerIsValidIndex (width kind : Nat) (n : Int) (allowNegative : Bool) :
    OperatorResult :=
  let fits := -(2 : Int)^(width-1) ≤ n && n < (2 : Int)^(width-1)
  if kind == 3 then .error "truncated" 0
  else if kind == 4 then .error "integer" 0
  else if kind == 0 && !fits then .error "overflow" 0
  else if !allowNegative && n < 0 then .error "negative" 0
  else if !fits then .error "overflows-int" 0
  else .ok (if kind == 2 then "uint64" else "int") n

theorem checkerUnary_uint8 : checkerUnary 4 17 = .ok "uint8" 238 := rfl
theorem checkerShift_negative : checkerShift 64 0 1 (-1) false 5 = .error "count" 5 := rfl
theorem checkerComparison_switch : checkerComparison 2 0 1 1 true 4 = .ok "bool" 1 := rfl
theorem checkerIsValidIndex_negative : checkerIsValidIndex 64 0 (-1) false = .error "negative" 0 := rfl

end GoLean.Go.Types.CheckerOperators
