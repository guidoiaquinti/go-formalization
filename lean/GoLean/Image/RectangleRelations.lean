import GoLean.Image.Rectangle

namespace GoLean.Image

/-- Go 1.27.0 image/geom.go:66–68. -/
def pointEq (p q : Point) : Bool := p.x == q.x && p.y == q.y

/-- Go 1.27.0 image/geom.go:44–47. Upper edges are exclusive. -/
def pointIn (p : Point) (r : Rectangle) : Bool :=
  decide (r.lower.x ≤ p.x ∧ p.x < r.upper.x ∧ r.lower.y ≤ p.y ∧ p.y < r.upper.y)

/-- Go 1.27.0 image/geom.go:207–209. -/
def rectangleEq (r s : Rectangle) : Bool :=
  (pointEq r.lower s.lower && pointEq r.upper s.upper) ||
    (rectangleEmpty r && rectangleEmpty s)

/-- Go 1.27.0 image/geom.go:219–228. Empty rectangles are always contained. -/
def rectangleIn (r s : Rectangle) : Bool :=
  rectangleEmpty r ||
    decide (s.lower.x ≤ r.lower.x ∧ r.upper.x ≤ s.upper.x ∧
      s.lower.y ≤ r.lower.y ∧ r.upper.y ≤ s.upper.y)

/-- Go 1.27.0 image/geom.go:212–217. -/
def rectangleOverlaps (r s : Rectangle) : Bool :=
  !rectangleEmpty r && !rectangleEmpty s &&
    decide (r.lower.x < s.upper.x ∧ s.lower.x < r.upper.x ∧
      r.lower.y < s.upper.y ∧ s.lower.y < r.upper.y)

/-- Go 1.27.0 image/geom.go:154–175. Empty intersections use the zero rectangle. -/
def rectangleIntersect (r s : Rectangle) : Rectangle :=
  let intersection : Rectangle :=
    ⟨pt (max r.lower.x s.lower.x) (max r.lower.y s.lower.y),
      pt (min r.upper.x s.upper.x) (min r.upper.y s.upper.y)⟩
  if rectangleEmpty intersection then ⟨pt 0 0, pt 0 0⟩ else intersection

/-- Go 1.27.0 image/geom.go:178–198. An empty operand contributes no bounds. -/
def rectangleUnion (r s : Rectangle) : Rectangle :=
  if rectangleEmpty r then s
  else if rectangleEmpty s then r
  else
    ⟨pt (min r.lower.x s.lower.x) (min r.lower.y s.lower.y),
      pt (max r.upper.x s.upper.x) (max r.upper.y s.upper.y)⟩

theorem pointEq_refl (p : Point) : pointEq p p = true := by simp [pointEq]

theorem pointIn_upperX (p : Point) (r : Rectangle) (edge : r.upper.x ≤ p.x) :
    pointIn p r = false := by
  simp [pointIn, Int.not_lt.mpr edge]

theorem rectangleEq_empty (r s : Rectangle) (emptyR : rectangleEmpty r = true)
    (emptyS : rectangleEmpty s = true) : rectangleEq r s = true := by
  simp [rectangleEq, emptyR, emptyS]

theorem rectangleIn_empty (r s : Rectangle) (emptyR : rectangleEmpty r = true) :
    rectangleIn r s = true := by simp [rectangleIn, emptyR]

theorem rectangleOverlaps_empty (r s : Rectangle) (emptyR : rectangleEmpty r = true) :
    rectangleOverlaps r s = false := by simp [rectangleOverlaps, emptyR]

theorem rectangleIntersect_comm (r s : Rectangle) :
    rectangleIntersect r s = rectangleIntersect s r := by
  simp [rectangleIntersect, Int.min_comm, Int.max_comm]

theorem rectangleUnion_empty (r s : Rectangle) (emptyR : rectangleEmpty r = true) :
    rectangleUnion r s = s := by simp [rectangleUnion, emptyR]

end GoLean.Image
