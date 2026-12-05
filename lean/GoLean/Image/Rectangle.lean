import GoLean.Image.PointArithmetic

namespace GoLean.Image

structure Rectangle where
  lower : Point
  upper : Point

/-- Go 1.27.0 image/geom.go:275–283. Sorts endpoints independently on each axis. -/
def rect (x0 y0 x1 y1 : Int) : Rectangle :=
  ⟨pt (min x0 x1) (min y0 y1), pt (max x0 x1) (max y0 y1)⟩

/-- Go 1.27.0 image/geom.go:231–239. Sorts an existing rectangle's endpoints. -/
def rectangleCanon (r : Rectangle) : Rectangle :=
  rect r.lower.x r.lower.y r.upper.x r.upper.y

/-- Go 1.27.0 image/geom.go:98–100. -/
def rectangleDx (width : Nat) (r : Rectangle) : Int :=
  (pointSub width r.upper r.lower).x

/-- Go 1.27.0 image/geom.go:103–105. -/
def rectangleDy (width : Nat) (r : Rectangle) : Int :=
  (pointSub width r.upper r.lower).y

/-- Go 1.27.0 image/geom.go:108–113. -/
def rectangleSize (width : Nat) (r : Rectangle) : Point :=
  pointSub width r.upper r.lower

/-- Go 1.27.0 image/geom.go:201–203. The comparisons use the endpoints,
independently of potentially wrapped size differences. -/
def rectangleEmpty (r : Rectangle) : Bool :=
  decide (r.upper.x ≤ r.lower.x ∨ r.upper.y ≤ r.lower.y)

theorem rect_reorder (x0 y0 x1 y1 : Int) :
    rect x0 y0 x1 y1 = rect x1 y1 x0 y0 := by
  simp [rect, Int.min_comm, Int.max_comm]

theorem rectangleCanon_preserves (r : Rectangle)
    (xOrdered : r.lower.x ≤ r.upper.x) (yOrdered : r.lower.y ≤ r.upper.y) :
    rectangleCanon r = r := by
  cases r
  simp_all [rectangleCanon, rect, pt, Int.min_eq_left, Int.max_eq_right]

theorem rectangleDx_size (width : Nat) (r : Rectangle) :
    rectangleDx width r = (rectangleSize width r).x := rfl

theorem rectangleDy_size (width : Nat) (r : Rectangle) :
    rectangleDy width r = (rectangleSize width r).y := rfl

theorem rectangleSize_coordinates (width : Nat) (r : Rectangle) :
    rectangleSize width r = pt (rectangleDx width r) (rectangleDy width r) := rfl

theorem rectangleEmpty_iff (r : Rectangle) :
    rectangleEmpty r = true ↔ r.upper.x ≤ r.lower.x ∨ r.upper.y ≤ r.lower.y := by
  simp [rectangleEmpty]

end GoLean.Image
