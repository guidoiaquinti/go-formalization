namespace GoLean.Go.Build.Constraint

inductive BoolExpr where
  | tag (id : Nat)
  | neg (child : BoolExpr)
  | conj (left right : BoolExpr)
  | disj (left right : BoolExpr)

def BoolExpr.eval (tagValue : Nat → Bool) : BoolExpr → Bool
  | .tag id => tagValue id
  | .neg child => !child.eval tagValue
  | .conj left right => left.eval tagValue && right.eval tagValue
  | .disj left right => left.eval tagValue || right.eval tagValue

/-- Go 1.27.0 go/build/constraint/expr.go:538–570.
Models expression shape. Reusing an unchanged node gives the same tree. -/
def pushNot : BoolExpr → Bool → BoolExpr
  | .tag id, false => .tag id
  | .tag id, true => .neg (.tag id)
  | .neg child, negate => pushNot child (!negate)
  | .conj left right, false => .conj (pushNot left false) (pushNot right false)
  | .conj left right, true => .disj (pushNot left true) (pushNot right true)
  | .disj left right, false => .disj (pushNot left false) (pushNot right false)
  | .disj left right, true => .conj (pushNot left true) (pushNot right true)

def BoolExpr.tagsOnlyNegated : BoolExpr → Bool
  | .tag _ | .neg (.tag _) => true
  | .neg _ => false
  | .conj left right | .disj left right => left.tagsOnlyNegated && right.tagsOnlyNegated

theorem pushNot_tagsOnly (expr : BoolExpr) (negate : Bool) :
    (pushNot expr negate).tagsOnlyNegated = true := by
  induction expr generalizing negate <;> cases negate <;>
    simp_all [pushNot, BoolExpr.tagsOnlyNegated]

theorem pushNot_eval (expr : BoolExpr) (negate : Bool) (tagValue : Nat → Bool) :
    (pushNot expr negate).eval tagValue =
      (if negate then !(expr.eval tagValue) else expr.eval tagValue) := by
  induction expr generalizing negate <;> cases negate <;>
    simp_all [pushNot, BoolExpr.eval, Bool.not_and, Bool.not_or]

end GoLean.Go.Build.Constraint
