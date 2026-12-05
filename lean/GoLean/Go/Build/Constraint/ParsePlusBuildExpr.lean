namespace GoLean.Go.Build.Constraint

inductive LegacyExpr where
  | tag (bytes : List Nat)
  | neg (child : LegacyExpr)
  | conj (left right : LegacyExpr)
  | disj (left right : LegacyExpr)

private def ignoreTag : LegacyExpr := .tag [105, 103, 110, 111, 114, 101]

private def legacyTag (bytes : List Nat) (valid : Bool) : LegacyExpr :=
  if valid then .tag bytes else ignoreTag

/-- The Boolean supplies the tag classification after removing one leading !. -/
def legacyLiteral (literal : List Nat × Bool) : LegacyExpr :=
  match literal.1 with
  | [33] | 33 :: 33 :: _ => ignoreTag
  | 33 :: rest => .neg (legacyTag rest literal.2)
  | bytes => legacyTag bytes literal.2

private def legacyClause (literals : List (List Nat × Bool)) : LegacyExpr :=
  match literals.map legacyLiteral with
  | [] => ignoreTag
  | first :: rest => rest.foldl LegacyExpr.conj first

/-- Go 1.27.0 go/build/constraint/expr.go:401–454.
Fields and comma splitting supply nonempty clauses. On that domain, the
number of binary operators is the total number of literals minus one. -/
def parsePlusBuildExpr (clauses : List (List (List Nat × Bool))) : Except Unit LegacyExpr :=
  if (clauses.map List.length).sum > 101 then .error ()
  else
    match clauses.map legacyClause with
    | [] => .ok ignoreTag
    | first :: rest => .ok (rest.foldl LegacyExpr.disj first)

theorem parsePlusBuildExpr_complex (clauses : List (List (List Nat × Bool)))
    (h : (clauses.map List.length).sum > 101) :
    parsePlusBuildExpr clauses = .error () := by
  simp [parsePlusBuildExpr, h]

theorem parsePlusBuildExpr_empty :
    parsePlusBuildExpr [] = .ok (.tag [105, 103, 110, 111, 114, 101]) := rfl

end GoLean.Go.Build.Constraint
