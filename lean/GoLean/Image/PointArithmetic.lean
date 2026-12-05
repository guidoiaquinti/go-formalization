namespace GoLean.Image

structure Point where
  x : Int
  y : Int

private def wrapInt (width : Nat) (value : Int) : Int :=
  let midpoint : Int := 2 ^ (width - 1)
  (value + midpoint) % (2 * midpoint) - midpoint

/-- Go 1.27.0 image/geom.go:24–26. Coordinates wrap at the native int width. -/
def pointAdd (width : Nat) (p q : Point) : Point :=
  ⟨wrapInt width (p.x + q.x), wrapInt width (p.y + q.y)⟩

/-- Go 1.27.0 image/geom.go:29–31. Coordinates wrap at the native int width. -/
def pointSub (width : Nat) (p q : Point) : Point :=
  ⟨wrapInt width (p.x - q.x), wrapInt width (p.y - q.y)⟩

/-- Go 1.27.0 image/geom.go:34–36. Coordinates wrap at the native int width. -/
def pointMul (width : Nat) (p : Point) (k : Int) : Point :=
  ⟨wrapInt width (p.x * k), wrapInt width (p.y * k)⟩

/-- Go 1.27.0 image/geom.go:39–41. Missing result models a zero-divisor
panic. The quotient truncates towards zero and then wraps to int width. -/
def pointDiv (width : Nat) (p : Point) (k : Int) : Option Point :=
  if k = 0 then none
  else some ⟨wrapInt width (p.x.tdiv k), wrapInt width (p.y.tdiv k)⟩

/-- Go 1.27.0 image/geom.go:76–78. -/
def pt (x y : Int) : Point := ⟨x, y⟩

theorem pointAdd_comm (width : Nat) (p q : Point) :
    pointAdd width p q = pointAdd width q p := by
  simp [pointAdd, Int.add_comm]

theorem pointSub_difference (width : Nat) (p q : Point) :
    pointSub width p q = pointAdd width p ⟨-q.x, -q.y⟩ := by
  simp [pointSub, pointAdd, Int.sub_eq_add_neg]

theorem pointMul_coordinates (width : Nat) (p : Point) (k : Int) :
    (pointMul width p k).x = wrapInt width (p.x * k) ∧
    (pointMul width p k).y = wrapInt width (p.y * k) :=
  ⟨rfl, rfl⟩

theorem pointDiv_zero (width : Nat) (p : Point) :
    pointDiv width p 0 = none := rfl

theorem pointDiv_nonzero (width : Nat) (p : Point) (k : Int) (nonzero : k ≠ 0) :
    pointDiv width p k = some ⟨wrapInt width (p.x.tdiv k), wrapInt width (p.y.tdiv k)⟩ := by
  simp [pointDiv, nonzero]

theorem pt_coordinates (x y : Int) : (pt x y).x = x ∧ (pt x y).y = y :=
  ⟨rfl, rfl⟩

end GoLean.Image
