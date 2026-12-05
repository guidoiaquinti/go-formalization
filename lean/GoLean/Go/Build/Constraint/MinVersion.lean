import GoLean.Go.Build.Constraint.OrVersion

namespace GoLean.Go.Build.Constraint

inductive VersionExpr where
  | absent
  | tag (version : Int)
  | neg (child : VersionExpr)
  | conj (left right : VersionExpr)
  | disj (left right : VersionExpr)

/-- Go 1.27.0 go/build/constraint/vers.go:43–80.
Tag lookup supplies the result of the signed native-width decimal conversion.
Negation of the smallest native int wraps back to itself. -/
def minVersion (minInt : Int) : VersionExpr → Int → Int
  | .absent, _ => -1
  | .tag version, sign => if sign < 0 then -1 else version
  | .neg child, sign => minVersion minInt child (if sign == minInt then sign else -sign)
  | .conj left right, sign =>
    let combine := if sign < 0 then orVersion else andVersion
    combine (minVersion minInt left sign) (minVersion minInt right sign)
  | .disj left right, sign =>
    let combine := if sign < 0 then andVersion else orVersion
    combine (minVersion minInt left sign) (minVersion minInt right sign)

theorem minVersion_negatedTag (minInt version sign : Int) (h : sign < 0) :
    minVersion minInt (.tag version) sign = -1 := by simp [minVersion, h]

theorem minVersion_conjunction (minInt sign : Int) (left right : VersionExpr)
    (h : 0 ≤ sign) :
    minVersion minInt (.conj left right) sign =
      max (minVersion minInt left sign) (minVersion minInt right sign) := by
  simp [minVersion, Int.not_lt.mpr h, andVersion_max]

theorem minVersion_minIntNegation (minInt : Int) (child : VersionExpr) :
    minVersion minInt (.neg child) minInt = minVersion minInt child minInt := by
  simp [minVersion]

/-- Go 1.27.0 go/build/constraint/vers.go:30–39. -/
def goVersion (minInt : Int) (expr : VersionExpr) : String :=
  let version := minVersion minInt expr 1
  if version < 0 then "" else if version == 0 then "go1" else "go1." ++ toString version

theorem goVersion_negative (minInt : Int) (expr : VersionExpr)
    (h : minVersion minInt expr 1 < 0) : goVersion minInt expr = "" := by
  simp [goVersion, h]

theorem goVersion_zero (minInt : Int) (expr : VersionExpr)
    (h : minVersion minInt expr 1 = 0) : goVersion minInt expr = "go1" := by
  simp [goVersion, h]

theorem goVersion_positive (minInt : Int) (expr : VersionExpr)
    (h : 0 < minVersion minInt expr 1) :
    goVersion minInt expr = "go1." ++ toString (minVersion minInt expr 1) := by
  have hn := Int.not_lt.mpr (Int.le_of_lt h)
  have hz : minVersion minInt expr 1 ≠ 0 := Ne.symm (Int.ne_of_lt h)
  simp [goVersion, hn, hz]

end GoLean.Go.Build.Constraint
