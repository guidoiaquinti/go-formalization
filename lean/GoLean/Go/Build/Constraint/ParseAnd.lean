namespace GoLean.Go.Build.Constraint

inductive AndOperand (α : Type) where
  | term (value : α)
  | join (left right : AndOperand α)

/-- Go 1.27.0 go/build/constraint/expr.go:246–252.
The first result is the initial operand. Each continuation represents a
further operand read after the lookahead matched &&. -/
def parseAnd (first : Except ε α) (continuation : List (Except ε α)) :
    Except ε (AndOperand α) := do
  let value ← first
  continuation.foldlM (fun left next => next.map (fun right => .join left (.term right)))
    (.term value)

theorem parseAnd_leftAssociation (a b c : α) :
    parseAnd (.ok a : Except ε α) [.ok b, .ok c] =
      .ok (.join (.join (.term a) (.term b)) (.term c)) := rfl

theorem parseAnd_operandFailure (a : α) (error : ε) :
    parseAnd (.ok a) [.error error] = .error error := rfl

/-- Go 1.27.0 go/build/constraint/expr.go:235–241.
The same fold groups conjunction results separated by disjunction tokens. -/
def parseOr (first : Except ε α) (continuation : List (Except ε α)) :
    Except ε (AndOperand α) :=
  parseAnd first continuation

theorem parseOr_leftAssociation (a b c : α) :
    parseOr (.ok a : Except ε α) [.ok b, .ok c] =
      .ok (.join (.join (.term a) (.term b)) (.term c)) := rfl

theorem parseOr_operandFailure (a : α) (error : ε) :
    parseOr (.ok a) [.error error] = .error error := rfl

/-- Go 1.27.0 go/build/constraint/expr.go:213–229.
The delegated parser provides its expression or syntax failure. A trailing
token is diagnosed after the named expression result has been assigned. -/
def parseExpr (parsed : Except (Nat × String) (α × Nat × String)) :
    Option α × Option (Nat × String) :=
  match parsed with
  | .error problem => (none, some problem)
  | .ok (expr, offset, token) =>
    if token = "" then (some expr, none) else (some expr, some (offset, "unexpected token " ++ token))

theorem parseExpr_trailing (expr : α) (offset : Nat) (token : String) (h : token ≠ "") :
    parseExpr (.ok (expr, offset, token)) =
      (some expr, some (offset, "unexpected token " ++ token)) := by
  simp [parseExpr, h]

theorem parseExpr_syntaxFailure (problem : Nat × String) :
    parseExpr (.error problem : Except (Nat × String) (α × Nat × String)) =
      (none, some problem) := rfl

end GoLean.Go.Build.Constraint
