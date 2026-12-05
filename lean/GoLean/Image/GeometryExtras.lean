import GoLean.Image.Rectangle

namespace GoLean.Image

/-- Go 1.27.0 image/geom.go:19–21. -/
def pointString (p : Point) : String := s!"({p.x},{p.y})"

/-- Go 1.27.0 image/geom.go:93–95. -/
def rectangleString (r : Rectangle) : String :=
  pointString r.lower ++ "-" ++ pointString r.upper

private def modAxis (width : Nat) (coordinate lower span : Int) : Int :=
  let difference := (pointSub width (pt coordinate 0) (pt lower 0)).x
  let remainder := difference.tmod span
  let adjusted := if remainder < 0 then (pointAdd width (pt remainder 0) (pt span 0)).x
    else remainder
  (pointAdd width (pt lower 0) (pt adjusted 0)).x

/-- Go 1.27.0 image/geom.go:51–63. Missing result models the modulo by zero panic. -/
def pointMod (width : Nat) (p : Point) (r : Rectangle) : Option Point :=
  let dx := rectangleDx width r
  let dy := rectangleDy width r
  if dx = 0 ∨ dy = 0 then none
  else some (pt (modAxis width p.x r.lower.x dx) (modAxis width p.y r.lower.y dy))

theorem pointString_coordinates (x y : Int) : pointString (pt x y) = s!"({x},{y})" := rfl

theorem rectangleString_endpoints (r : Rectangle) :
    rectangleString r = pointString r.lower ++ "-" ++ pointString r.upper := rfl

theorem pointMod_zeroSpan (width : Nat) (p : Point) (r : Rectangle)
    (zero : rectangleDx width r = 0 ∨ rectangleDy width r = 0) :
    pointMod width p r = none := by simp [pointMod, zero]

end GoLean.Image
