import GoLean.Go.Build.Constraint.PushNot

namespace GoLean.Go.Build.Constraint

private def splitConj : BoolExpr → List BoolExpr
  | .conj left right => splitConj left ++ splitConj right
  | expr => [expr]

private def splitDisj : BoolExpr → List BoolExpr
  | .disj left right => splitDisj left ++ splitDisj right
  | expr => [expr]

private def renderLiteral (tagName : Nat → String) : BoolExpr → Except Unit String
  | .tag id => .ok (tagName id)
  | .neg (.tag id) => .ok ("!" ++ tagName id)
  | _ => .error ()

/-- Go 1.27.0 go/build/constraint/expr.go:473–533. -/
def plusBuildLines (tagName : Nat → String) (expr : BoolExpr) : Except Unit (List String) := do
  let groups ← (splitConj (pushNot expr false)).mapM fun group =>
    (splitDisj group).mapM fun clause => (splitConj clause).mapM (renderLiteral tagName)
  let maxOr := groups.foldl (fun size group => max size group.length) 0
  let groups := if maxOr == 1 then [[(groups.flatten).flatten]] else groups
  return groups.map fun group =>
    "// +build " ++ String.intercalate " " (group.map (String.intercalate ","))

theorem plusBuildLines_tag (tagName : Nat → String) (id : Nat) :
    plusBuildLines tagName (.tag id) = .ok ["// +build " ++ tagName id] := rfl

theorem plusBuildLines_conjoinedTags (tagName : Nat → String) (x y : Nat) :
    plusBuildLines tagName (.conj (.tag x) (.tag y)) =
      .ok ["// +build " ++ (tagName x ++ "," ++ tagName y)] := by
  simp [plusBuildLines, pushNot, splitConj, splitDisj, renderLiteral, String.intercalate]
  <;> try rfl

end GoLean.Go.Build.Constraint
