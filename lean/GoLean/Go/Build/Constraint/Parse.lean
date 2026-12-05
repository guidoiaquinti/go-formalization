import GoLean.Go.Build.Constraint.IsGoBuild
import GoLean.Go.Build.Constraint.IsPlusBuild

namespace GoLean.Go.Build.Constraint

/-- Go 1.27.0 go/build/constraint/expr.go:153–161.
The delegates return complete parse outcomes, including partial results. -/
def parseConstraint (line : List (BitVec 8))
    (modern legacy : List (BitVec 8) → α) (notConstraint : α) : α :=
  match splitGoBuild line with
  | some text => modern text
  | none =>
    match splitPlusBuild line with
    | some text => legacy text
    | none => notConstraint

theorem parseConstraint_modern (line text : List (BitVec 8))
    (modern legacy : List (BitVec 8) → α) (failure : α)
    (h : splitGoBuild line = some text) :
    parseConstraint line modern legacy failure = modern text := by
  simp [parseConstraint, h]

theorem parseConstraint_legacy (line text : List (BitVec 8))
    (modern legacy : List (BitVec 8) → α) (failure : α)
    (h : splitGoBuild line = none) (hl : splitPlusBuild line = some text) :
    parseConstraint line modern legacy failure = legacy text := by
  simp [parseConstraint, h, hl]

theorem parseConstraint_reject (line : List (BitVec 8))
    (modern legacy : List (BitVec 8) → α) (failure : α)
    (h : splitGoBuild line = none) (hl : splitPlusBuild line = none) :
    parseConstraint line modern legacy failure = failure := by
  simp [parseConstraint, h, hl]

end GoLean.Go.Build.Constraint
