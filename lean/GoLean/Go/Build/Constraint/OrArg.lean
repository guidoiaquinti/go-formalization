import Init.Data.BitVec.Basic

namespace GoLean.Go.Build.Constraint

private def renderArg (operand : Option (List (BitVec 8) × Bool)) :
    Except Unit (List (BitVec 8)) :=
  match operand with
  | none => .error ()
  | some (bytes, wrap) =>
    .ok (if wrap then 40 :: bytes ++ [41] else bytes)

/-- Go 1.27.0 go/build/constraint/expr.go:127–133.
The flag identifies conjunction operands. -/
def orArg (operand : Option (List (BitVec 8) × Bool)) : Except Unit (List (BitVec 8)) :=
  renderArg operand

/-- Go 1.27.0 go/build/constraint/expr.go:97–103.
The flag identifies disjunction operands. -/
def andArg (operand : Option (List (BitVec 8) × Bool)) : Except Unit (List (BitVec 8)) :=
  renderArg operand

theorem orArg_wrap (bytes : List (BitVec 8)) :
    orArg (some (bytes, true)) = .ok ([40] ++ bytes ++ [41]) := rfl

theorem orArg_plain (bytes : List (BitVec 8)) :
    orArg (some (bytes, false)) = .ok bytes := rfl

theorem orArg_panic : orArg none = .error () := rfl

theorem andArg_wrap (bytes : List (BitVec 8)) :
    andArg (some (bytes, true)) = .ok ([40] ++ bytes ++ [41]) := rfl

theorem andArg_plain (bytes : List (BitVec 8)) :
    andArg (some (bytes, false)) = .ok bytes := rfl

theorem andArg_panic : andArg none = .error () := rfl

end GoLean.Go.Build.Constraint
