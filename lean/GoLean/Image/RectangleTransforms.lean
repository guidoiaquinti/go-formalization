import GoLean.Image.RectangleRelations

namespace GoLean.Image

/-- Go 1.27.0 image/geom.go:116–122. -/
def rectangleAdd (width : Nat) (r : Rectangle) (p : Point) : Rectangle :=
  ⟨pointAdd width r.lower p, pointAdd width r.upper p⟩

/-- Go 1.27.0 image/geom.go:124–130. -/
def rectangleSub (width : Nat) (r : Rectangle) (p : Point) : Rectangle :=
  ⟨pointSub width r.lower p, pointSub width r.upper p⟩

private def insetAxis (width : Nat) (lo hi n : Int) : Int × Int :=
  let difference := (pointSub width (pt hi 0) (pt lo 0)).x
  let twice := (pointMul width (pt n 0) 2).x
  if difference < twice then
    let center := ((pointAdd width (pt lo 0) (pt hi 0)).x).tdiv 2
    (center, center)
  else
    ((pointAdd width (pt lo 0) (pt n 0)).x,
      (pointSub width (pt hi 0) (pt n 0)).x)

/-- Go 1.27.0 image/geom.go:134–152. Width, comparison threshold, midpoint
sum and endpoint translations use native signed wrapping. -/
def rectangleInset (width : Nat) (r : Rectangle) (n : Int) : Rectangle :=
  let (x0, x1) := insetAxis width r.lower.x r.upper.x n
  let (y0, y1) := insetAxis width r.lower.y r.upper.y n
  ⟨pt x0 y0, pt x1 y1⟩

inductive RectangleColor where
  | opaque | transparent

/-- Go 1.27.0 image/geom.go:242–247. Models color identity. -/
def rectangleAt (r : Rectangle) (x y : Int) : RectangleColor :=
  if pointIn (pt x y) r then .opaque else .transparent

/-- Go 1.27.0 image/geom.go:250–255. All four channels match. -/
def rectangleRGBA64At (r : Rectangle) (x y : Int) : Nat × Nat × Nat × Nat :=
  let value := if pointIn (pt x y) r then 65535 else 0
  (value, value, value, value)

/-- Go 1.27.0 image/geom.go:258–260. -/
def rectangleBounds (r : Rectangle) : Rectangle := r

/-- Go 1.27.0 image/geom.go:263–265. Tag 16 is Alpha16Model. -/
def rectangleColorModel (_r : Rectangle) : Nat := 16

theorem rectangleAdd_lower (width : Nat) (r : Rectangle) (p : Point) :
    (rectangleAdd width r p).lower = pointAdd width r.lower p := rfl

theorem rectangleSub_upper (width : Nat) (r : Rectangle) (p : Point) :
    (rectangleSub width r p).upper = pointSub width r.upper p := rfl

theorem rectangleInset_collapseX (width : Nat) (r : Rectangle) (n : Int)
    (collapse : rectangleDx width r < (pointMul width (pt n 0) 2).x) :
    (rectangleInset width r n).lower.x = (rectangleInset width r n).upper.x := by
  have xCollapse : (pointSub width (pt r.upper.x 0) (pt r.lower.x 0)).x <
      (pointMul width (pt n 0) 2).x := collapse
  change (insetAxis width r.lower.x r.upper.x n).1 = (insetAxis width r.lower.x r.upper.x n).2
  simp only [insetAxis, xCollapse, ite_true]


theorem rectangleAt_inside (r : Rectangle) (x y : Int) (inside : pointIn (pt x y) r = true) :
    rectangleAt r x y = .opaque := by simp [rectangleAt, inside]

theorem rectangleRGBA64At_outside (r : Rectangle) (x y : Int)
    (outside : pointIn (pt x y) r = false) :
    rectangleRGBA64At r x y = (0, 0, 0, 0) := by
  simp [rectangleRGBA64At, outside]

theorem rectangleBounds_self (r : Rectangle) : rectangleBounds r = r := rfl

theorem rectangleColorModel_alpha16 (r : Rectangle) : rectangleColorModel r = 16 := rfl

end GoLean.Image
